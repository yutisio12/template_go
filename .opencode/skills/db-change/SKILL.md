---
name: DB Change
description: Ubah schema PostgreSQL, migrasi golang-migrate, query sqlc, dan regenerate internal/generated/db. Pakai saat ada perubahan tabel, kolom, index, seed, atau query.
---

# DB Change

## Kapan dipakai

Perubahan schema (tabel/kolom/index/constraint/seed) atau perubahan query yang dipakai repository.

## Urutan wajib (jangan dibolak-balik)

1. Cek nomor migrasi terakhir di `migrations/`. Gunakan nomor berikutnya dengan format `NNNNNN_nama.up.sql` dan `NNNNNN_nama.down.sql`.
2. Tulis `UP` dan `DOWN`. `DOWN` harus benar-benar membalik `UP`. Migrasi bersifat **forward-only**: jangan pernah mengubah file yang sudah ter-apply.
3. Hindari perubahan destruktif (DROP TABLE/COLUMN, TRUNCATE, UPDATE massal) tanpa konfirmasi user. Kalau terpaksa, jelaskan dampaknya dulu.
4. Tulis/update query di `queries/<module>.sql`:
   - pakai named parameter sqlc `sqlc.arg(id)`, `sqlc.arg(email)`, **bukan** `$1` dan bukan `:id` (parser sqlc menolak `:name` pada engine postgresql);
   - nama query jelas: `GetUserByID`, `ListUsers`, `CreateUser`, `UpdateUser`, `DeleteUser`;
   - kolom yang di-`SELECT` eksplisit, hindari `SELECT *`.
5. Sesuaikan `sqlc.yaml` hanya kalau menambah paket query baru.
6. Jalankan `make sqlc`. Hasilnya muncul di `internal/generated/db/`.
7. **Dilarang** mengedit `internal/generated/db/**` manual. Kalau hasil generate salah, perbaiki query/migrasi lalu generate ulang.
8. Update repository module agar memanggil fungsi generate yang baru. Jangan membuat SQL manual di repository.
9. Tambah/ubah test yang menyentuh query (unit dengan mock + bila perlu integration test).
10. Jalankan skill `go-verify`.

## Checklist migrasi

- [ ] Nomor migrasi monoton dan belum dipakai.
- [ ] File `.up.sql` dan `.down.sql` keduanya ada dan seimbang.
- [ ] `NOT NULL` punya default atau di-backfill di migrasi yang sama.
- [ ] FK punya index di kolom referensi.
- [ ] Kolom `created_at`/`updated_at` mengikuti konvensi tabel existing.
- [ ] Seed (role/permission) idempoten (`ON CONFLICT DO NOTHING`).
- [ ] `make migrate-up` dan `make migrate-down` lolos di database lokal/test.
- [ ] `make sqlc` lolos, `go build ./...` lolos.

## Contoh

`migrations/000002_add_article.up.sql`

```sql
CREATE TABLE articles (
    id uuid PRIMARY KEY,
    author_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title varchar(200) NOT NULL,
    content text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_articles_author_id ON articles(author_id);
```

`queries/article.sql`

```sql
-- name: GetArticle :one
SELECT id, author_id, title, content, created_at, updated_at
FROM articles
WHERE id = sqlc.arg(id);

-- name: ListArticles :many
SELECT id, author_id, title, content, created_at, updated_at
FROM articles
ORDER BY created_at DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);
```

> Hindari nama argumen yang merupakan keyword SQL (`limit`, `offset`, `order`). Pakai `page_limit`, `page_offset`, dll.
> Setelah mengubah query, jalankan `.bin/sqlc generate` dan pastikan `internal/generated/db` hanya berisi hasil generate.
