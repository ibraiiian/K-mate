# K-Mate 🏪

**Sistem Kasir & Manajemen Toko Bangunan Modern**

K-Mate adalah aplikasi Point of Sale (POS) lengkap untuk toko bangunan dengan fitur manajemen inventaris, pencatatan transaksi, laporan keuangan, dan **AI Assistant** yang membantu pemilik toko mendapatkan insight bisnis secara real-time.

![Vue.js](https://img.shields.io/badge/Vue.js-3.x-4FC08D?logo=vue.js)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)
![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)
![TailwindCSS](https://img.shields.io/badge/Tailwind-4.x-38B2AC?logo=tailwind-css)

---

## ✨ Fitur Utama

### 🛒 Point of Sale (POS)
- Checkout cepat dengan pencarian produk
- Multi-unit support (eceran, pack, karung, dll)
- Cetak struk thermal (58mm/80mm)
- Riwayat transaksi lengkap

### 📦 Manajemen Inventaris
- CRUD produk dengan multi-satuan
- Notifikasi stok menipis
- Konversi unit otomatis

### 💰 Laporan Keuangan
- Dashboard real-time (omzet, HPP, laba)
- Laporan periode custom
- Grafik penjualan

### 🔄 Retur Barang
- Proses retur dari transaksi
- Pengembalian stok otomatis
- Pencatatan expense refund

### 🤖 AI Assistant (K-Mate Assistant)
- Cek stok barang via chat
- Lihat omzet hari ini
- Rekomendasi restock
- Powered by Groq LLaMA 3.3

### 📋 Audit Log
- Tracking semua aktivitas user
- Filter by action type
- Role-based access

---

## 🛠️ Tech Stack

| Layer | Technology |
|-------|-----------|
| **Frontend** | Vue 3, Vite 7, Tailwind CSS 4, Pinia, Axios, Chart.js |
| **Backend** | Go, Fiber, GORM |
| **Database** | MySQL 8.0 |
| **AI** | Groq API (LLaMA 3.3 70B) |

---

## 🚀 Quick Start

### Prerequisites
- Node.js 20.19+ atau 22.12+
- Go 1.25+
- MySQL 8.0, atau Docker untuk menjalankannya
- Groq API Key (untuk AI features)

### 1. Clone Repository
```bash
git clone https://github.com/ibraiiian/K-mate.git
cd K-mate
```

### 2. Siapkan Database

Kalau belum punya MySQL di komputer, jalankan lewat Docker:

```bash
docker compose up -d
```

Perintah ini menyalakan MySQL di port `3306` dan phpMyAdmin di http://localhost:8081. Kata sandi di `docker-compose.yml` hanya untuk komputer sendiri, jadi ganti sebelum dipakai di server.

Tabel dibuat otomatis oleh backend saat pertama dijalankan. File `database/sqema.sql` disimpan sebagai catatan rancangan awal dan tidak perlu diimpor.

### 3. Setup Backend
```bash
cd backend

# Copy environment file
cp .env.example .env

# Edit .env dengan kredensial database Anda
# DB_DSN=user:password@tcp(localhost:3306)/k_mate_db?charset=utf8mb4&parseTime=True&loc=Local
# JWT_SECRET=isi_dengan_teks_acak_yang_panjang
# GROQ_API_KEY=your_groq_api_key

# Install dependencies
go mod tidy

# Run server
go run ./cmd/api
```

### 4. Setup Frontend
```bash
cd frontend

# Install dependencies
npm install

# Run development server
npm run dev
```

### 5. Access Application
- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:3000

### 6. Buat Akun Pertama

Belum ada akun bawaan. Akun pertama yang didaftarkan otomatis menjadi `owner`, dan setelah itu hanya owner yang bisa menambah user:

```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Nama Pemilik","username":"owner","password":"ganti-ini","role":"owner"}'
```

Daftarkan akun owner sebelum aplikasi bisa dibuka orang lain.

---

## ⚙️ Environment Variables

| Variabel | Wajib | Keterangan |
|----------|-------|------------|
| `DB_DSN` | Ya | Koneksi MySQL |
| `JWT_SECRET` | Ya | Kunci untuk token login |
| `GROQ_API_KEY` | Untuk AI | Dipakai AI Assistant |
| `PORT` | Tidak | Port backend |
| `APP_ENV` | Tidak | Misalnya `development` |
| `ALLOWED_ORIGINS` | Tidak | Alamat frontend yang boleh mengakses API, dipisah koma |
| `RETURN_WINDOW_DAYS` | Tidak | Batas hari retur, bawaan 7 |
| `GCS_BUCKET_NAME` | Tidak | Bucket Google Cloud Storage untuk gambar produk |

---

## 📁 Project Structure

```
K-Mate/
├── database/            # Rancangan awal tabel
├── docker-compose.yml   # MySQL dan phpMyAdmin untuk lokal
├── Dockerfile           # Satu image berisi backend dan frontend
├── backend/
│   ├── cmd/api/         # Entry point
│   ├── config/          # Database config
│   ├── internal/
│   │   ├── handlers/    # HTTP handlers
│   │   ├── middleware/  # Auth, CORS
│   │   ├── models/      # GORM models
│   │   ├── repository/  # Database queries
│   │   ├── routes/      # API routes
│   │   └── services/    # Business logic
│   └── pkg/utils/       # Helper functions
│
└── frontend/
    ├── src/
    │   ├── api/         # Axios instance
    │   ├── components/  # Vue components
    │   ├── stores/      # Pinia stores
    │   ├── views/       # Page views
    │   └── router/      # Vue Router
    └── public/
```

---

## 📝 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Tambah user (khusus owner, kecuali akun pertama) |
| POST | `/api/v1/auth/login` | Login |
| GET | `/api/v1/me` | Data user yang login |
| GET | `/api/v1/products` | Get all products |
| POST | `/api/v1/pos/checkout` | Create transaction |
| GET | `/api/v1/dashboard/summary` | Get daily summary |
| POST | `/api/v1/chat` | AI Chat |
| GET | `/api/v1/audit-logs` | Get audit logs |

---

Selain daftar di atas ada endpoint untuk transaksi, pengeluaran, laporan, dan retur. Daftar lengkapnya di `backend/internal/routes/api_routes.go`.

---

## 👨‍💻 Author

**Ibrahim**

---

## 📄 License

This project is licensed under the MIT License.
