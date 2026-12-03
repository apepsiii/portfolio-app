package main

import (
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "modernc.org/sqlite"
)

//go:embed static/*
var staticAssets embed.FS

// Konfigurasi
var (
	cfg        *Config
	db         *sql.DB
	portfolioDir string
	dbPath     string
)

// Struktur Data Proyek
type Project struct {
	ID          int       `json:"id"`
	StudentName string    `json:"name"`
	CustomURL   string    `json:"url"`
	IsLocked    bool      `json:"is_locked"`
	PIN         string    `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}

// Struktur Data Pengumpulan LKPD Siswa
type LKPDSubmission struct {
	ID             int       `json:"id"`
	StudentName    string    `json:"student_name"`
	StudentClass   string    `json:"student_class"`
	BusinessName   string    `json:"business_name"`
	Products       string    `json:"products"`
	Benefits       string    `json:"benefits"`
	AddressContact string    `json:"address_contact"`
	GeminiPrompt   string    `json:"gemini_prompt"`
	HtmlFilename   string    `json:"html_filename"`
	PortfolioURL   string    `json:"portfolio_url"`
	CreatedAt      time.Time `json:"created_at"`
}

func main() {
	// Tentukan base path - lokasi executable atau current directory
	execPath, _ := os.Executable()
	basePath := filepath.Dir(execPath)
	if basePath == "." || basePath == "" {
		basePath, _ = os.Getwd()
	}

	// Cek apakah config ada - jika tidak, jalankan installer
	configPath := filepath.Join(basePath, "config.yaml")
	if !ConfigExists(configPath) {
		fmt.Println()
		fmt.Println("  ╔═══════════════════════════════════════════════╗")
		fmt.Println("  ║   NIBA Portfolio - First Time Setup         ║")
		fmt.Println("  ╚═══════════════════════════════════════════════╝")
		fmt.Println()

		// Load default config for installation
		cfg = DefaultConfig()

		// Override paths dengan basePath
		cfg.Database.Path = filepath.Join(basePath, "data", "database.sqlite")
		cfg.Storage.UploadDir = filepath.Join(basePath, "data", "uploads")

		installer := NewInstaller(cfg, basePath)
		if err := installer.Install(); err != nil {
			fmt.Println()
			fmt.Printf("  ✗ Installation Failed: %v\n", err)
			fmt.Println()
			os.Exit(1)
		}

		fmt.Println("  Starting server in 3 seconds...")
		time.Sleep(3 * time.Second)
	}

	// Load config if exists
	var err error
	cfg, err = LoadConfig(configPath)
	if err != nil {
		fmt.Printf("  ✗ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Update paths relative to basePath (only if relative)
	cfg.Database.Path = makeAbsolute(basePath, cfg.Database.Path)
	cfg.Storage.UploadDir = makeAbsolute(basePath, cfg.Storage.UploadDir)

	portfolioDir = cfg.Storage.UploadDir
	dbPath = cfg.Database.Path

	// Initialize database
	initDB()
	defer db.Close()

	// Create upload directory if not exists
	os.MkdirAll(portfolioDir, 0755)

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Extract embedded static assets to temp for serving
	staticDir := filepath.Join(basePath, "static")
	ExtractEmbeddedAssets(basePath)

	// Custom HTTP Error Handler for 403 & 404 HTML pages
	defaultErrHandler := e.HTTPErrorHandler
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		if strings.HasPrefix(c.Request().URL.Path, "/api") {
			defaultErrHandler(err, c)
			return
		}
		code := http.StatusInternalServerError
		if he, ok := err.(*echo.HTTPError); ok {
			code = he.Code
		}
		switch code {
		case http.StatusNotFound:
			if sendStatusPage(c, http.StatusNotFound, staticDir, "404.html") == nil {
				return
			}
		case http.StatusForbidden:
			if sendStatusPage(c, http.StatusForbidden, staticDir, "403.html") == nil {
				return
			}
		}
		defaultErrHandler(err, c)
	}

	// Routes - Static HTML pages
	e.File("/", filepath.Join(staticDir, "portal.html"))
	e.GET("/panel", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "portal.html"))
	})
	e.GET("/panel/", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "portal.html"))
	})
	e.GET("/panel/login", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "login.html"))
	})
	e.GET("/panel/admin", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "admin.html"))
	})
	e.GET("/lkpd", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "lkpd.html"))
	})
	e.GET("/lkpd/", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "lkpd.html"))
	})
	e.GET("/tugas", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "lkpd.html"))
	})
	e.GET("/tugas/", func(c echo.Context) error {
		return c.File(filepath.Join(staticDir, "lkpd.html"))
	})
	e.GET("/404", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusNotFound)
	})
	e.GET("/403", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusForbidden)
	})

	// Serve uploaded files
	e.GET("/:customUrl", func(c echo.Context) error {
		customURL := c.Param("customUrl")
		if strings.HasPrefix(c.Request().URL.Path, "/api/") || c.Request().URL.Path == "/api" {
			return echo.NewHTTPError(http.StatusNotFound)
		}
		if isForbiddenSlug(customURL) {
			return echo.NewHTTPError(http.StatusForbidden)
		}
		if strings.ContainsAny(customURL, `/\`) {
			return echo.NewHTTPError(http.StatusNotFound)
		}
		filePath := filepath.Join(portfolioDir, customURL, "index.html")
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return echo.NewHTTPError(http.StatusNotFound)
		}
		return c.File(filePath)
	})

	// API routes
	api := e.Group("/api")
	api.POST("/upload", handleUpload)
	api.GET("/projects", getProjects)
	api.DELETE("/projects/:id", deleteProject)
	api.POST("/login", handleLogin)
	api.POST("/lkpd", submitLKPD)
	api.GET("/lkpd", getLKPDSubmissions)
	api.DELETE("/lkpd/:id", deleteLKPDSubmission)

	// Start server
	addr := cfg.ServerAddress()
	fmt.Printf("  🚀 Server running at http://%s\n", addr)
	fmt.Printf("  📁 Panel: http://%s/panel\n", addr)
	fmt.Printf("  📝 LKPD:  http://%s/lkpd\n", addr)
	fmt.Printf("  🔐 Admin: http://%s/panel/admin\n", addr)
	fmt.Println()
	e.Logger.Fatal(e.Start(addr))
}

// --- DATABASE ---
func initDB() {
	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		panic("Gagal koneksi ke SQLite: " + err.Error())
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_name TEXT NOT NULL,
		custom_url TEXT UNIQUE NOT NULL,
		pin TEXT,
		is_locked BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS lkpd_submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_name TEXT NOT NULL,
		student_class TEXT NOT NULL,
		business_name TEXT NOT NULL,
		products TEXT NOT NULL,
		benefits TEXT NOT NULL,
		address_contact TEXT NOT NULL,
		gemini_prompt TEXT NOT NULL,
		html_filename TEXT NOT NULL,
		portfolio_url TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic("Gagal membuat tabel SQLite: " + err.Error())
	}
}

// --- API HANDLERS ---

func handleUpload(c echo.Context) error {
	studentName := c.FormValue("studentName")
	customURL := c.FormValue("customUrl")
	pin := c.FormValue("pin")
	isLocked := c.FormValue("lockUrl") == "true" || c.FormValue("lockUrl") == "on"

	validURL := regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
	if !validURL.MatchString(customURL) {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Format URL tidak valid"})
	}
	switch strings.ToLower(customURL) {
	case "panel", "api", "lkpd", "tugas", "403", "404", "static", "data", "dist", "context":
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Nama URL ini dicadangkan oleh sistem"})
	}

	var existingID int
	var existingLocked bool
	var existingPIN string

	err := db.QueryRow("SELECT id, is_locked, COALESCE(pin, '') FROM projects WHERE custom_url = ?", customURL).Scan(&existingID, &existingLocked, &existingPIN)
	if err != nil && err != sql.ErrNoRows {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Database error"})
	}

	if existingID > 0 {
		if existingLocked {
			inputHash := sha256.Sum256([]byte(pin))
			inputHashStr := hex.EncodeToString(inputHash[:])
			if pin == "" || inputHashStr != existingPIN {
				return c.JSON(http.StatusUnauthorized, map[string]string{"message": "URL Terkunci! PIN salah atau tidak diisi."})
			}
		}
	}

	file, err := c.FormFile("htmlFile")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "File HTML gagal dibaca"})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".html" && ext != ".htm" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "File harus berekstensi .html atau .htm"})
	}

	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	destPath := filepath.Join(portfolioDir, customURL)
	if err := os.MkdirAll(destPath, 0755); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal membuat direktori: " + err.Error()})
	}

	dst, err := os.Create(filepath.Join(destPath, "index.html"))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menyimpan file"})
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menyalin isi file"})
	}

	hashedPIN := ""
	if pin != "" {
		hash := sha256.Sum256([]byte(pin))
		hashedPIN = hex.EncodeToString(hash[:])
	}

	if existingID > 0 {
		_, err = db.Exec("UPDATE projects SET student_name = ?, is_locked = ?, pin = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", studentName, isLocked, hashedPIN, existingID)
	} else {
		_, err = db.Exec("INSERT INTO projects (student_name, custom_url, is_locked, pin) VALUES (?, ?, ?, ?)", studentName, customURL, isLocked, hashedPIN)
	}

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menyimpan data ke database"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Berhasil dipublikasikan!",
		"url":     customURL,
	})
}

func getProjects(c echo.Context) error {
	rows, err := db.Query("SELECT id, student_name, custom_url, is_locked, created_at FROM projects ORDER BY created_at DESC")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil data"})
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.StudentName, &p.CustomURL, &p.IsLocked, &p.CreatedAt); err != nil {
			continue
		}
		projects = append(projects, p)
	}

	return c.JSON(http.StatusOK, projects)
}

func deleteProject(c echo.Context) error {
	id := c.Param("id")

	var customURL string
	err := db.QueryRow("SELECT custom_url FROM projects WHERE id = ?", id).Scan(&customURL)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Proyek tidak ditemukan"})
	}

	dirToRemove := filepath.Join(portfolioDir, customURL)
	os.RemoveAll(dirToRemove)

	_, err = db.Exec("DELETE FROM projects WHERE id = ?", id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menghapus data di database"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Proyek berhasil dihapus"})
}

func handleLogin(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	if username == cfg.Admin.Username && password == cfg.Admin.Password {
		return c.JSON(http.StatusOK, map[string]string{"message": "Login berhasil"})
	}

	return c.JSON(http.StatusUnauthorized, map[string]string{"message": "Username atau password salah"})
}

func submitLKPD(c echo.Context) error {
	var payload struct {
		StudentName    string `json:"student_name" form:"student_name"`
		StudentClass   string `json:"student_class" form:"student_class"`
		BusinessName   string `json:"business_name" form:"business_name"`
		Products       string `json:"products" form:"products"`
		Benefits       string `json:"benefits" form:"benefits"`
		AddressContact string `json:"address_contact" form:"address_contact"`
		GeminiPrompt   string `json:"gemini_prompt" form:"gemini_prompt"`
		HtmlFilename   string `json:"html_filename" form:"html_filename"`
		PortfolioURL   string `json:"portfolio_url" form:"portfolio_url"`
	}

	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Format data LKPD tidak valid"})
	}

	payload.StudentName = strings.TrimSpace(payload.StudentName)
	payload.StudentClass = strings.TrimSpace(payload.StudentClass)
	payload.BusinessName = strings.TrimSpace(payload.BusinessName)
	payload.Products = strings.TrimSpace(payload.Products)
	payload.Benefits = strings.TrimSpace(payload.Benefits)
	payload.AddressContact = strings.TrimSpace(payload.AddressContact)
	payload.GeminiPrompt = strings.TrimSpace(payload.GeminiPrompt)
	payload.HtmlFilename = strings.TrimSpace(payload.HtmlFilename)
	payload.PortfolioURL = strings.TrimSpace(payload.PortfolioURL)

	if payload.StudentName == "" || payload.StudentClass == "" || payload.BusinessName == "" ||
		payload.Products == "" || payload.Benefits == "" || payload.AddressContact == "" ||
		payload.GeminiPrompt == "" || payload.HtmlFilename == "" || payload.PortfolioURL == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Seluruh kolom wajib LKPD harus diisi"})
	}

	res, err := db.Exec(`
		INSERT INTO lkpd_submissions (
			student_name, student_class, business_name, products, benefits,
			address_contact, gemini_prompt, html_filename, portfolio_url
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		payload.StudentName, payload.StudentClass, payload.BusinessName, payload.Products,
		payload.Benefits, payload.AddressContact, payload.GeminiPrompt, payload.HtmlFilename, payload.PortfolioURL,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menyimpan jawaban LKPD ke database"})
	}

	insertedID, _ := res.LastInsertId()
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Jawaban LKPD berhasil dikirim dan tersimpan!",
		"id":      insertedID,
	})
}

func getLKPDSubmissions(c echo.Context) error {
	rows, err := db.Query(`
		SELECT id, student_name, student_class, business_name, products, benefits,
		       address_contact, gemini_prompt, html_filename, portfolio_url, created_at
		FROM lkpd_submissions
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil data LKPD"})
	}
	defer rows.Close()

	submissions := make([]LKPDSubmission, 0)
	for rows.Next() {
		var s LKPDSubmission
		if err := rows.Scan(
			&s.ID, &s.StudentName, &s.StudentClass, &s.BusinessName, &s.Products, &s.Benefits,
			&s.AddressContact, &s.GeminiPrompt, &s.HtmlFilename, &s.PortfolioURL, &s.CreatedAt,
		); err != nil {
			continue
		}
		submissions = append(submissions, s)
	}

	return c.JSON(http.StatusOK, submissions)
}

func deleteLKPDSubmission(c echo.Context) error {
	id := c.Param("id")
	res, err := db.Exec("DELETE FROM lkpd_submissions WHERE id = ?", id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menghapus data LKPD"})
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Data LKPD tidak ditemukan"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Data LKPD berhasil dihapus"})
}

func sendStatusPage(c echo.Context, status int, staticDir, filename string) error {
	data, err := os.ReadFile(filepath.Join(staticDir, filename))
	if err != nil {
		return err
	}
	return c.HTMLBlob(status, data)
}

func isForbiddenSlug(slug string) bool {
	lower := strings.ToLower(strings.TrimPrefix(slug, "/"))
	if strings.HasPrefix(lower, ".") {
		return true
	}
	firstSegment := strings.SplitN(lower, "/", 2)[0]
	switch firstSegment {
	case "data", "static", "dist", "context", "config.yaml", "database.sqlite", "main.go", "go.mod", "go.sum":
		return true
	}
	return false
}

func makeAbsolute(basePath, relPath string) string {
	if filepath.IsAbs(relPath) {
		return relPath
	}
	return filepath.Join(basePath, relPath)
}
