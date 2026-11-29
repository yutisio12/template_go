# Project rules — template_go

Boilerplate REST API Go, monolit, satu binary. Rencana lengkap ada di [`docs/plan.md`](docs/plan.md) — **baca dulu** sebelum mengerjakan fitur apa pun. Ikuti fase dan acceptance criteria di sana.

## Urutan kerja wajib

1. Baca `docs/plan.md` dan bagian yang relevan.
2. Muat skill yang cocok: `add-module` (fitur/module baru), `db-change` (schema/query), `auth-security` (auth/cookie/CSRF/RBAC/rate limit), `go-verify` (sebelum menyatakan selesai).
3. Lihat module yang sudah ada sebagai referensi (`internal/modules/user/` atau `auth/`) sebelum membuat pola baru.
4. Kerjakan inkremental, lalu verifikasi.

## Arsitektur & dependency

- Arah dependency: `controller → service → repository → entity`. Tidak boleh mundur atau melompati layer.
- Controller dilarang memanggil repository / sqlc / DB. Service dilarang mengimpor `net/http` atau menulis response.
- Repository hanya terima `DBTX` (`*pgxpool.Pool` atau `pgx.Tx`), panggil fungsi hasil sqlc, return entity atau `error`.
- Entity = struct domain murni, **tanpa tag `json`/`db`**, tanpa import `net/http`.
- DTO request/response + mapper eksplisit ada di `_dto.go`. Entity tidak pernah dikirim langsung ke client.
- Semua wiring (constructor repo → service → controller) hanya di `internal/app/app.go`. Module hanya mengekspos `Register(r chi.Router, d Deps)`.
- Penamaan file `<module>_<layer>.go` (snake_case), package = nama module singular lowercase.
- Pagination & filter melalui DTO request, response bawa `meta`.

## Database & sqlc

- `internal/generated/db/**` **HASIL GENERATE — jangan diedit manual**.
- Perubahan schema: tulis `migrations/<nomor>_<nama>.up.sql` + `.down.sql`, lalu `queries/<module>.sql`, lalu `make sqlc`.
- Migrasi yang sudah ter-apply tidak boleh diubah. Tambah migrasi baru.
- Dilarang migrate destruktif (DROP COLUMN/TABLE, TRUNCATE) tanpa konfirmasi user.
- Query sqlc memakai named parameter `:field`, bukan `$1`, agar generate rapi.

## HTTP, error & config

- Semua response lewat `platform/http/response.go` (envelope `success/data/meta` atau `success/error/meta`).
- Semua error bisnis dibungkus `AppError` dengan kode + HTTP status. Jangan kirim `err.Error()` mentah.
- Validasi input pakai tag `validate` + `platform/http/validator.go`, di controller sebelum panggil service.
- Semua config dari `config.Config` (env). Tidak ada `os.Getenv` di luar package `config`. Tidak ada secret di repo, hanya di `.env.example` sebagai placeholder.
- Request ID dari middleware harus ikut ke log dan `meta` response.
- CORS, recover, logger, rate limit, CSRF, auth middleware dipasang terpusat di `platform/http/router.go`, bukan per-controller.

## Auth & security

- JWT **di cookie**, bukan localStorage dan bukan `Authorization: Bearer` untuk client utama.
- Cookie access + refresh: `HttpOnly`, `Secure` di produksi, `SameSite=Lax`, `Path=/`. Cookie CSRF boleh dibaca JS.
- Refresh token disimpan **hash** di DB, di-rotate saat dipakai, bisa di-revoke. `token_version` dipakai untuk global logout.
- Method POST/PUT/PATCH/DELETE wajib lolos CSRF middleware (`X-CSRF-Token` vs cookie).
- Otorisasi lewat middleware `RequireRole` / `RequirePermission`, bukan `if` di dalam controller.
- Password hanya argon2id. Jangan pernah log password/token/secret.
- Perubahan area ini wajib baca skill `auth-security`.

## Testing & verification

- Setiap service punya unit test dengan mock repository. Setiap handler punya test `httptest` (status + body + cookie).
- Sebelum bilang "selesai": jalankan skill `go-verify`, atau minimal:
  - `gofmt -l .` (kosong)
  - `go vet ./...`
  - `make test`
  - `make sqlc` lalu pastikan `internal/generated/db` tidak berubah secara manual
- Perbaiki test yang gagal; jangan menonaktifkan test untuk membuat hijau.

## Disiplin scope

- Monolitik. Jangan tambah microservice, gRPC, broker, GraphQL, GORM, atau DI framework tanpa persetujuan.
- Jangan menambah dependency baru tanpa alasan yang jelas dan tanpa memberi tahu user.
- Jangan membuat file "util" umum untuk logika yang hanya dipakai satu module — taruh di module itu.
- Dokumentasi dan penjelasan dalam Bahasa Indonesia; identifier kode dan commit message dalam Bahasa Inggris.
- Commit kecil dan bermakna, format conventional commit (`feat:`, `fix:`, `refactor:`, `test:`, `docs:`).
