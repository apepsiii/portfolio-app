Sebagai *software developer* yang sudah berpengalaman, memecah proyek ini ke dalam fase-fase yang terstruktur akan membuat proses eksekusi menjadi jauh lebih rapi, terukur, dan mudah untuk di-*debug* jika terjadi kendala.

Berikut adalah rencana pengembangan (Development Plan) berdasarkan fase untuk proyek "NIBA Student HTML Hosting", dirancang dari *backend* menuju *frontend*, lalu diakhiri dengan *deployment* di lingkungan Ubuntu Anda.

### Fase 1: Setup Infrastruktur & Database (Minggu 1)

Fokus pada fase ini adalah menyiapkan fondasi rumahnya terlebih dahulu, yaitu *server* dan struktur datanya.

* **Setup Server Ubuntu 22.04 LTS:**
* Membuat *user* khusus (non-root) untuk menjalankan aplikasi Go.
* Membuat struktur direktori utama: `/opt/portfolio-app/` untuk aplikasi Go dan `/var/www/portfolio/` untuk repositori file siswa.
* Mengatur *permissions* (hak akses) agar Nginx dan aplikasi Go bisa membaca/menulis di direktori tersebut secara aman.


* **Setup Nginx (The Traffic Cop):**
* Membuat konfigurasi *server block* untuk `portfolio.smkniba.sch.id`.
* Mengatur *reverse proxy* (`/panel`) yang diarahkan ke *port* aplikasi Go (misal: `localhost:8080`).
* Mengatur *static file serving* untuk *root* (`/`) agar langsung membaca dari `/var/www/portfolio/`.


* **Inisialisasi SQLite:**
* Membuat file `database.sqlite` di dalam `/opt/portfolio-app/`.
* Mengeksekusi *query* pembuatan tabel `projects` sesuai skema di PRD.



### Fase 2: Backend API Development (Go & Echo) (Minggu 2)

Fase ini berfokus pada mesin utama (Control Plane) yang akan memproses unggahan file dan mencatat data.

* **Inisialisasi Proyek Go:** Menyiapkan `go mod init` dan menginstal dependensi (Echo framework dan *driver* SQLite).
* **Pembuatan Endpoint API:**
* `POST /api/upload`: Menerima *form-data* (nama, custom_url, pin, file HTML).
* `GET /api/projects`: Mengembalikan data JSON berisi daftar proyek (untuk halaman admin).
* `DELETE /api/projects/:id`: Menghapus data dari SQLite sekaligus menghapus folder siswa di `/var/www/portfolio/`.


* **Logika Bisnis & Keamanan (Core Logic):**
* Membuat fungsi sanitasi untuk `custom_url` (hanya mengizinkan huruf, angka, dan strip).
* Validasi file hanya boleh berekstensi `.html` atau `.htm`.
* Logika verifikasi PIN jika status `is_locked` bernilai `true` saat ada upaya menimpa file (*overwrite*).
* Fungsi otomatis membuat direktori baru di dalam `/var/www/portfolio/` jika belum ada.



### Fase 3: Frontend Development (Custom HTML/JS) (Minggu 3)

Di fase ini, kita membangun antarmuka yang akan digunakan langsung oleh siswa dan Anda sebagai admin. Pendekatan menggunakan *custom* HTML murni tanpa *framework* yang berat akan membuat fase ini dieksekusi dengan cepat.

* **Halaman Form Siswa (Sisi Publik):**
* Menyusun struktur *form* input dan area *preview* `iframe` (*split-screen* untuk desktop, *stack* vertikal untuk *mobile*).
* Menerapkan *styling* menggunakan CSS murni dengan palet warna pastel (kombinasi biru lembut, hijau muda, atau oranye) agar tampilan modern dan *fresh*.
* Menulis skrip Vanilla JavaScript (`FileReader`) untuk mengaktifkan fitur *Live Preview* secara lokal sebelum file diunggah.
* Menghubungkan *form* dengan `POST /api/upload` via *Fetch API* dan menampilkan notifikasi sukses/gagal.


* **Halaman Panel Admin (Proteksi URL Opsional):**
* Membangun tabel HTML untuk menampilkan data `projects`.
* Menulis skrip *Fetch API* untuk mengambil data dari `GET /api/projects` dan memasukkannya ke dalam tabel.
* Membuat komponen *modal pop-up* HTML sederhana untuk fitur *Inline Preview* saat baris tabel diklik.



### Fase 4: Integrasi & Security Testing (Minggu 4)

Sebelum dirilis ke siswa, sistem harus diuji secara menyeluruh untuk memastikan tidak ada celah keamanan atau *bug* alur kerja.

* **Uji End-to-End (E2E):** Menyimulasikan siswa melakukan unggah tugas, mengunci URL dengan PIN, dan mencoba menimpa URL tersebut dengan dan tanpa PIN yang benar.
* **Uji Penetrasi Sederhana:** * Mencoba mengunggah file `.php` atau `.js` murni (harus ditolak oleh Go).
* Mencoba memasukkan karakter aneh atau `../` pada *Custom URL* (harus dibersihkan oleh Go).


* **Uji Beban Nginx:** Menguji akses ke file HTML statis yang sudah terunggah untuk memastikan Nginx menayangkannya tanpa kendala.

### Fase 5: Rilis & Pengenalan (Deployment & Pilot Run) (Minggu 5)

Fase terakhir adalah mempublikasikan sistem dan memperkenalkannya kepada pengguna akhir.

* **Finalisasi DNS:** Memastikan domain `portfolio.smkniba.sch.id` sudah ber- *pointing* dengan benar ke IP *server* Ubuntu Anda.
* **Instalasi SSL (HTTPS):** Menggunakan Certbot (Let's Encrypt) di Nginx agar akses ke panel dan hasil karya siswa aman (gembok hijau).
* **Pilot Testing dengan Siswa:** Mengujicobakan aplikasi ini ke satu kelas terlebih dahulu. Membiarkan siswa mencoba mengunggah tugas HTML mereka dan mengumpulkan umpan balik (*feedback*) jika ada kebingungan pada antarmuka pengguna.

Dengan lima fase ini, arsitekturnya tetap solid, pengerjaannya terfokus, dan Anda bisa langsung melihat *milestone* yang jelas di setiap minggunya.