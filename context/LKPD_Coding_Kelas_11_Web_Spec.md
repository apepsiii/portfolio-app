# Spesifikasi Halaman Web Tunggal (Single-Page): LKPD Ujian Praktik Koding & Kecerdasan Artifisial (Kelas XI)

Gunakan dokumen Markdown ini sebagai prompt/spesifikasi untuk menghasilkan **satu halaman web interaktif (`index.html` single-page, HTML + CSS + JavaScript dalam satu file)** yang berisi **instruksi lengkap LKPD Ujian Praktik** dan **formulir pengumpulan jawaban siswa**.

---

## 1. Informasi Header & Identitas Ujian
Tampilkan header resmi sekolah yang rapi di bagian atas halaman:
- **Yayasan:** Yayasan Puri Yatim Majlis Fisra
- **Sekolah:** SMK NIBA Business School Bogor
- **Alamat:** Jl. Dreded 3, Kel. Empang, Kec. Bogor Selatan, Kota Bogor - 16132
- **Judul Halaman:** Sumatif Akhir Semester Ganjil — Tahun Pelajaran 2026/2027
- **Subjudul:** Lembar Kerja Peserta Didik (LKPD) — Ujian Praktik
- **Mata Pelajaran:** Koding & Kecerdasan Artifisial
- **Kelas / Komp. Keahlian:** XI / MPLB - PM
- **Hari / Tanggal:** Jum'at, 4 Desember 2026
- **Waktu:** 07.00 - 10.00 / 13.00 - 16.00 WIB
- **Guru Mata Pelajaran:** Muhamad Saepurahman, S.E.

---

## 2. Bagian Instruksi Tugas LKPD (Tampilkan Jelas di Halaman)

### A. Tujuan Praktik
Peserta didik mampu memanfaatkan kecerdasan artifisial (**Gemini**) melalui teknik *prompt engineering* untuk merancang, menguji, dan mendiseminasikan sebuah **website/aplikasi profil usaha** dalam format **HTML** yang bermanfaat membantu promosi usaha atau bisnis di lingkungan sekitar.

### B. Alat dan Bahan
1. Komputer, laptop, atau gawai yang terhubung ke jaringan internet.
2. Akun **Gemini** untuk merancang dan menghasilkan kode website.
3. Peramban web (*browser*) untuk menguji tampilan dan fungsi file `.html`.
4. Portal unggah karya portofolio: `https://portfolio.osisniba.my.id`

### C. Studi Kasus
Di era digital, masih banyak pelaku usaha atau UMKM di sekitar lingkungan sekolah maupun tempat tinggal (seperti warung makan, kedai minuman, toko kelontong, jasa jahit, laundry, bengkel, atau usaha rumahan) yang belum memiliki media informasi digital resmi. Akibatnya, masyarakat sekitar kesulitan mengetahui produk yang dijual, keunggulannya, maupun kontak pemesanannya.

Sebagai peserta didik **Koding & Kecerdasan Artifisial**, Anda ditugaskan membantu **1 (satu) usaha atau bisnis nyata di sekitar Anda** dengan membuatkan **website profil usaha** menggunakan **Gemini**, mengunduhnya dalam bentuk file **HTML (`.html`)**, dan mengunggahnya ke portal portofolio sekolah.

### D. Langkah Kerja
1. **Tahap 1 — Observasi & Pendataan Usaha Lokal:**
   Pilih 1 usaha/bisnis nyata di sekitar rumah atau sekolah. Kumpulkan data wajib berikut:
   - Nama Bisnis / Usaha
   - Produk / Jasa yang Ditawarkan (minimal 3 contoh beserta deskripsi/kisaran harga)
   - Keunggulan / Benefit Usaha
   - Alamat Lengkap & Kontak yang Bisa Dihubungi (WhatsApp / Instagram / Jam Buka)
2. **Tahap 2 — Penyusunan Prompt di Gemini:**
   Buka Gemini dan susun *prompt* yang terstruktur untuk menghasilkan kode website **satu file HTML lengkap (CSS & JavaScript tertanam di dalam HTML)**, modern, responsif (nyaman dibuka di HP dan laptop), serta memuat seluruh data bisnis di atas.
   - *Contoh kerangka prompt:*
     > *"Bertindaklah sebagai web developer profesional. Buatkan website profil usaha UMKM yang modern, responsif, dan menarik dalam satu file HTML lengkap. Gunakan data berikut: Nama Bisnis [...], Produk/Jasa [...], Keunggulan/Benefit [...], Alamat & Kontak [...]. Sertakan bagian Hero, Tentang & Keunggulan, Katalog Produk, dan tombol hubungi via WhatsApp."*
3. **Tahap 3 — Pratinjau & Iterasi:**
   Jalankan/pratinjau hasil website di Gemini atau browser. Pastikan semua data wajib tampil lengkap, terbaca jelas, dan tombol kontak berfungsi. Lakukan minimal 1 kali penyempurnaan prompt jika diperlukan.
4. **Tahap 4 — Download File dalam Bentuk HTML:**
   Unduh/simpan hasil akhir dari Gemini dalam format **`.html`** (penamaan disarankan: `NamaLengkap_Kelas_NamaBisnis.html`), lalu buka di browser untuk memastikan tampil normal tanpa error.
5. **Tahap 5 — Upload ke Portal Portofolio & Submit Form LKPD:**
   - Upload file `.html` karya Anda ke tautan **`https://portfolio.osisniba.my.id`** (sediakan tombol/tautan buka tab baru ke URL tersebut).
   - Isi dan kirimkan formulir jawaban LKPD di bawah ini sebagai bukti pengerjaan.

### E. Rubrik Penilaian (Total Skor = 100)
| No | Aspek Penilaian | Kriteria Penilaian | Skor Maks |
| :-: | --- | --- | :-: |
| 1 | Kelengkapan Data Bisnis Lokal | Data usaha nyata lengkap (nama bisnis, produk/jasa, keunggulan/benefit, alamat & kontak valid). | 25 |
| 2 | Kualitas Prompt & Penggunaan Gemini | Prompt terstruktur sesuai kebutuhan halaman web dan terdapat proses iterasi penyempurnaan. | 20 |
| 3 | Tampilan & Fungsionalitas Website HTML | Website rapi, desain menarik, keterbacaan & estetika baik, responsif, kontak berfungsi. | 30 |
| 4 | Format File & Ketepatan Pengumpulan | File `.html` valid dapat dibuka normal dan berhasil diupload ke `https://portfolio.osisniba.my.id`. | 25 |

---

## 3. Spesifikasi Formulir Submit Jawaban Siswa (Bagian Interaktif)

Buatkan form yang rapi, responsif, dan memiliki validasi wajib isi (`required`) dengan field berikut:

### A. Identitas Siswa
1. **Nama Lengkap** (`input type="text"`, wajib diisi, placeholder: `"Masukkan nama lengkap sesuai absen"`)
2. **Kelas** (`select` dropdown, wajib dipilih, opsi persis sebagai berikut):
   - `X PM`
   - `X MPLB`
   - `XI PM`
   - `XI MPLB`
   - `XII PM`
   - `XII MPLB`

### B. Isian Tugas LKPD (Data Bisnis & Hasil Karya)
3. **Nama Bisnis / Usaha** (`input type="text"`, wajib diisi, placeholder: `"Contoh: Warung Kopi Niba / Laundry Bersih Jaya"`)
4. **Produk / Jasa yang Ditawarkan** (`textarea`, wajib diisi, placeholder: `"Tuliskan produk/jasa beserta kisaran harga atau deskripsi singkatnya"`)
5. **Keunggulan / Benefit Usaha** (`textarea`, wajib diisi, placeholder: `"Jelaskan kelebihan atau manfaat usaha ini bagi pelanggan sekitar"`)
6. **Alamat Lengkap & Kontak yang Bisa Dihubungi** (`textarea`, wajib diisi, placeholder: `"Alamat lengkap, nomor WhatsApp aktif, akun media sosial, dan jam buka"`)
7. **Prompt Gemini yang Digunakan** (`textarea`, wajib diisi, placeholder: `"Tempelkan prompt utama yang Anda gunakan di Gemini untuk membuat website"`)
8. **Nama File HTML yang Diunduh dari Gemini** (`input type="text"`, wajib diisi, placeholder: `"Contoh: Budi_XI_PM_WarungKopi.html"`)
9. **Link / Bukti Upload di `https://portfolio.osisniba.my.id`** (`input type="url"` atau `text`, wajib diisi, placeholder: `"Tempelkan URL hasil upload portofolio atau keterangan status upload"`)
10. **Unggah File `.html` (Opsional / Pratinjau Lokal)** (`input type="file" accept=".html,.htm"`) — sertakan tombol pratinjau/cek file bila diperlukan.

### C. Perilaku Tombol Submit & UI/UX
- **Tombol Utama:** `Kirim Jawaban LKPD` (validasi semua field wajib; saat diklik, tampilkan ringkasan hasil isian siswa dalam card konfirmasi yang rapi, disertai tombol **Unduh Bukti/Jawaban (.txt / .json)** atau **Cetak / Simpan PDF (`window.print()`)** serta dukungan integrasi endpoint `fetch()` jika nanti dihubungkan ke Google Apps Script / backend).
- **Desain Visual:** Gunakan tampilan modern, bersih, ramah mobile dan desktop (*responsive*), palet warna profesional bernuansa sekolah (emas/cokelat elegan atau biru-slate bersih), navigasi ringkas (*Instruksi* & *Form Pengumpulan*), serta tombol tautan cepat menuju **`https://portfolio.osisniba.my.id`**.
