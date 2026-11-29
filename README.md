# Sistem Peminjaman Alat Laboratorium (LabKom UNSOED)
> Aplikasi web full-stack untuk manajemen inventaris dan transaksi peminjaman alat laboratorium Program Studi Teknik Komputer Universitas Jenderal Soedirman.

---

## 📌 Informasi Kelompok
- **Nomor Kelompok:** Kelompok C2
- **Shift Praktikum:** Shift C
- **Repository GitHub:** https://github.com/nferdy/Kelompok2-ShiftC-ResponsiPemweb2GoFiber
- **URL Frontend (Produksi):** https://cc2.athafa.cloud
- **URL Backend API (Produksi):** https://cc2.athafa.cloud/api

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Dedi Kurniawan | H1H024022 | [Isi Shift Awal] | Shift C | **Backend 1:** Setup proyek, Koneksi DB & AutoMigrate, Auth JWT & Bcrypt, Middleware RBAC, Global Error Handler, Validator, & CRUD Kategori (`/api/auth/*`, `/api/kategori/*`) | [YouTube](https://youtu.be/...) |
| 2 | Pandu Adi Utama | H1H024032 | Shift A | Shift C | **Backend 2:** CRUD Alat (Preload, Search, Filter, Pagination), CRUD Peminjaman (Preload & Manajemen Stok Transaksional), & Integrasi Router (`/api/alat/*`, `/api/peminjaman/*`, `internal/router`) | [YouTube](https://youtu.be/...) |
| 3 | Wisnu Satya Herlambang | H1H024033 | [Isi Shift Awal] | Shift C | **Frontend 1:** Setup React Vite, Axios Interceptor (Bearer & auto-redirect 401), Proteksi Rute, Navbar dinamis, Halaman Login & Register (`/login`, `/register`) | https://youtu.be/OO_CWqfRXWE?si=aToqY5FRlUaqf7Zc |
| 4 | Yogi Ferdiansyah Amta Miluloh | H1H024027 | Shift C | Shift C | **Frontend 2:** Halaman pengelolaan 3 CRUD lengkap (Kategori, Alat + search/filter/pagination, & Peminjaman + status pengembalian) (`/kategori`, `/alat`, `/peminjaman`) | https://youtu.be/wz-wehMEZLI?si=jaz-8f8ep8jyoMsK |

---

## 📖 Deskripsi Aplikasi
**Sistem Peminjaman Alat Laboratorium (LabKom UNSOED)** merupakan aplikasi berbasis web yang dirancang untuk mendigitalisasi proses pencatatan inventaris peralatan praktikum dan pengajuan peminjaman alat di lingkungan Program Studi Teknik Komputer Universitas Jenderal Soedirman.

Aplikasi ini menyelesaikan permasalahan pencatatan manual yang rawan kesalahan hitung stok dan keterlambatan pelacakan peminjaman. Target penggunanya terdiri dari dua peran utama:
- **Admin (Laboran):** Mengelola master kategori dan inventaris alat laboratorium, memantau seluruh transaksi peminjaman, serta memverifikasi pengembalian alat yang otomatis memulihkan stok.
- **Peminjam (Mahasiswa):** Melihat ketersediaan alat laboratorium secara *real-time* (dilengkapi pencarian dan filter kategori), mengajukan peminjaman alat, dan memantau riwayat peminjaman miliknya sendiri.

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)
- **Backend:** Go (Fiber v3), GORM ORM
- **Frontend:** React, Vite, React Router DOM, Axios
- **Database:** MySQL
- **Library / Package Utama:**
  - `github.com/gofiber/fiber/v3` (HTTP Web Framework)
  - `gorm.io/gorm` & `gorm.io/driver/mysql` (ORM & Driver MySQL)
  - `github.com/golang-jwt/jwt/v5` (Autentikasi JWT)
  - `golang.org/x/crypto/bcrypt` (Hashing Kata Sandi)
  - `github.com/go-playground/validator/v10` (Validasi Request Payload)

### 2. Fitur Utama & Modul
- **Autentikasi & Otorisasi (RBAC):** Registrasi mahasiswa, login dengan JWT Bearer Token, proteksi rute berbasis peran (`admin` dan `peminjam`) melalui middleware `WajibLogin` dan `HanyaPeran("admin")`, serta Axios Interceptor auto-redirect `401` di frontend.
- **Modul Kategori Alat:** CRUD data kategori inventaris laboratorium (akses tulis khusus `admin`).
- **Modul Inventaris Alat:** CRUD data alat laboratorium dengan validasi input (HTTP `422`), eager loading `Preload("Kategori")`, pencarian (`cari` dengan `LIKE`), filter berdasarkan `kategori_id`, dan pagination (`halaman`, `per_halaman`, beserta objek `meta`).
- **Modul Transaksi Peminjaman:** Pengajuan peminjaman alat oleh pengguna terautentikasi (mengambil `user_id` langsung dari token JWT), pemisahan visibilitas data (`admin` melihat semua, `peminjam` hanya melihat miliknya), serta manajemen pengurangan dan pengembalian stok otomatis yang dibungkus dalam `DB.Transaction` agar konsisten dan atomik.

### 3. Skema Data Singkat
- `kategoris` (1 : N) `alats` — Satu kategori memiliki banyak alat laboratorium.
- `users` (1 : N) `peminjamans` — Satu pengguna dapat melakukan banyak transaksi peminjaman.
- `alats` (1 : N) `peminjamans` — Satu alat laboratorium dapat tercatat pada banyak riwayat peminjaman.

---

## 🔐 Akun Demo Pengujian

| Peran | Email | Kata Sandi |
|---|---|---|
| **Admin (Laboran)** | `admin@lab.unsoed.ac.id` | `admin12345` |
| **Peminjam (Mahasiswa)** | `budi@mhs.unsoed.ac.id` | `mhs12345` |

---

## 📡 Dokumentasi API

| Method | Endpoint | Keterangan | Auth | Role |
| :--- | :--- | :--- | :---: | :---: |
| `GET` | `/api/status` | Cek status kesehatan API | Tidak | Publik |
| `POST` | `/api/auth/register` | Registrasi akun mahasiswa baru | Tidak | Publik |
| `POST` | `/api/auth/login` | Login dan mendapatkan token JWT | Tidak | Publik |
| `GET` | `/api/auth/profil` | Mengambil profil pengguna aktif | Ya | Semua |
| `POST` | `/api/auth/logout` | Logout pengguna | Ya | Semua |
| `GET` | `/api/kategori` | Menampilkan semua kategori alat | Ya | Semua |
| `POST` | `/api/kategori` | Menambah kategori baru | Ya | Admin |
| `PUT` | `/api/kategori/:id` | Mengubah data kategori | Ya | Admin |
| `DELETE` | `/api/kategori/:id` | Menghapus kategori | Ya | Admin |
| `GET` | `/api/alat` | Daftar alat (pagination, `cari`, `kategori_id`) | Ya | Semua |
| `POST` | `/api/alat` | Menambah alat baru | Ya | Admin |
| `PUT` | `/api/alat/:id` | Mengubah data alat | Ya | Admin |
| `DELETE` | `/api/alat/:id` | Menghapus alat | Ya | Admin |
| `GET` | `/api/peminjaman` | Daftar peminjaman (Admin: semua, Peminjam: milik sendiri) | Ya | Semua |
| `POST` | `/api/peminjaman` | Mengajukan peminjaman alat (stok otomatis berkurang) | Ya | Semua |
| `PUT` | `/api/peminjaman/:id` | Mengubah status menjadi dikembalikan (stok kembali) | Ya | Admin |
| `DELETE` | `/api/peminjaman/:id` | Menghapus data peminjaman | Ya | Admin |

---

## 🚀 Panduan Instalasi Lokal

### 1. Clone Repository
```bash
git clone https://github.com/nferdy/Kelompok2-ShiftC-ResponsiPemweb2GoFiber.git
cd Kelompok2-ShiftC-ResponsiPemweb2GoFiber
```

### 2. Setup & Jalankan Backend (Go Fiber v3)
Pastikan layanan MySQL (misalnya melalui Laragon/XAMPP) sudah aktif dan database `pemweb2_lab` sudah dibuat.

```bash
cd backend
cp .env.example .env
# Sesuaikan konfigurasi DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASS, dan JWT_SECRET pada .env

go mod tidy
go run ./cmd/api
```
> **Catatan:** Migrasi tabel (`AutoMigrate`) dan pengisian data awal (akun demo, kategori, dan alat) akan berjalan otomatis saat server backend pertama kali dijalankan di `http://localhost:3000`.

### 3. Setup & Jalankan Frontend (React Vite)
Buka terminal baru pada direktori akar proyek:

```bash
cd frontend
cp .env.example .env
# Sesuaikan VITE_API_URL jika diperlukan (default: http://localhost:3000/api)

npm install
npm run dev
```
