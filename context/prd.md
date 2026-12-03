Berikut adalah dokumen Product Requirements Document (PRD) lengkap untuk aplikasi *student hosting* ini. Dokumen ini merangkum seluruh spesifikasi teknis, fungsionalitas, dan desain yang telah kita diskusikan.

---

# Product Requirements Document (PRD)

**Nama Produk:** NIBA Student HTML Hosting (Sistem Publikasi Tugas Siswa)
**Platform:** Web Application
**Versi:** 1.0.0

## 1. Ringkasan Proyek

Sistem ini adalah platform *hosting* ringan berbasis web yang dirancang sebagai media pembelajaran bagi siswa SMK NIBA. Aplikasi ini memungkinkan siswa mengunggah (*upload*) file HTML tugas mereka, mempratinjau hasilnya secara *real-time*, dan mempublikasikannya di bawah subdomain sekolah (contoh: `portfolio.smkniba.sch.id/nama-siswa`) dengan cepat dan aman.

## 2. Tujuan Produk

* Memberikan pengalaman *deployment* yang sederhana dan instan bagi siswa.
* Menyediakan ruang pamer (portofolio) digital untuk hasil karya HTML siswa.
* Memudahkan guru dalam melakukan penilaian melalui panel admin terpusat yang dilengkapi fitur pratinjau (*preview*).
* Menjaga konsumsi sumber daya *server* seminimal mungkin.

## 3. Arsitektur & Tumpukan Teknologi (Tech Stack)

Aplikasi memisahkan tugas *logic* (API) dan distribusi file statis untuk efisiensi maksimal.

* **Sistem Operasi Server:** Ubuntu 22.04 LTS
* **Web Server / Reverse Proxy:** Nginx (bertugas menayangkan file HTML siswa secara langsung).
* **Backend API (Control Plane):** Go (menggunakan *framework* Echo).
* **Database:** SQLite (penyimpanan metadata tunggal).
* **Frontend:** *Custom* HTML, CSS, dan Vanilla JavaScript (tanpa *framework* UI eksternal untuk menjaga kecepatan dan kemudahan *maintenance*).

## 4. Kebutuhan Fungsional (Functional Requirements)

### A. Sisi Pengguna (Siswa)

* **Form Upload:** Tersedia kolom input untuk Nama Siswa, Custom URL (direktori), dan file HTML.
* **Live Preview Client-Side:** Saat siswa memilih file HTML dari perangkat, aplikasi akan langsung menampilkannya di dalam komponen `iframe` menggunakan `FileReader` API (tanpa membebani *server*).
* **Fitur Kunci URL (Opsional):** Siswa dapat memilih opsi untuk mengunci URL mereka menggunakan PIN agar tidak bisa ditimpa (*overwrite*) oleh siswa lain di masa mendatang.
* **Notifikasi Instan:** Pesan sukses beserta tautan aktif (URL) yang bisa disalin setelah unggahan berhasil.

### B. Sisi Admin (Guru)

* **Dashboard Terpusat:** Menampilkan daftar semua proyek yang telah diunggah dalam format tabel.
* **Informasi Tabel:** Mencakup ID, Nama Siswa, URL Direktori, Status Kunci, dan Waktu Unggah.
* **Inline Preview:** Admin dapat menekan tombol "Preview" pada baris tabel untuk memunculkan *modal* pop-up berisi `iframe` yang memuat halaman web siswa tersebut.
* **Manajemen Data:** Admin memiliki hak akses untuk menghapus data proyek (menghapus *record* di database sekaligus menghapus file HTML di *server*).

## 5. Kebutuhan Non-Fungsional (Non-Functional Requirements)

### A. Antarmuka & Pengalaman Pengguna (UI/UX)

* **Pendekatan Desain:** *Mobile-first*, memastikan form unggahan dan *preview* tetap proporsional saat diakses melalui *smartphone* siswa.
* **Estetika:** Menggunakan *custom* CSS dengan palet warna pastel (kombinasi biru lembut, hijau muda, dan oranye/kuning) untuk menciptakan nuansa yang modern, bersih, dan tidak kaku.
* **Struktur Halaman:** Desain *split-screen* untuk *desktop* (kiri form, kanan *preview*) dan tata letak vertikal untuk *mobile* (form di atas, *preview* di bawah).

### B. Keamanan & Validasi (Security)

* **Validasi Ekstensi:** Backend Go harus menolak file selain `.html` atau `.htm`.
* **Sanitasi URL:** Input `Custom URL` dari siswa harus dibersihkan (hanya menerima alfanumerik dan *dash*/strip) untuk mencegah *path traversal* atau karakter ilegal di *path* Linux.
* **Verifikasi PIN:** Jika URL berstatus terkunci, backend akan memverifikasi PIN sebelum mengizinkan file HTML ditimpa.

## 6. Skema Database

Sistem hanya membutuhkan satu tabel pada SQLite:

| Nama Kolom | Tipe Data | Keterangan |
| --- | --- | --- |
| `id` | INTEGER | Primary Key, Autoincrement |
| `student_name` | TEXT | Nama siswa pengunggah |
| `custom_url` | TEXT | Slug URL (contoh: `tugas-akhir`), UNIQUE |
| `pin` | TEXT | Disimpan dalam bentuk *hash* jika fitur kunci aktif |
| `is_locked` | BOOLEAN | `0` (False) = Bebas ditimpa, `1` (True) = Terkunci |
| `created_at` | DATETIME | Waktu unggah awal |
| `updated_at` | DATETIME | Waktu pembaruan terakhir |

## 7. Alur Kerja Sistem (System Workflow)

1. **Pemilihan File:** Siswa memilih `index.html` > JS `FileReader` membaca teks lokal > disuntikkan ke `iframe srcdoc`.
2. **Pengiriman Data:** Form dikirim via POST ke endpoint Go (`/api/upload`).
3. **Validasi Backend:** Go memvalidasi nama direktori dan ketersediaan nama tersebut di SQLite. Jika nama sudah ada dan terkunci, Go meminta PIN.
4. **Penyimpanan:** Go membuat folder `/var/www/portfolio/[custom_url]/` (jika belum ada) dan menuliskan file `index.html` ke dalamnya. Go mencatat/memperbarui data di SQLite.
5. **Penayangan:** Saat pengunjung mengakses `portfolio.smkniba.sch.id/[custom_url]`, Nginx mencegat permintaan (*request*) tersebut dan langsung memberikan file statis dari folder `/var/www/portfolio/[custom_url]/` tanpa menyentuh *backend* Go sama sekali.