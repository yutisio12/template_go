---
name: Auth Security
description: Aturan untuk JWT di cookie, refresh rotation, CSRF, RBAC, argon2, dan rate limiter. Pakai saat mengubah login/register/logout/refresh, middleware auth, cookie, permission, atau limiter.
---

# Auth Security

## Kapan dipakai

Perubahan pada `internal/modules/auth/`, `internal/platform/security/`, middleware `auth`/`csrf`/`ratelimit`, tabel `users`/`refresh_tokens`/`roles`/`permissions`, atau endpoint yang butuh otorisasi.

## Invariant — jangan dilanggar

1. JWT **disimpan di cookie**, bukan localStorage, bukan `Authorization: Bearer` sebagai client utama.
2. Cookie access & refresh: `HttpOnly`, `Secure` saat produksi, `SameSite=Lax`, `Path=/`. Cookie CSRF sengaja bisa dibaca JS.
3. Access token umur 15 menit; refresh token 7 hari.
4. Refresh token disimpan **hash** di DB (bukan plaintext), di-rotate tiap dipakai: token lama di-revoke, token baru dibuat.
5. `users.token_version` harus diverifikasi saat auth. Naikkan saat ganti password / logout semua session.
6. Semua method mutation (POST/PUT/PATCH/DELETE) wajib lewat pengecekan CSRF: header `X-CSRF-Token` == cookie `csrf_token`. **Termasuk endpoint login/register.**
7. Otorisasi hanya lewat middleware `RequireRole` / `RequirePermission`. Jangan menaruh `if role == ...` di controller.
8. Password hanya argon2id. Jangan pernah log password, token, atau secret.
9. Secret (JWT_SECRET, dsb) hanya dari `config.Config` / env, tidak hardcode, tidak di `.env.example` dengan nilai asli.
10. Rate limit: global per-IP + strict limit untuk `/auth/login` (IP + email). Response `429` dengan header `Retry-After` dan `X-RateLimit-*`.
11. Jangan pernah mengembalikan `password_hash`, `token_version`, atau hash refresh token di DTO response.

## File yang perlu dibaca

- `internal/platform/security/jwt.go`, `password.go`, `csrf.go`, `token_store.go`
- `internal/platform/http/middleware/auth.go`, `csrf.go`, `ratelimit.go`
- `internal/modules/auth/*`
- `internal/modules/role/*`
- `migrations/` untuk `users`, `refresh_tokens`, `roles`, `permissions`

## Alur yang harus tetap benar

- **Login:** validasi DTO → cari user by email → verify argon2 → cek status aktif → terbitkan access + refresh → simpan hash refresh → set cookie access/refresh/csrf → return `AuthResponse` (tanpa field sensitif).
- **Refresh:** baca cookie refresh → hash → cari di DB → cek belum revoke & belum expired → cek `token_version` → revoke lama → terbitkan baru → set cookie.
- **Logout:** revoke refresh token saat ini → clear ketiga cookie. `logout-all` menaikkan `token_version`.
- **Me:** ambil user dari context yang diisi middleware auth → return profil + roles + permissions lewat DTO.

## Test wajib

- [ ] Sign/verify access & refresh, termasuk token expired & secret salah.
- [ ] Cookie memiliki atribut `HttpOnly`, `Secure` (di mode prod), `SameSite`, `Path`.
- [ ] Refresh rotation: token lama tidak bisa dipakai ulang.
- [ ] CSRF: mutation tanpa/`X-CSRF-Token` salah → `403`, GET tidak perlu CSRF.
- [ ] RBAC: role/permission kurang → `403`, bukan `401`.
- [ ] Rate limit: setelah melewati batas → `429` + `Retry-After`.
- [ ] Response login/me tidak mengandung `password_hash` / token hash.

## Red flag — berhenti dan tanya user

- Diminta menyimpan JWT di localStorage / mengirim token di body.
- Diminta menonaktifkan CSRF "biar gampang".
- Diminta menyimpan refresh token plaintext.
- Diminta mengizinkan mutation tanpa role check.
- Diminta menaikkan limit login sampai tidak ada proteksi brute-force.

## Selesai

Jalankan skill `go-verify`, lalu ringkas perubahan auth/cookie/CSRF/RBAC yang tersentuh.
