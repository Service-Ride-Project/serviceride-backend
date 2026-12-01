# Service Ride Backend

Backend API Service Ride menggunakan Go dan Fiber.

## Persyaratan

- Go 1.27 atau yang lebih baru.
- Docker Engine dan Docker Compose, untuk deployment production.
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
- `make docker-build`: bangun image production melalui Compose.
- `make docker-up`: bangun dan jalankan service production di background.
- `make docker-down`: hentikan service production.
- `make docker-logs`: ikuti log service production.
- `make clean`: hapus hasil build lokal.

## Deployment Production

Dockerfile membangun executable Go pada build stage dan menjalankan binary tersebut di image runtime minimal non-root. Docker Compose hanya mengelola service API, bukan database atau infrastruktur eksternal.

Siapkan file environment pada server production. Jangan commit file `.env`:

```sh
cp .env.example .env
```

Atur konfigurasi production yang diperlukan, lalu jalankan:

```sh
docker compose -f compose.yml up -d --build
docker compose -f compose.yml logs -f api
```

Service menggunakan restart policy `unless-stopped`, sehingga Docker akan menjalankannya kembali setelah daemon aktif, kecuali service dihentikan secara manual. Port host mengikuti `PORT` (default `8080`) dan diteruskan ke port `8080` di container. Untuk menghentikan service, jalankan `docker compose -f compose.yml down`.

## Struktur Proyek

- `cmd/api/`: entry point aplikasi.
- `internal/config/`: pemuatan dan validasi konfigurasi.
- `internal/logging/`: konfigurasi logger Zap.
- `internal/server/`: setup Fiber, middleware logging, dan route API.
- `pkg/`: tempat paket yang memang dapat digunakan ulang di luar aplikasi.

File `.env` digunakan untuk konfigurasi lokal atau production dan tidak boleh dimasukkan ke Git maupun image. Production Compose membaca konfigurasi dari file tersebut.

## Kredit

Dikembangkan oleh [RVINTECH](https://rvintech.com/).
