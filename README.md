# Sistem Peminjaman Alat Laboratorium (LabKom UNSOED)

Aplikasi web full-stack untuk manajemen inventaris dan transaksi peminjaman alat laboratorium Program Studi Teknik Komputer Universitas Jenderal Soedirman.

## Tautan Deployment & Video

* **URL Frontend (Produksi):** https://
* **URL Backend API (Produksi):** https://
* **Video Presentasi YouTube:** https://youtu.be/

## Anggota Kelompok & Pembagian Tugas (Kelompok 2 - Shift C)

| Nama | NIM | Job Desk | Endpoint atau Halaman yang Dikerjakan |
| :--- | :--- | :--- | :--- |
| `<Nama Anggota 1>` | `<NIM Anggota 1>` | Backend 1: Setup proyek, Koneksi DB & AutoMigrate, Auth JWT & Bcrypt, Middleware RBAC, Global Error Handler, Validator, & CRUD Kategori | `/api/auth/*`, `/api/kategori/*`, `cmd/api`, `internal/config`, `internal/model`, `internal/validasi`, `internal/auth`, `internal/middleware` |
| `<Nama Anggota 2>` | `<NIM Anggota 2>` | Backend 2: CRUD Alat (Preload, Search, Filter, Pagination), CRUD Peminjaman (Preload & Manajemen Stok), & Integrasi Router | `/api/alat/*`, `/api/peminjaman/*`, `internal/router` |
| `<Nama Anggota 3>` | `<NIM Anggota 3>` | Frontend 1: Setup React Vite, Axios Interceptor (Bearer & auto-redirect 401), Proteksi Rute, Navbar dinamis, Login & Register | `/login`, `/register`, `src/api/klien.js`, `src/komponen/*`, `src/App.jsx` |
| Yogi Ferdiansyah Amta Miluloh | H1H024027 | Frontend 2: Halaman pengelolaan 3 CRUD lengkap (Kategori, Alat + search/filter/pagination, & Peminjaman + status pengembalian) | `/kategori`, `/alat`, `/peminjaman`, `src/index.css` |

## Teknologi yang Digunakan

* **Backend:** Go, Fiber v3, GORM, MySQL, `go-playground/validator/v10`, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`
* **Frontend:** React, Vite, Axios, React Router DOM

## Akun Demo Pengujian

* **Role Admin (Laboran):**
  * Email: `admin@lab.unsoed.ac.id`
  * Password: `admin12345`
* **Role Peminjam (Mahasiswa):**
  * Email: `budi@mhs.unsoed.ac.id`
  * Password: `mhs12345`

## Cara Menjalankan di Lokal

1. **Backend:**

        cd backend
        cp .env.example .env
        # Sesuaikan konfigurasi database pada .env
        go mod tidy
        go run ./cmd/api

2. **Frontend:**

        cd frontend
        cp .env.example .env
        # Sesuaikan VITE_API_URL jika diperlukan (default: http://localhost:3000/api)
        npm install
        npm run dev

## Dokumentasi API

| Method | Endpoint | Keterangan | Auth | Role |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/status` | Cek status kesehatan API | Tidak | Publik |
| `POST` | `/api/auth/register` | Registrasi akun mahasiswa baru | Tidak | Publik |
| `POST` | `/api/auth/login` | Login dan mendapatkan token JWT | Tidak | Publik |
| `GET` | `/api/auth/profil` | Mengambil profil pengguna aktif | Ya | Semua |
| `POST` | `/api/auth/logout` | Logout pengguna | Ya | Semua |
| `GET` | `/api/kategori` | Menampilkan semua kategori alat | Ya | Semua |
| `POST` | `/api/kategori` | Menambah kategori baru | Ya | Admin |
| `PUT` | `/api/kategori/:id` | Mengubah data kategori | Ya | Admin |
| `DELETE` | `/api/kategori/:id` | Menghapus kategori | Ya | Admin |
| `GET` | `/api/alat` | Daftar alat (pagination, cari, `kategori_id`) | Ya | Semua |
| `POST` | `/api/alat` | Menambah alat baru | Ya | Admin |
| `PUT` | `/api/alat/:id` | Mengubah data alat | Ya | Admin |
| `DELETE` | `/api/alat/:id` | Menghapus alat | Ya | Admin |
| `GET` | `/api/peminjaman` | Daftar peminjaman (Admin: semua, Peminjam: milik sendiri) | Ya | Semua |
| `POST` | `/api/peminjaman` | Mengajukan peminjaman alat (stok otomatis berkurang) | Ya | Semua |
| `PUT` | `/api/peminjaman/:id` | Mengubah status menjadi dikembalikan (stok kembali) | Ya | Admin |
| `DELETE` | `/api/peminjaman/:id` | Menghapus data peminjaman | Ya | Admin |
