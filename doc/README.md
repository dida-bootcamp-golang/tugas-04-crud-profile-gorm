# Penjelasan Alur Kode

Catatan belajar untuk memahami project ini, berdasarkan kode yang ada di repo (bukan teori umum).

## 1. Struktur folder dan tugasnya

| Folder | Isi | Tugas |
|--------|-----|-------|
| `main.go` | `init()` dan `main()` | load config, buka koneksi DB, AutoMigrate, jalankan Gin, tutup koneksi saat berhenti |
| `environment/` | `config.json` | konfigurasi port server dan URL database |
| `common/config/` | `setup.go`, `postgre/postgres.go` | baca config pakai Viper, buka/tutup koneksi GORM |
| `common/dto/` | `api.go` | struct `ApiResponse`, `ApiResponseMeta`, `MetaUsecaseResponse` |
| `common/handler/api/` | `api_response.go` | helper `ApiResponse()` untuk kirim JSON dengan format `meta` + `data` |
| `common/handler/log/` | `log.go` | helper `Logrus()` |
| `common/helper/` | `time.go` | waktu Asia/Jakarta untuk `meta.time` |
| `internal/model/postgres/` | `profile.go` | model GORM = bentuk tabel `profile` |
| `app/features/profile/utils/dto/` | `profile.go` | `ProfileRequest` (input + aturan validasi) dan `ProfileResponse` (output) |
| `app/features/profile/handler/` | `index.go`, `profile.go` | layer HTTP |
| `app/features/profile/usecase/` | `index.go`, `profile.go` | layer bisnis |
| `app/features/profile/repository/postgres/` | `index.go`, `profile.go` | layer database |
| `app/route/` | `profile.go` | merangkai repository, usecase, dan handler lalu mendaftarkan endpoint |

Polanya **feature-based**: semua yang berhubungan dengan profile ada di `app/features/profile`. Kalau nanti ada fitur lain (misalnya `product`), cukup buat folder `app/features/product` dengan isi yang sama, plus satu file route.

## 2. Tanggung jawab tiap bagian

**Model** (`internal/model/postgres/profile.go`). Struct `Profile` dengan tag `gorm:"..."` yang menjelaskan kolom tabel: nama kolom, tipe, primary key, `not null`, dan `autoCreateTime`/`autoUpdateTime`. Method `TableName()` memaksa nama tabel jadi `profile`. Model hanya dipakai di repository.

**DTO** (`utils/dto/profile.go`).
- `ProfileRequest` adalah data yang boleh dikirim client. Tag `binding` berisi aturan validasinya. Client tidak bisa mengirim `id` atau `created_at` karena field itu memang tidak ada di sini.
- `ProfileResponse` adalah data yang dikirim balik ke client.

Model dan DTO dipisah supaya bentuk tabel tidak otomatis jadi bentuk API.

**Handler** (`handler/profile.go`). Hanya mengurus HTTP:
- baca `:id` dari URL (`paramID`),
- baca dan validasi body (`ShouldBindJSON`),
- panggil usecase,
- ubah hasilnya jadi status code dan JSON (`statusCode` + `api.ApiResponse`).

Handler tidak menyentuh database.

**Usecase** (`usecase/profile.go`). Berisi proses bisnis:
- merapikan input (`normalize`: trim spasi, email jadi huruf kecil),
- menolak email yang sudah dipakai profile lain,
- menerjemahkan error teknis GORM (`gorm.ErrRecordNotFound`) jadi error bisnis (`ErrProfileNotFound`).

Usecase tidak tahu apa-apa soal HTTP, jadi tidak ada `gin.Context` dan status code di sini.

**Repository** (`repository/postgres/profile.go`). Satu-satunya tempat yang menjalankan query GORM. Repository mengubah model menjadi `ProfileResponse` (`toResponse`) dan mengembalikan error apa adanya.

**Route** (`app/route/profile.go`). Membuat object tiap layer, menyambungkannya, lalu mendaftarkan endpoint ke Gin.

## 3. Kontrak antar layer

Kontrak = interface. Setiap layer hanya tahu interface layer di bawahnya, tidak tahu isi struct-nya.

```go
// handler/index.go
type HandlerProfileInterface interface {
	GetProfiles(c *gin.Context)
	GetProfile(c *gin.Context)
	CreateProfile(c *gin.Context)
	UpdateProfile(c *gin.Context)
	DeleteProfile(c *gin.Context)
}

// usecase/index.go
type UsecaseProfileInterface interface {
	GetProfiles() (meta dtoCommon.MetaUsecaseResponse, res []dtoFeature.ProfileResponse)
	GetProfile(id int64) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	CreateProfile(req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	UpdateProfile(id int64, req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	DeleteProfile(id int64) (meta dtoCommon.MetaUsecaseResponse)
}

// repository/postgres/index.go
type RepositoryProfileInterface interface {
	FindProfiles(order string) (data []dto.ProfileResponse, err error)
	FirstProfile(where clause.Expr) (data dto.ProfileResponse, err error)
	StoreProfile(req dto.ProfileRequest) (data dto.ProfileResponse, err error)
	UpdateProfile(id int64, req dto.ProfileRequest) (data dto.ProfileResponse, err error)
	DeleteProfile(id int64) (err error)
}
```

Yang perlu diperhatikan:

- **Handler ke usecase:** handler mengirim `id` (sudah berupa `int64`) dan/atau `ProfileRequest` (sudah lolos validasi). Usecase membalas `MetaUsecaseResponse` + data. Kalau `meta.Error != nil`, berarti gagal. Ini pola yang sama dengan `Login`/`Register` di boilerplate.
- **Usecase ke repository:** repository membalas `(data, err)` gaya Go biasa. Usecase yang membungkus `err` jadi `MetaUsecaseResponse` dengan `title` dan `message` untuk client.
- **Tipe data yang lewat antar layer sama**, yaitu `ProfileRequest` masuk dan `ProfileResponse` keluar. Model `Profile` tidak pernah keluar dari repository.
- `FirstProfile` menerima `clause.Expr` (dari `gorm.Expr("id = ?", id)`), sama seperti `FirstUser` di boilerplate. Jadi satu fungsi bisa dipakai untuk cari berdasarkan id maupun email.

## 4. Interface dan constructor

Setiap layer punya 3 bagian di `index.go`:

```go
type UsecaseProfileInterface interface { ... }   // kontrak

type UsecaseProfileStruct struct {               // implementasi + dependency yang dibutuhkan
	RepositoryPostgreProfile postgreRepo.RepositoryProfileInterface
}

func NewUsecaseProfile(repo postgreRepo.RepositoryProfileInterface) UsecaseProfileInterface {
	return &UsecaseProfileStruct{RepositoryPostgreProfile: repo}   // constructor
}
```

- Struct menyimpan dependency-nya sebagai **interface**, bukan struct konkret. Usecase tidak peduli repository-nya pakai Postgres, Mongo, atau data palsu untuk testing. Yang penting method-nya sesuai kontrak.
- Constructor mengembalikan **interface**, jadi pemanggil hanya bisa memakai method yang ada di kontrak.
- Method-nya ditulis terpisah di `profile.go` dengan receiver pointer, contohnya `func (u *UsecaseProfileStruct) GetProfile(...)`.

## 5. Dependency injection dan route wiring

Semua dirangkai di `app/route/profile.go`:

```go
repositoryPostgreProfile := postgres.NewRepositoryProfile(dep.DbProfile)   // butuh *gorm.DB
usecaseProfile := usecase.NewUsecaseProfile(repositoryPostgreProfile)        // butuh repository
handlerProfile := handler.NewHandlerProfile(usecaseProfile)                  // butuh usecase

v1 := ginEngine.Group("/api/v1")
v1.GET("/profiles", handlerProfile.GetProfiles)
...
```

Dependency di-*inject* lewat parameter constructor, dari bawah ke atas: DB masuk ke repository, repository ke usecase, usecase ke handler. `dep.DbProfile` diambil dari `postgre.ClientPostgre`, yaitu koneksi global yang sudah dibuka di `main.go`. `ginEngine.Group("/api/v1")` membuat prefix, jadi semua endpoint profile otomatis diawali `/api/v1`.

`main.go` cukup memanggil `route.DomainProfile(ginEngine)`.

## 6. Gin binding dan validasi

```go
type ProfileRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=255"`
	Email   string `json:"email" binding:"required,email"`
	Phone   string `json:"phone" binding:"omitempty,numeric,min=10,max=15"`
	Address string `json:"address"`
	Gender  string `json:"gender" binding:"required,oneof=L P"`
}
```

`c.ShouldBindJSON(&req)` di handler melakukan 2 hal:

1. **Decode JSON** ke struct berdasarkan tag `json`. Kalau JSON-nya rusak, langsung error (skenario Bruno 04).
2. **Validasi** berdasarkan tag `binding` memakai library `go-playground/validator` yang sudah ada di dalam Gin:
   - `required` artinya wajib ada dan tidak kosong (skenario 05),
   - `email` artinya harus format email (skenario 06),
   - `oneof=L P` artinya hanya boleh `L` atau `P` (skenario 07),
   - `omitempty` artinya kalau kosong, aturan setelahnya dilewati.

Kalau error, handler langsung `return` setelah kirim 400, jadi usecase tidak pernah dipanggil. Validasi yang butuh database (email sudah dipakai atau belum) tidak bisa lewat tag, jadi dilakukan di usecase. Ini sesuai materi pertemuan 3: validasi format di handler, aturan bisnis di layer bisnis.

## 7. GORM dan PostgreSQL

Koneksi dibuat di `common/config/postgre/postgres.go`:

```go
db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{...})
sqlDB.SetMaxOpenConns(100)   // connection pool, seperti materi pertemuan 4
ClientPostgre = db
```

Lalu `main.go` menjalankan `AutoMigrate(&postgres.Profile{})`. GORM membaca tag di model lalu membuat tabel `profile` kalau belum ada (atau menambah kolom yang kurang). Itu sebabnya tidak perlu menulis `CREATE TABLE` manual.

Query di repository, dan SQL yang dihasilkan GORM:

| Method | GORM | Kira-kira SQL-nya |
|--------|------|-------------------|
| FindProfiles | `Model(...).Order("id asc").Find(&list)` | `SELECT * FROM profile ORDER BY id asc` |
| FirstProfile | `Where(gorm.Expr("id = ?", 1)).First(&p)` | `SELECT * FROM profile WHERE id = $1 ORDER BY id LIMIT 1` |
| StoreProfile | `Create(&p)` | `INSERT INTO profile (...) VALUES (...) RETURNING id` |
| UpdateProfile | `Clauses(clause.Returning{}).Where("id = ?", id).Updates(map...)` | `UPDATE profile SET ..., updated_at=$x WHERE id = $y RETURNING *` |
| DeleteProfile | `Where("id = ?", id).Delete(&Profile{})` | `DELETE FROM profile WHERE id = $1` |

- Tanda `?` diubah GORM jadi parameter (`$1`), jadi aman dari SQL injection. Ini sama dengan materi *parameterized query*.
- `First` mengembalikan `gorm.ErrRecordNotFound` kalau data tidak ada.
- `Updates` dan `Delete` tidak error kalau id tidak ada, cuma `RowsAffected == 0`. Karena itu repository mengubahnya sendiri jadi `gorm.ErrRecordNotFound`, supaya perilakunya sama dengan `First`.
- Update memakai `map`, bukan struct. Kalau pakai struct, GORM melewati field yang kosong (`""`), sehingga phone/address tidak bisa dikosongkan lewat PUT.
- `clause.Returning{}` membuat PostgreSQL mengembalikan baris yang sudah di-update, jadi tidak perlu query `SELECT` lagi.

Semua query ini tercetak di terminal saat aplikasi jalan, karena logger GORM di-set ke mode `Info`.

## 8. Konfigurasi dengan Viper

`common/config/setup.go`:

```go
viper.SetConfigName("config")        // nama file: config
viper.SetConfigType("json")          // formatnya json
viper.AddConfigPath("environment")   // dicari di folder environment/
viper.ReadInConfig()
```

Setelah dibaca, nilai bisa diambil dari mana saja dengan path bertitik:
- `viper.GetString("database.postgre.url")` dipakai saat membuka koneksi,
- `viper.GetString("server.port")` dipakai saat `ginEngine.Run(...)`.

Karena path-nya relatif (`environment`), aplikasi harus dijalankan dari root project.

## 9. Bagaimana error mengalir antar layer

Contoh: `GET /api/v1/profiles/999` (id tidak ada).

1. **Repository:** `First` gagal, lalu return `err = gorm.ErrRecordNotFound`.
2. **Usecase:** `notFoundOrFailed(err, ...)` melihat itu not found, lalu return `MetaUsecaseResponse{Title: "not found", Message: "profile tidak ditemukan", Error: ErrProfileNotFound}`.
3. **Handler:** `meta.Error != nil`, lalu `statusCode(meta.Error)` menghasilkan `404` karena `errors.Is(err, usecase.ErrProfileNotFound)`.
4. **ApiResponse:** mencetak error ke log server, lalu `AbortWithStatusJSON(404, {meta: {...}, data: null})`.

Pemetaan error ke status:

| Error dari usecase | Status |
|--------------------|--------|
| `ErrProfileNotFound` | 404 |
| `ErrEmailExist` | 409 |
| error lain (DB mati, dll) | 500 |
| error binding / id bukan angka (langsung di handler) | 400 |

Error database mentah tidak pernah sampai ke client sebagai teks. Client hanya melihat `title` dan `message` dari usecase, dan field `error` tampil `{}` (lihat bagian Keterbatasan di README utama).

## 10. Siklus lengkap satu request

Contoh: `POST /api/v1/profiles` dengan body JSON yang valid.

```
Client (Bruno / curl)
  |  POST /api/v1/profiles  {"name":"Budi", "email":"Budi@Mail.com", ...}
  v
Gin router (route/profile.go)          cocokkan method + path, panggil handlerProfile.CreateProfile
  v
Handler.CreateProfile                  ShouldBindJSON -> ProfileRequest, cek tag binding
  |                                    gagal? -> ApiResponse 400, selesai
  v
Usecase.CreateProfile                  normalize (email -> "budi@mail.com")
  |                                    repo.FirstProfile(email = ?) -> sudah ada? -> meta ErrEmailExist
  v
Repository.StoreProfile                ProfileRequest -> model Profile -> db.Create(&store)
  v
GORM                                   INSERT INTO "profile" (...) VALUES ($1,...) RETURNING "id"
  v
PostgreSQL                             simpan baris, isi id, created_at, updated_at
  ^
Repository                             model -> ProfileResponse, return (data, nil)
  ^
Usecase                                return (meta success, data)
  ^
Handler                                meta.Error == nil -> ApiResponse(201, "success", "create profile success", nil, data)
  ^
Client                                 201 {"meta":{"title":"success",...},"data":{"id":1,...}}
```

Saat aplikasi dimatikan (`Ctrl+C`), `main.go` menangkap sinyal `SIGINT`/`SIGTERM` lalu memanggil `config.SetupClose` untuk menutup koneksi database dengan rapi.
