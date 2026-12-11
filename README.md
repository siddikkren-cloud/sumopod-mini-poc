# Sumopod Mini — Cloud Container & AI Wrapper POC

Proof of Concept (POC) aplikasi simulasi platform *cloud container* dan *AI API wrapper* dengan sistem saldo (*sandbox billing*), transaksi atomik, dan *caching*.

## Tech Stack
- **Backend:** Golang (`net/http`, `database/sql`, `bcrypt`, `godotenv`)
- **Frontend:** React (Vite)
- **Database:** PostgreSQL (Neon)
- **Cache:** Upstash Redis (REST API)
- **AI Integration:** Google Gemini API (`gemini-3.5-flash-lite`)

## Fitur Utama
- **Autentikasi Pengguna:** Registrasi dan login dengan *password hashing* (`bcrypt`).
- **Manajemen Saldo Sandbox:** Top-up saldo pengguna ke PostgreSQL.
- **Simulasi Deploy Container:** Membuat *container* (`running` + *port* acak) dengan pemotongan saldo secara transaksional (`tx`).
- **Redis Cache Invalidation:** *Cache* daftar *container* di Upstash Redis dengan TTL 30 detik dan penghapusan otomatis saat *container* baru di-deploy.
- **AI Chat Endpoint:** Mengirim *prompt* ke Gemini API dengan pemotongan saldo per permintaan.

## Endpoint API
- `GET /` — Cek status server backend
- `POST /register` — Registrasi akun baru
- `POST /login` — Login akun
- `POST /topup` — Tambah saldo user
- `GET /containers` — Ambil daftar container (via Redis cache jika tersedia)
- `POST /containers` — Deploy container baru (biaya `5000`)
- `POST /ai/chat` — Kirim prompt ke Gemini API (biaya `1000`)

## Cara Menjalankan di Lokal

### 1. Backend (Golang)
Siapkan file `.env` di folder `backend/`:
```env
DATABASE_URL=your_neon_postgres_url
GEMINI_API_KEY=your_gemini_api_key
UPSTASH_REDIS_REST_URL=your_upstash_rest_url
UPSTASH_REDIS_REST_TOKEN=your_upstash_rest_token