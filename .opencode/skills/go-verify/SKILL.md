---
name: Go Verify
description: Checklist verifikasi sebelum menyatakan pekerjaan Go selesai — format, vet, test, sqlc diff, swagger, dan smoke test. Pakai di akhir setiap task implementasi atau saat diminta review/cek.
---

# Go Verify

## Kapan dipakai

Sebelum mengatakan "selesai", setelah mengubah kode Go/SQL, atau saat user meminta review/pengecekan.

## Jalankan berurutan

```powershell
gofmt -l .
go vet ./...
make test
make sqlc
git status --short
git diff -- internal/generated/db
```

Tambahkan bila relevan:

```powershell
make swagger          # kalau endpoint/annotation berubah
make migrate-up       # kalau migrasi berubah (DB lokal/test)
make build            # kalau ada perubahan wiring/entrypoint
```

## Kriteria lulus

- [ ] `gofmt -l .` **kosong**.
- [ ] `go vet ./...` tidak error.
- [ ] `make test` hijau; tidak ada test yang di-skip/dinonaktifkan.
- [ ] `make sqlc` sukses dan `git diff -- internal/generated/db` hanya berisi hasil regenerate yang memang diharapkan — **tidak ada edit manual**.
- [ ] Tidak ada file `.env`, secret, atau token yang masuk ke git.
- [ ] Endpoint baru punya test handler + test service.
- [ ] Perubahan modul mengikuti `add-module`; DB mengikuti `db-change`; auth mengikuti `auth-security`.
- [ ] Tidak ada import yang melanggar arah dependency `controller → service → repository → entity`.
- [ ] Response error lewat `AppError`, bukan string mentah.

## Smoke test manual (bila server bisa dijalankan)

```powershell
make run
# lalu:
curl http://localhost:8080/health/live
curl http://localhost:8080/health/ready
```

Untuk endpoint auth, cek header `Set-Cookie` (HttpOnly/Secure/SameSite), CSRF `403`, RBAC `403`, rate limit `429`.

## Format laporan

Ringkas dalam Bahasa Indonesia:

1. **Perubahan** — 1–3 bullet.
2. **Verifikasi** — daftar perintah + hasil (lolos/gagal).
3. **Catatan / risiko** — misalnya migrasi destruktif, dependency baru, atau hal yang perlu keputusan user.
4. Jika ada yang gagal: **jangan** bilang selesai. Perbaiki atau laporkan blocker secara eksplisit.
