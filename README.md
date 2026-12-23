# Ambanistrasi

Backend sistem administrasi pembelajaran & supervisi guru. Menyediakan API untuk mengelola profil sekolah, tahun ajaran, mata pelajaran, tingkatan kelas, kelas, penugasan guru, komponen administrasi/supervisi, rubrik, checklist administrasi, supervisi, serta laporan rekap.

## Kebutuhan

- Go 1.27+
- PostgreSQL 16
- Redis 7
- Docker & Docker Compose (opsional, untuk menjalankan via container)

## Cara Menjalankan

### Docker (disarankan)

```bash
cp .env.example .env
# isi JWT_SECRET di .env
docker compose up -d
```

Aplikasi akan tersedia di `http://localhost:8080`. PostgreSQL dan Redis dijalankan otomatis sebagai service terpisah.

### Manual

```bash
cp .env.example .env
# isi JWT_SECRET, DB_*, REDIS_* di .env
go mod download
make run
```

> **Catatan:** Mode manual memerlukan PostgreSQL dan Redis yang sudah berjalan dan dapat diakses sesuai konfigurasi di `.env`.

## URL Penting

| Kegunaan | URL |
|----------|-----|
| API Base | `http://localhost:8080/api` |
| Health Check | `http://localhost:8080/health` |
| Swagger UI | `http://localhost:8080/api/docs/index.html` |
| Auth Login | `POST /api/auth/login` |
| Auth Refresh | `POST /api/auth/refresh` |
| Auth Logout | `POST /api/auth/logout` |

Semua endpoint selain `/health` dan `/auth/*` memerlukan header `Authorization: Bearer <token>`.

## Perintah Makefile

| Perintah | Keterangan |
|----------|------------|
| `make run` | Jalankan server development (pakai air/hot reload) |
| `make build` | Build binary ke `bin/ambanistrasi` |
| `make tidy` | `go mod tidy` |
| `make test` | Jalankan seluruh test |
| `make vet` | `go vet ./...` |
| `make fmt` | Format kode dengan `gofmt` |
| `make swagger` | Generate dokumen Swagger ke folder `docs/` |

## Alur Satu Request

```
middleware (CORS, Recovery, ErrorHandler, Logger)
  -> route / JWT authentication / role check (RequireRoles)
    -> controller
      -> service
        -> repository
          -> PostgreSQL / Redis
        <- response DTO
      <- response
    <- JSON response
```

## Role

- **admin** - akses penuh, merangkap kepala sekolah
- **guru** - akses terbatas pada data miliknya (administrasi, penugasan)
- **supervisor** - akses supervisi & laporan

## Catatan

`APP_AUTO_MIGRATE=true` (default di development) akan membuat tabel dan mengisi komponen administrasi/supervisi awal otomatis saat aplikasi start.