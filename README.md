# Kelas CPNS Nusantara — MVP Website Kelas Online Persiapan Masuk CPNS

Platform pembelajaran persiapan masuk CPNS yang mendukung metode **asynchronous** (modul video/artikel, pelacakan progres belajar, serta bank soal & simulasi CAT berwaktu dengan penilaian TWK/TIU/TKP) dan **synchronous** (jadwal kelas live / bedah soal).

## Tech Stack
- **Backend:** Go (Clean/Layered Architecture), `chi/v5`, `database/sql` + `go-sql-driver/mysql` (parameterized queries & explicit `*sql.Tx`), JWT Bearer Auth, `bcrypt`, per-IP rate limiting.
- **Database:** MySQL 8+ (InnoDB, `utf8mb4_unicode_ci`) dengan 12 tabel inti.
- **Frontend MVP:** React 18 + TypeScript + Vite + Tailwind CSS (`frontend/`).
- **CI & Security:** GitHub Actions (`.github/workflows/ci.yml`) dengan `go vet`, `go test -race`, `go build`, `govulncheck`, dan `gosec`.

---

## Struktur Proyek
```text
.
├── cmd/api/main.go                  # Entrypoint, DI, & graceful shutdown
├── internal/
│   ├── config/                      # Parsing & validasi environment variables
│   ├── database/                    # MySQL pool & TxManager (BeginTx)
│   ├── domain/                      # Entities, DTOs, sentinel errors, interfaces
│   ├── payment/                     # PaymentGateway adapter (Manual MVP + HMAC webhook)
│   ├── repository/                  # SQL mentah berparameter per domain
│   ├── service/                     # Logika bisnis, RBAC/ownership, scoring CPNS
│   ├── middleware/                  # JWT auth, RBAC, rate limit, logging, recovery, CORS
│   └── handler/                     # HTTP handlers, JSON envelope, router
├── migrations/                      # 000001_init_schema.up.sql & .down.sql (12 tabel)
├── frontend/                        # React + TypeScript + Tailwind CSS MVP
└── .github/workflows/ci.yml         # CI pipeline & security scanning
```

---

## 1. Setup Database MySQL 8+ & Migrasi
1. Buat database MySQL:
   ```sql
   CREATE DATABASE kelas_cpns CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```
2. Jalankan migrasi skema (12 tabel):
   ```bash
   mysql -u root -p kelas_cpns < migrations/000001_init_schema.up.sql
   ```
   Untuk rollback:
   ```bash
   mysql -u root -p kelas_cpns < migrations/000001_init_schema.down.sql
   ```

---

## 2. Menjalankan Backend Go & Seeding Data Demo
1. Salin `.env.example` menjadi `.env` dan isi variabel lingkungan (`DB_DSN`, `JWT_SECRET`, `PAYMENT_WEBHOOK_SECRET`, dll.).
2. (Opsional) Jalankan skrip seeding idempotent untuk membuat akun demo (`admin`, `instructor`, `student`), 2 kelas CPNS (gratis & berbayar), modul materi, jadwal live, serta paket & soal simulasi TWK/TIU/TKP:
   ```bash
   go run ./cmd/seed
   ```
   Akun demo yang dibuat (password: `Password123!`):
   - **Admin:** `admin@kelascpns.id`
   - **Instructor:** `mentor@kelascpns.id`
   - **Student:** `peserta@kelascpns.id`
3. Jalankan server API:
   ```bash
   go mod download
   go run ./cmd/api
   ```
4. Server berjalan di `http://localhost:8080` (cek health di `GET /health`).

---

## 3. Menjalankan Frontend MVP (React + TypeScript + Tailwind)
Membutuhkan Node.js 20+:
```bash
cd frontend
npm install
npm run dev
```
Frontend berjalan di `http://localhost:5173` dan otomatis mem-proxy `/api` ke `http://localhost:8080`.

---

## 4. Ringkasan Endpoint API v1

### Auth & Admin Manajemen Pengguna
- `POST /api/v1/auth/register` — Registrasi akun baru (otomatis role `student`).
- `POST /api/v1/auth/login` — Login & dapatkan Bearer JWT (dilindungi rate limit).
- `GET /api/v1/admin/users` — Daftar pengguna (`admin`).
- `PATCH /api/v1/admin/users/{userId}/role` — Ubah role pengguna (`admin`).

### Katalog, Materi Asinkron & Progres
- `GET /api/v1/courses` — Daftar kelas terpublikasi.
- `GET /api/v1/courses/{slug}` — Detail kelas & silabus bab/materi.
- `POST /api/v1/courses`, `PUT /api/v1/courses/{courseId}`, `POST /api/v1/courses/{courseId}/sections`, `POST /api/v1/sections/{sectionId}/lessons` — Pengelolaan konten (`instructor` pemilik kelas / `admin`).
- `GET /api/v1/lessons/{lessonId}` — Konten materi (`is_preview=true` terbuka, non-preview butuh `enrollment.status='active'`).
- `POST /api/v1/lessons/{lessonId}/complete` — Tandai selesai & hitung persentase progres kelas.

### Pembayaran & Aktivasi Enrollment
- `POST /api/v1/courses/{courseId}/checkout` — Gratis langsung `enrollment=active`; berbayar membuat `enrollment=pending` + `payment=pending` dalam 1 transaksi SQL.
- `POST /api/v1/payments/{invoiceCode}/confirm` — Pemilik invoice mengunggah `proof_url` (`status -> waiting_verification`).
- `GET /api/v1/admin/payments` & `PATCH /api/v1/admin/payments/{paymentId}/verify` — Admin menyetujui/menolak pembayaran (`paid` + `enrollment=active` dalam 1 transaksi SQL).
- `POST /api/v1/payments/webhook` — Callback payment gateway dengan verifikasi header `X-Webhook-Signature` (HMAC-SHA256) dan idempotent terhadap notifikasi ganda.

### Sesi Sinkron & Simulasi CPNS
- `GET /api/v1/courses/{courseId}/live-sessions` — Jadwal sesi live terurut `scheduled_start` (`enrollment=active`).
- `POST /api/v1/courses/{courseId}/live-sessions` — Buat jadwal live (`instructor` pemilik kelas / `admin`).
- `GET /api/v1/courses/{courseId}/exams` — Daftar paket latihan/tryout (`enrollment=active`).
- `POST /api/v1/exams/{examId}/attempts` — Mulai simulasi (mengembalikan soal tanpa `correct_option` dan `explanation`).
- `POST /api/v1/attempts/{attemptId}/submit` — Penilaian otomatis (`TWK`/`TIU` benar=5 salah=0, `TKP` bobot opsi 1–5), simpan atomik, dan kembalikan rekap per subtes + pembahasan.

---

## 5. Pengujian Fungsional & Security Testing
Jalankan seluruh unit test, HTTP RBAC/IDOR security test, dan static analysis:
```bash
go vet ./...
go test -v -race ./...
go build ./...
```
Untuk pemindaian kerentanan & keamanan statis (juga otomatis berjalan di GitHub Actions pada setiap PR):
```bash
govulncheck ./...
gosec ./...
```
