# Service Ride Backend

Backend API Service Ride menggunakan Go dan Fiber.

## Persyaratan

- Go 1.27 atau yang lebih baru.
- Docker, jika ingin membangun atau menjalankan image container.
- GNU Make, untuk menggunakan target yang tersedia di `Makefile`.

## Menjalankan secara lokal

Salin `.env.example` menjadi `.env`, lalu sesuaikan nilainya bila diperlukan:

```sh
cp .env.example .env
make run
```

API berjalan pada port yang ditentukan oleh `PORT` (default `8080`). Endpoint pemeriksaan kesehatan tersedia di `GET /health`.

## Perintah Make

- `make run`: jalankan API secara lokal.
- `make build`: buat binary di `build/serviceride-backend`.
- `make test`: jalankan seluruh pengujian.
- `make cover`: tampilkan ringkasan cakupan pengujian.
- `make vet`: jalankan pemeriksaan `go vet`.
- `make docker-build`: bangun image production.
- `make docker-run`: bangun dan jalankan image pada port `8080`.
- `make clean`: hapus hasil build lokal.

## Struktur Proyek

- `cmd/api/`: entry point aplikasi.
- `internal/config/`: pemuatan dan validasi konfigurasi.
- `internal/logging/`: konfigurasi logger Zap.
- `internal/server/`: setup Fiber, middleware logging, dan route API.
- `pkg/`: tempat paket yang memang dapat digunakan ulang di luar aplikasi.

File `.env` hanya untuk konfigurasi lokal dan tidak boleh berisi nilai rahasia yang dikomit. Untuk deployment, berikan konfigurasi melalui environment container.
