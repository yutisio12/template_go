---
name: Add Module
description: Buat module fitur/CRUD baru di boilerplate Go ini — controller, service, repository, entity, DTO, registrasi, dan test. Pakai saat user meminta endpoint, resource, atau module baru.
---

# Add Module

## Kapan dipakai

User meminta fitur/resource/endpoint baru, misalnya "tambah modul artikel", "bikin CRUD product", "tambah endpoint X".

## Langkah

1. Baca `AGENTS.md`, `docs/plan.md`, dan module referensi yang sudah ada (`internal/modules/user/` atau `internal/modules/auth/`). **Jangan mengarang pola baru.**
2. Tentukan: nama module (singular, lowercase), path resource, method HTTP, field request/response, dan permission RBAC yang dipakai. Kalau ada yang ambigu, **tanya user dulu** sebelum menulis file.
3. Kalau butuh tabel/kolom/query baru, jalankan skill `db-change` dulu dan selesaikan `make sqlc` sebelum menulis service.
4. Buat file dengan urutan ini (semua di `internal/modules/<module>/`):
   `<module>_entity.go` → `<module>_dto.go` → `<module>_repository.go` → `<module>_service.go` → `<module>_controller.go` → `<module>_module.go` → `<module>_test.go`.
5. Daftarkan module di `internal/app/app.go` lewat `<module>.Register(r, deps)`.
6. Tambahkan annotation Swagger di controller.
7. Jalankan skill `go-verify` sebelum menyatakan selesai.

## Template ringkas

`article_entity.go` — domain murni, tanpa tag json/db:

```go
package article

type Article struct {
	ID        uuid.UUID
	Title     string
	Content   string
	AuthorID  uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}
```

`article_dto.go` — request + response + mapper eksplisit:

```go
type CreateArticleRequest struct {
	Title   string `json:"title" validate:"required,max=200"`
	Content string `json:"content" validate:"required"`
}

type ArticleResponse struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

func ToResponse(a Article) ArticleResponse {
	return ArticleResponse{ID: a.ID, Title: a.Title}
}
```

`article_repository.go` — hanya query, terima `DBTX`:

```go
type Repository struct{ db database.DBTX }

func NewRepository(db database.DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (Article, error) {
	q := dbgen.New(r.db) // alias package hasil sqlc
	row, err := q.GetArticle(ctx, id)
	// mapping row -> entity, return error apa adanya
}
```

`article_service.go` — logika bisnis + transaksi:

```go
type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, req CreateArticleRequest) (Article, error) {
	// validasi bisnis, lalu s.repo.Create(...)
}
```

`article_controller.go` — bind + validasi + panggil service + response:

```go
type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateArticleRequest
	if err := httphelp.DecodeAndValidate(r, &req); err != nil {
		httphelp.WriteError(w, r, err)
		return
	}
	article, err := c.svc.Create(r.Context(), req)
	if err != nil {
		httphelp.WriteError(w, r, err)
		return
	}
	httphelp.WriteOK(w, r, ToResponse(article), nil)
}
```

`article_module.go` — satu titik wiring:

```go
type Deps struct{ DB database.DBTX }

func Register(r chi.Router, d Deps) {
	repo := NewRepository(d.DB)
	svc := NewService(repo)
	ctrl := NewController(svc)

	r.Route("/articles", func(r chi.Router) {
		r.With(middleware.RequirePermission("article:read")).Get("/", ctrl.List)
		r.With(middleware.RequirePermission("article:write")).Post("/", ctrl.Create)
	})
}
```

> Sesuaikan nama helper/platform dengan kode yang benar-benar ada. Kalau helper belum ada, buat di `internal/platform/http/`, bukan di module.

## Checklist

- [ ] Nama file/package konsisten, singular lowercase.
- [ ] Tidak ada tag `json`/`db` di entity.
- [ ] Tidak ada entity dikirim langsung dari controller.
- [ ] Controller tidak menyentuh repository/DB; service tidak mengimpor `net/http`.
- [ ] Request pakai tag `validate`, error pakai `AppError`.
- [ ] Module terdaftar di `internal/app/app.go`.
- [ ] Permission RBAC terpasang via middleware.
- [ ] Ada unit test service + test handler (`httptest`), termasuk kasus error.
- [ ] `gofmt`, `go vet`, `make test` lolos.
