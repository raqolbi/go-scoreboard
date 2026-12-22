# Papan Skor · Go

[English](README.md) · **Bahasa Indonesia**

Server papan skor kecil untuk [game tebak pasangan kartu](https://github.com/raqolbi/svelte5-memory-game), ditulis dalam Go untuk belajar Go. Server ini menyimpan skor terbaik per papan dan menyajikannya sebagai JSON.

## Apa ini?

1. **Backend sungguhan.** Ada program command line untuk menambah dan menampilkan skor, dan HTTP API yang bisa menerima skor dari sebuah situs web. Skor disimpan di PostgreSQL. Server memeriksa semua yang diterimanya, mencatat setiap request di log, membatasi seberapa cepat satu alamat boleh mengirim skor, dan berhenti dengan rapi. Kebiasaan yang sama dipakai di backend Go yang berjalan di produksi.
2. **Proyek untuk dipelajari.** Ini aplikasi contoh untuk seri [Belajar Go dari Nol](https://raqolbi.my.id/id/notes/series/go/) di raqolbi.my.id, untuk pembaca yang belum pernah memprogram. Setiap file dijelaskan lewat komentar yang ditulis untuk pemula (dalam bahasa Inggris).

Proyek ini hanya memakai library bawaan Go, ditambah satu driver untuk berbicara dengan PostgreSQL ([pgx](https://github.com/jackc/pgx)). Tanpa framework web.

## Menjalankan di komputer Anda

Yang dibutuhkan:

- [Go](https://go.dev/dl/) 1.27 atau lebih baru. Cek dengan `go version`.
- [Docker](https://docs.docker.com/get-started/get-docker/), untuk menjalankan PostgreSQL tanpa memasangnya. (Instalasi PostgreSQL biasa juga bisa.)

```sh
git clone https://github.com/raqolbi/go-scoreboard.git
cd go-scoreboard
docker compose up -d     # jalankan PostgreSQL di latar belakang
```

Jalankan server (di Windows PowerShell, isi variabelnya dulu dengan `$env:DATABASE_URL = "..."`):

```sh
DATABASE_URL="postgres://scoreboard:scoreboard@localhost:5432/scoreboard?sslmode=disable" \
  go run ./cmd/scoreboard-server
```

Di terminal kedua, kirim sebuah skor lalu baca papannya:

```sh
curl -X POST localhost:8080/scores -H "Content-Type: application/json" \
  -d '{"player":"Rama","board":"easy","moves":12,"seconds":40}'

curl "localhost:8080/scores?board=easy"
```

Tekan Ctrl+C di terminal pertama untuk menghentikan server, dan `docker compose down` untuk menghentikan PostgreSQL.

### Program command line

Program ini jalan tanpa database, memakai file `scores.json`:

```sh
go run ./cmd/scoreboard add -player Rama -board easy -moves 12 -seconds 40
go run ./cmd/scoreboard list -board easy
```

Tambahkan `-db` dengan alamat yang sama seperti `DATABASE_URL` untuk memakai PostgreSQL.

## API-nya

| Request | Yang dilakukan |
| --- | --- |
| `POST /scores` | Menyimpan skor. Body: `{"player":"Rama","board":"easy","moves":12,"seconds":40}`. Menjawab `201` dengan skor yang tersimpan. |
| `GET /scores?board=easy&limit=10` | Skor terbaik satu papan: langkah paling sedikit, lalu waktu tercepat. `board` berisi `easy` (bawaan) atau `hard`; `limit` 1 sampai 100 (bawaan 10). |
| `GET /healthz` | `200` selama program berjalan. |
| `GET /readyz` | `200` kalau database juga menjawab, `503` kalau tidak. |

Error dikembalikan sebagai `{"error": "...", "field": "...", "requestId": "..."}`, dengan kode status berikut:

| Status | Kapan |
| --- | --- |
| `400` | Body bukan JSON yang sah, punya field yang tidak dikenal, atau nilai di query salah |
| `413` | Body lebih besar dari 1 KiB |
| `422` | Skornya sendiri tidak mungkin, misalnya langkahnya lebih sedikit daripada jumlah pasangan |
| `429` | Terlalu banyak skor dari satu alamat dalam semenit; `Retry-After` menyebut berapa lama harus menunggu |
| `500` | Ada yang rusak di server; rinciannya hanya ada di log server |

## Pengaturan

Server membaca variabel lingkungan (environment variable):

| Variabel | Bawaan | Arti |
| --- | --- | --- |
| `DATABASE_URL` | (wajib) | Alamat PostgreSQL |
| `SCOREBOARD_ADDR` | `:8080` | Tempat server mendengarkan |
| `SCOREBOARD_ALLOWED_ORIGINS` | (tidak ada) | Situs web yang halamannya boleh memanggil API, dipisah koma |
| `SCOREBOARD_TRUST_PROXY` | `false` | `true` di belakang reverse proxy seperti Caddy, supaya alamat pemain yang asli yang dipakai |
| `SCOREBOARD_SUBMITS_PER_MINUTE` | `10` | Jumlah skor yang boleh dikirim satu alamat per menit |
| `SCOREBOARD_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, atau `error` |

## Pemeriksaan

```sh
go vet ./...          # kode yang mencurigakan
go test ./...         # tes (tes database dilewati kalau tidak ada database)
go test -race ./...   # sama, sambil mengawasi dua goroutine yang menyentuh data yang sama
```

Untuk ikut menjalankan tes database, arahkan ke PostgreSQL dari `docker compose`:

```sh
SCOREBOARD_TEST_DATABASE_URL="postgres://scoreboard:scoreboard@localhost:5432/scoreboard?sslmode=disable" go test ./...
```

GitHub menjalankan semua ini, ditambah [golangci-lint](https://golangci-lint.run) dan [govulncheck](https://go.dev/doc/security/vuln/), untuk setiap push (lihat `.github/workflows/ci.yml`).

## Isinya

```
cmd/
├── scoreboard/          Program command line
└── scoreboard-server/   Server HTTP: pengaturan, database, batas waktu, berhenti dengan rapi
internal/
├── score/               Apa itu skor, skor mana yang sah, mana yang lebih baik
├── store/               Tempat skor disimpan: memori, file JSON, atau PostgreSQL
├── api/                 Handler HTTP dan middleware (log, request ID, CORS, batas request)
├── cli/                 Logika program command line, supaya bisa diuji
├── config/              Pengaturan dari variabel lingkungan
└── db/                  Menyambung ke PostgreSQL dan menjalankan migrasi
migrations/              SQL yang membuat tabel, ikut tertanam di dalam program
deploy/                  File untuk server Linux: layanan systemd, pengaturan, Caddy
compose.yaml             PostgreSQL untuk komputer Anda sendiri
```

`internal/score` tidak tahu apa-apa tentang HTTP atau database, dan `internal/store` punya satu interface dengan tiga implementasi. Pemisahan itulah yang membuat setiap bagian bisa diuji sendiri-sendiri.

Untuk tur terpandu, dari request yang tiba sampai baris di database, baca [docs/cara-kerja.md](docs/cara-kerja.md).

## Menaruhnya di server

`deploy/` berisi yang dibutuhkan server Linux: build satu file dengan `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o scoreboard-server ./cmd/scoreboard-server`, salin ke server, lalu pakai `scoreboard.service` (systemd menjaganya tetap jalan), `env.example` (pengaturan), dan `Caddyfile` (HTTPS di depannya). Setiap file menjelaskan dirinya sendiri, dan [Build dan deploy](https://raqolbi.my.id/id/notes/go-build-and-deploy/) memandu setiap langkahnya.

## Lisensi

[MIT](LICENSE): Anda boleh memakai, menyalin, mengubah, dan membagikan kode ini, termasuk di proyek Anda sendiri, asalkan pemberitahuan hak ciptanya tetap ada.
