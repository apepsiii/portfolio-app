package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type InstallProgress struct {
	Step    string
	Status  string
	IsError bool
}

type Installer struct {
	config       *Config
	progress     []InstallProgress
	basePath     string
	useTTY       bool
}

func NewInstaller(cfg *Config, basePath string) *Installer {
	return &Installer{
		config:   cfg,
		basePath: basePath,
		useTTY:   isTTY(),
	}
}

func isTTY() bool {
	return runtime.GOOS != "windows" || os.Getenv("TERM") != ""
}

func (i *Installer) log(step, status string, isErr bool) {
	p := InstallProgress{Step: step, Status: status, IsError: isErr}
	i.progress = append(i.progress, p)

	icon := "✓"
	if isErr {
		icon = "✗"
	}

	if i.useTTY {
		fmt.Printf("\r\033[K%s %s... %s\n", icon, step, status)
	} else {
		fmt.Printf("%s %s... %s\n", icon, step, status)
	}
}

func (i *Installer) Install() error {
	i.log("🚀 NIBA Portfolio Installer", "Starting...", false)
	i.log(strings.Repeat("─", 40), "", false)

	// Step 1: Extract embedded assets
	i.log("📁 Extracting assets", "in progress...", false)
	if err := i.extractAssets(); err != nil {
		i.log("📁 Extracting assets", "FAILED", true)
		return fmt.Errorf("failed to extract assets: %w", err)
	}
	i.log("📁 Extracting assets", "done", false)

	// Step 2: Create upload directory
	i.log("📂 Creating upload directory", "in progress...", false)
	uploadDir := i.config.Storage.UploadDir
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		i.log("📂 Creating upload directory", "FAILED", true)
		return fmt.Errorf("failed to create upload directory: %w", err)
	}
	i.log("📂 Creating upload directory", "done", false)

	// Step 3: Create config directory and save config
	i.log("⚙️  Saving configuration", "in progress...", false)
	configPath := filepath.Join(i.basePath, "config.yaml")
	if err := EnsureConfigDir(configPath); err != nil {
		i.log("⚙️  Saving configuration", "FAILED", true)
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	if err := i.config.Save(configPath); err != nil {
		i.log("⚙️  Saving configuration", "FAILED", true)
		return fmt.Errorf("failed to save config: %w", err)
	}
	i.log("⚙️  Saving configuration", "done", false)

	// Step 4: Initialize database
	i.log("🗄️  Initializing database", "in progress...", false)
	dbDir := filepath.Dir(i.config.Database.Path)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		i.log("🗄️  Initializing database", "FAILED", true)
		return fmt.Errorf("failed to create database directory: %w", err)
	}
	if err := initDatabase(i.config.Database.Path); err != nil {
		i.log("🗄️  Initializing database", "FAILED", true)
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	i.log("🗄️  Initializing database", "done", false)

	// Step 5: Install systemd service (Linux only)
	if runtime.GOOS == "linux" {
		i.log("🔧 Installing systemd service", "in progress...", false)
		if err := i.installService(); err != nil {
			i.log("🔧 Installing systemd service", "WARNING - can be installed manually", true)
		} else {
			i.log("🔧 Installing systemd service", "done", false)
		}
	}

	i.log(strings.Repeat("─", 40), "", false)
	fmt.Println()
	i.log("🎉 Installation Successful!", "", false)
	fmt.Println()
	fmt.Println("  Server:    http://" + i.config.ServerAddress())
	fmt.Println("  Panel:     http://" + i.config.ServerAddress() + "/panel")
	fmt.Println("  Admin:     http://" + i.config.ServerAddress() + "/panel/admin")
	fmt.Println()
	fmt.Println("  Config:    " + configPath)
	fmt.Println("  Database:  " + i.config.Database.Path)
	fmt.Println("  Uploads:   " + i.config.Storage.UploadDir)
	fmt.Println()
	fmt.Println("  Admin login: " + i.config.Admin.Username + " / " + i.config.Admin.Password)
	fmt.Println()
	fmt.Println("  Commands:")
	if runtime.GOOS == "linux" {
		fmt.Println("    sudo systemctl start portfolio   # Start service")
		fmt.Println("    sudo systemctl stop portfolio    # Stop service")
		fmt.Println("    sudo systemctl restart portfolio # Restart service")
		fmt.Println("    sudo journalctl -u portfolio -f  # View logs")
	} else {
		fmt.Println("    ./portfolio.exe   # Run directly (Windows)")
	}
	fmt.Println()

	return nil
}

func (i *Installer) extractAssets() error {
	// Assets are embedded in the binary, extract to static directory
	staticDir := filepath.Join(i.basePath, "static")

	// Create static directory
	if err := os.MkdirAll(staticDir, 0755); err != nil {
		return err
	}

	return nil
}

func (i *Installer) installService() error {
	serviceContent := `[Unit]
Description=NIBA Student HTML Hosting
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=` + i.basePath + `
ExecStart=` + filepath.Join(i.basePath, "portfolio") + `
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
`

	servicePath := "/etc/systemd/system/portfolio.service"

	// Write service file
	if err := os.WriteFile("/tmp/portfolio.service", []byte(serviceContent), 0644); err != nil {
		return err
	}

	// Copy to systemd (needs sudo)
	cmd := execCommand("cp", "/tmp/portfolio.service", servicePath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy service file: %w", err)
	}

	// Reload systemd
	cmd = execCommand("systemctl", "daemon-reload")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	// Enable service
	cmd = execCommand("systemctl", "enable", "portfolio")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to enable service: %w", err)
	}

	return nil
}

func execCommand(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd
}

func initDatabase(dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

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
	return err
}

func ExtractEmbeddedAssets(basePath string) error {
	staticDir := filepath.Join(basePath, "static")

	// For development, assets are in ./static
	// For production, they are embedded
	devStatic := "./static"
	if _, err := os.Stat(devStatic); err == nil {
		return copyDir(devStatic, staticDir)
	}

	return nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(src, path)
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(dstPath, data, info.Mode())
	})
}
