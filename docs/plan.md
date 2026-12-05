# Rencana Boilerplate REST API Go — Monolith

> Status: **Final / disetujui** (2026-11-29).
> Source of truth: file ini (`docs/plan.md`). Salinan OpenCode: `~/.opencode/plan/plan.md`.
> Jika keduanya berbeda, yang di repo yang berlaku.

## 1. Tujuan

Boilerplate REST API monolitik Go yang rapi, siap dipakai ulang, dengan:

- Autentikasi JWT yang disimpan di **cookie** (bukan localStorage), lengkap dengan refresh rotation.
- Role-based access control (RBAC).
- Rate limiter per-IP + limiter ketat untuk endpoint login.
- DTO terpisah dari entity (entity tidak pernah bocor ke response).
- Struktur per-module ala Spring Boot: satu folder module berisi controller, service, repository, entity, DTO, dan file registrasi.

## 2. Prinsip desain (tidak bisa dinegosiasi)

1. Monolith satu binary. Tidak ada microservice, message broker, atau service mesh.
2. Dependency arahnya satu arah: `controller → service → repository → entity`.
   - Controller **dilarang** memanggil repository.
   - Repository **dilarang** mengimpor package `http`, DTO, atau service.
   - Entity murni domain, tanpa tag `json`/`db`.
3. Semua wiring terpusat di `internal/app/app.go`. Module hanya punya `Register(...)`.
4. Kode hasil `sqlc` di `internal/generated/db` **dilarang diedit manual**. Ubah `queries/*.sql`, lalu `make sqlc`.
5. Semua input/output HTTP lewat DTO + mapper eksplisit. Response tidak pernah mengembalikan entity langsung.
6. Semua error ke client lewat `AppError` + envelope konsisten. Tidak ada `err.Error()` mentah di response.
7. Konfigurasi hanya lewat struct `config.Config`. Tidak ada `os.Getenv` di kode bisnis.
8. Fitur baru harus mengikuti skill `add-module`; perubahan DB harus mengikuti skill `db-change`.

## 3. Stack final

| Area | Pilihan |
|---|---|
| Go | 1.26 (`go.mod`: `go 1.26.0`) |
| Router | `github.com/go-chi/chi/v5` + `net/http` murni |
| DB | PostgreSQL 16 via `pgxpool` |
| Query | `sqlc` — SQL di `queries/*.sql`, generate ke `internal/generated/db` |
| Migrasi | `golang-migrate` (`migrations/*.up.sql` / `.down.sql`) |
| JWT | `github.com/golang-jwt/jwt/v5` |
| Password | `golang.org/x/crypto/argon2` (argon2id) |
| Rate limit | `golang.org/x/time/rate` + interface `Limiter` (implementasi memory, adapter Redis bisa ditambah belakangan) |
| Validasi | `github.com/go-playground/validator/v10` |
| Logging | `log/slog` (stdlib) |
| Config | `godotenv` + `caarlos0/env/v11`, validasi saat startup |
| Test | `testify`, `httptest`, `mockery` atau mock manual |
| Docs | `swaggo/swag` |
| Infra | Dockerfile + docker-compose (Postgres; Redis sebagai profil opsional) |

## 4. Struktur folder target

```
template_go/
├── cmd/api/main.go                  # config → infra → wiring → server → graceful shutdown
├── internal/
│   ├── app/app.go                   # DI manual, daftar semua module
│   ├── config/config.go             # struct + loader + validasi
│   ├── generated/db/                # HASIL sqlc, jangan diedit
│   ├── platform/
│   │   ├── database/                # pool, DBTX, WithTx(), migrator
│   │   ├── http/
│   │   │   ├── response.go          # envelope success/error + meta
│   │   │   ├── errors.go            # AppError → HTTP status + error code
│   │   │   ├── validator.go
│   │   │   ├── router.go            # /api/v1 + route module
│   │   │   └── middleware/          # request-id, recover, logger, CORS, auth, csrf, ratelimit
│   │   ├── security/                # jwt.go, password.go, csrf.go, token_store.go
│   │   ├── ratelimit/               # limiter.go (interface), memory.go
│   │   └── logger/logger.go
│   └── modules/
│       ├── auth/                    # auth_module.go, _controller, _service, _repository, _entity, _dto, _test
│       ├── user/                    # pola identik
│       ├── role/                    # roles, permissions, join tables
│       └── health/                  # live & ready
├── migrations/                      # SQL up/down + seed role & permission
├── queries/                         # sumber SQL untuk sqlc
├── docs/                            # swagger generated + plan.md (source of truth)
├── sqlc.yaml
├── Makefile
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── AGENTS.md                        # rules project
└── README.md
```

## 5. Kontrak tiap module

File: `<module>_<layer>.go`, package name = nama module (singular, lowercase).

| File | Isi | Larangan |
|---|---|---|
| `_entity.go` | struct domain murni | tag `json`/`db`, import `net/http` |
| `_dto.go` | request (tag `validate`) + response + `toResponse()` | mengembalikan entity ke handler |
| `_repository.go` | terima `DBTX`, panggil sqlc, return entity | logika bisnis, HTTP |
| `_service.go` | logika bisnis + `db.WithTx()` | import `net/http`, bikin response |
| `_controller.go` | bind + validasi DTO → service → `response.OK/Fail` | logika bisnis, akses DB |
| `_module.go` | `Register(r chi.Router, d Deps)` | logika bisnis |
| `_test.go` | unit service (mock repo) + handler (`httptest`) | — |

Mapping Spring Boot: `@Controller → *_controller.go`, `@Service → *_service.go`, `@Repository → *_repository.go`, `@Entity → *_entity.go`, `DTO → *_dto.go`, `@Module → *_module.go` + `internal/app/app.go`.

## 6. Auth, RBAC & security checklist

- `POST /api/v1/auth/register|login|refresh|logout`, `GET /api/v1/auth/me`.
- Access token JWT 15 menit + refresh token 7 hari, keduanya cookie `HttpOnly; Secure; SameSite=Lax`, `Path=/`.
- Refresh token disimpan **hash** di tabel `refresh_tokens`, di-rotate tiap dipakai (revoke lama, insert baru).
- `users.token_version` untuk global revoke (password change / logout all).
- CSRF double-submit: cookie `csrf_token` + header `X-CSRF-Token` wajib untuk POST/PUT/PATCH/DELETE.
- RBAC: tabel `roles`, `permissions`, `user_roles`, `role_permissions`; middleware `RequireRole(...)` / `RequirePermission(...)`.
- Rate limit: global 100 req/menit/IP, `login` 5 req/menit/IP (+ kunci email), response `429` + `Retry-After` + `X-RateLimit-*`.
- Password argon2id. Secret hanya dari env, tidak ada di repo.
- Response envelope:
  - sukses: `{"success":true,"data":...,"meta":{"request_id", pagination}}`
  - gagal: `{"success":false,"error":{"code","message","details"},"meta":{...}}`

## 7. Endpoint awal

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| GET | `/health/live`, `/health/ready` | public | readiness cek DB |
| POST | `/api/v1/auth/register` | public | buat user + assign role default |
| POST | `/api/v1/auth/login` | public | set cookie access + refresh + csrf |
| POST | `/api/v1/auth/refresh` | cookie refresh | rotate refresh |
| POST | `/api/v1/auth/logout` | cookie access | revoke refresh, clear cookie |
| GET | `/api/v1/auth/me` | access + CSRF tidak perlu | profil + roles/permissions |
| GET/POST/GET{id}/PATCH/DELETE | `/api/v1/users` | `user:read` / `user:write` | CRUD + pagination/filter DTO |

## 8. Fase implementasi

### Fase 0 — Fondasi
- [ ] `go.mod`, update `.gitignore`, `.env.example`
- [ ] `config.Config` + loader + validasi startup
- [ ] `slog` logger
- [ ] Makefile (`run`, `test`, `sqlc`, `migrate-up`, `migrate-down`, `swagger`, `lint`, `docker-up`)
- [ ] Dockerfile + docker-compose (Postgres 16, Redis profil opsional)
- **Acceptance:** `go build ./...`, `make help`

### Fase 1 — Database & sqlc
- [ ] Migrasi init: users, roles, permissions, user_roles, role_permissions, refresh_tokens
- [ ] Seed role `admin`/`user` + permission
- [ ] `queries/*.sql` + `sqlc.yaml` → `internal/generated/db`
- [ ] `pgxpool`, `DBTX`, `WithTx()`, migrator, health repository
- **Acceptance:** `make migrate-up && make sqlc && go build ./...`

### Fase 2 — Platform HTTP
- [ ] `response.go`, `errors.go`, `validator.go`, `router.go`
- [ ] Middleware: request-id, recover, logger, CORS, ratelimit, CSRF
- [ ] Auth middleware (placeholder dulu, dipakai fase 4)
- **Acceptance:** `GET /health/live` dan `/health/ready` balas envelope sukses

### Fase 3 — Security
- [ ] JWT sign/verify access + refresh, claims + `token_version`
- [ ] Argon2id hash/verify
- [ ] CSRF generate/verify
- [ ] Refresh token store (hash, revoke, rotate)
- **Acceptance:** unit test sign/verify + test atribut cookie (HttpOnly/Secure/SameSite)

### Fase 4 — Module
- [ ] Module `auth` (register, login, refresh, logout, me)
- [ ] Module `role` + middleware RBAC
- [ ] Module `user` CRUD lengkap dengan pagination/filter DTO
- [ ] Module `health`
- **Acceptance:** test alur auth + cookie + 403 RBAC + 429 rate limit

### Fase 5 — Wiring & entrypoint
- [ ] `internal/app/app.go` daftarkan semua module
- [ ] `cmd/api/main.go` + graceful shutdown (SIGINT/SIGTERM)
- **Acceptance:** `docker compose up` lalu smoke test semua endpoint

### Fase 6 — Kualitas & docs
- [ ] Unit test service + handler, contoh integration test
- [ ] Swagger annotations + `make swagger`
- [ ] README: cara jalan, cara nambah modul, konvensi error code
- **Acceptance:** `make test`, `go vet ./...`, swagger ter-generate

## 9. Definition of done (setiap task)

1. `gofmt -l .` kosong.
2. `go vet ./...` lolos.
3. `make test` lolos.
4. `make sqlc` tidak menghasilkan diff manual di `internal/generated/db`.
5. Endpoint baru punya test handler + test service.
6. Tidak ada secret, entity mentah, atau `os.Getenv` di kode bisnis.
7. Perubahan modul mengikuti skill `add-module`; perubahan DB mengikuti skill `db-change`; perubahan auth mengikuti skill `auth-security`; sebelum selesai jalankan skill `go-verify`.

## 10. Di luar scope (jangan ditambah tanpa persetujuan)

- Microservice, gRPC, Kafka/RabbitMQ, GraphQL.
- GORM / ORM lain pengganti sqlc.
- JWT di localStorage / header `Authorization` sebagai pengganti cookie.
- Session store Redis (adapter boleh disiapkan, tapi default in-memory).
- Framework DI reflection-based (wire/fx) — wiring manual saja.
