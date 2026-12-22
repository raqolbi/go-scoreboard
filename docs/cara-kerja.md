# Cara kerjanya

[English](how-it-works.md) · **Bahasa Indonesia**

Tur kode untuk orang yang baru membuka proyek ini. Setiap langkah menyebut file yang perlu dibaca berikutnya. Seri [Belajar Go dari Nol](https://raqolbi.my.id/id/notes/series/go/) membangun semua ini satu bagian demi satu bagian.

## Potongan-potongannya

```
            browser / curl / CLI scoreboard
                         │
        cmd/scoreboard-server      cmd/scoreboard
                         │                │
                   internal/api     internal/cli
                         │                │
                         └──► internal/store ◄──┘
                                   │
               Memory · File · Postgres (internal/db, migrations/)
                                   │
                           internal/score
```

- `internal/score` berisi aturannya: apa itu skor (`Score`, `Board`), skor mana yang mungkin (`Validate`), dan mana yang lebih baik (`Compare`). Package ini tidak meng-import apa pun dari proyek, jadi inilah tempat termudah untuk mulai membaca.
- `internal/store` menyimpan skor. `Store` adalah interface dengan dua method, `Add` dan `Top`, dan ada tiga implementasinya: `Memory` untuk tes, `File` untuk command line, `Postgres` untuk server. Satu tes, `checkStore`, dijalankan terhadap ketiganya.
- `internal/api` mengubah request HTTP menjadi panggilan store, dan `internal/cli` melakukan hal yang sama untuk command line.
- `cmd/...` merakit semuanya. Hanya kode inilah yang mengenal setiap potongan.

Di gambar ini, import hanya menunjuk ke bawah. Tidak ada bagian bawah yang mengenal bagian di atasnya.

## Perjalanan sebuah skor

Apa yang terjadi ketika game mengirim `POST /scores` dengan `{"player":"Rama","board":"easy","moves":12,"seconds":40}`:

1. **Server menerima koneksinya** (`cmd/scoreboard-server/main.go`). `http.Server` di sana punya batas waktu, jadi klien yang tidak mengirim apa-apa diputus setelah beberapa detik.
2. **Middleware berjalan, dari luar ke dalam** (`internal/api/middleware.go`, dirakit di `api.go`): `withRequestID` memberi request sebuah ID, `withLogging` mulai menghitung waktu, `withRecover` bersiap mengubah panic menjadi 500, `withCORS` memeriksa header `Origin`.
3. **Router memilih route** (`api.go`): `POST /scores` melewati `limitSubmits` lebih dulu, yang menjawab 429 kalau satu alamat mengirim terlalu banyak skor (`ratelimit.go`).
4. **Handler membaca body** (`handlers.go`, `handleAddScore`): paling banyak 1 KiB, hanya field yang dikenal, tepat satu objek JSON. Masalah di sini menjadi 400 atau 413.
5. **Aturan memutuskan** (`internal/score/score.go`, `Validate`): skor yang mustahil menjadi 422 yang menyebut field-nya.
6. **Store menyimpannya** (`internal/store/postgres.go`, `Add`): satu `INSERT` dengan parameter, yang mengembalikan ID dan waktu yang baru. Aturan `CHECK` di tabel (`migrations/001_create_scores.sql`) mengulang pemeriksaan yang paling penting.
7. **Jawabannya kembali** (`respond.go`): `201 Created` dengan skor yang tersimpan sebagai JSON. Lalu `withLogging` menulis satu baris log beserta status dan lamanya.

Error apa pun dari store menjadi 500 dengan pesan umum; error yang sebenarnya hanya masuk ke log, beserta request ID-nya.

## Membaca papan

`GET /scores?board=easy&limit=10` menempuh jalur yang sama sampai router, melewati pembatas, lalu sampai di `handleTopScores`, yang memeriksa query-nya dan memanggil `store.Top`. Di PostgreSQL itu satu `SELECT ... ORDER BY moves, seconds, created_at, id LIMIT $2`, dilayani dari index `scores_board_rank`. `Memory` dan `File` melakukan hal yang sama dengan `slices.SortFunc` dan `score.Compare`.

## Mulai dan berhenti

`run` di `cmd/scoreboard-server/main.go`, dari atas ke bawah:

1. baca pengaturan (`internal/config`), dengan melaporkan semua kesalahan sekaligus;
2. buka pool database dan periksa bahwa ia menjawab (`internal/db/db.go`);
3. jalankan migration yang belum pernah berjalan (`internal/db/migrate.go`);
4. jalankan server di sebuah goroutine;
5. tunggu Ctrl+C atau `SIGTERM`, lalu beri request yang sedang berjalan paling lama 10 detik untuk selesai.

`/healthz` menjawab selama programnya berjalan; `/readyz` juga mem-ping database.

## Mengubah sesuatu

- **Aturan baru untuk skor:** `Validate` di `internal/score/score.go`, ditambah satu baris di `TestValidate`.
- **Papan ketiga:** sebuah konstanta dan satu `case` di `Board.Pairs`, serta aturan `CHECK (board IN ...)` di file migration baru `002_...sql`. Jangan pernah mengubah migration yang sudah pernah berjalan di suatu tempat.
- **Pengaturan baru:** sebuah field dan beberapa baris di `internal/config/config.go`, satu tes di `config_test.go`, dan satu baris di `deploy/env.example`.
- **Endpoint baru:** handler di `handlers.go`, route di `api.go`, dan tes di `api_test.go` dengan `httptest`.

## Tes

| Tempat | Isinya |
| --- | --- |
| `internal/score` | aturan, table-driven, ditambah satu fuzz test |
| `internal/store` | `checkStore` terhadap ketiga store, memulai ulang, file rusak, 50 goroutine bersamaan |
| `internal/db` | migration berjalan sekali, database menolak papan yang salah |
| `internal/api` | setiap status code, CORS, request ID, rate limit, store yang panic atau gagal |
| `internal/cli` | perintah-perintahnya, exit code, dan pesannya |
| `internal/config` | nilai bawaan, setiap pengaturan, setiap kesalahan dilaporkan sekaligus |

Tes yang butuh PostgreSQL berjalan kalau `SCOREBOARD_TEST_DATABASE_URL` diatur, dan dilewati kalau tidak. Masing-masing mendapat schema-nya sendiri (`internal/db/dbtest`), jadi tes tidak pernah melihat data milik tes lain.
