# Tugas 04 - Simple API CRUD Profile (Gin + GORM + PostgreSQL)

Tugas pertemuan 4: CRUD data profile ke database PostgreSQL pakai GORM. Struktur project mengikuti boilerplate `micro_users` (branch `dev`), dengan fitur auth/JWT/Redis/bcrypt dibuang dan diganti fitur `profile`.

Penjelasan alur kode lengkapnya ada di [doc/README.md](doc/README.md).

## Tech

- Go 1.26+
- Gin (HTTP framework + binding/validation)
- GORM + driver PostgreSQL
- Viper (baca config `environment/config.json`)
- Logrus (log)

## Struktur Folder

```
.
├── app
│   ├── features/profile
│   │   ├── handler                 -> terima request, validasi, kirim response
│   │   ├── usecase                 -> proses bisnis (cek email dobel, not found, dll)
│   │   ├── repository/postgres     -> query ke database pakai GORM
│   │   └── utils/dto               -> struct request & response
│   └── route/profile.go            -> wiring repository -> usecase -> handler + daftar endpoint
├── common
│   ├── config                      -> load config (viper) & koneksi postgres
│   ├── dto                         -> format response api & meta usecase
│   ├── handler/api                 -> helper ApiResponse
│   ├── handler/log                 -> helper log (logrus)
│   └── helper                      -> helper waktu
├── internal/model/postgres         -> model tabel GORM
├── environment/config.json         -> konfigurasi server & database
├── bruno                           -> collection Bruno untuk testing
├── doc/README.md                   -> penjelasan alur kode
└── main.go
```

## Menjalankan

### 1. Siapkan PostgreSQL

Paling gampang pakai Docker:

```bash
docker run -d --name tugas04-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=profile_db \
  -p 5432:5432 postgres:17-alpine
```

Kalau pakai PostgreSQL yang sudah terinstall, buat database `profile_db` dulu.

### 2. Atur konfigurasi

Edit `environment/config.json` sesuai database kamu:

```json
{
  "server": { "port": ":8080" },
  "database": {
    "postgre": {
      "url": "postgres://postgres:postgres@127.0.0.1:5432/profile_db?sslmode=disable"
    }
  }
}
```

Isi default di atas hanya untuk database lokal di Docker, jangan dipakai untuk server sungguhan.

### 3. Jalankan aplikasi

```bash
go mod download
go run main.go
```

Saat start, aplikasi akan konek ke PostgreSQL lalu menjalankan `AutoMigrate` untuk membuat tabel `profile`. Server jalan di `http://localhost:8080`. Tekan `Ctrl+C` untuk berhenti, koneksi database akan ditutup.

## Endpoint

| Method | URL | Keterangan | Sukses |
|--------|-----|------------|--------|
| GET | /healt | health check | 200 |
| GET | /api/v1/profiles | list semua profile | 200 |
| POST | /api/v1/profiles | tambah profile | 201 |
| GET | /api/v1/profiles/:id | detail profile | 200 |
| PUT | /api/v1/profiles/:id | ubah profile | 200 |
| DELETE | /api/v1/profiles/:id | hapus profile | 200 |

Body untuk POST dan PUT:

```json
{
  "name": "Budi Santoso",
  "email": "budi@mail.com",
  "phone": "081234567890",
  "address": "Jl. Merdeka No. 1, Jakarta",
  "gender": "L"
}
```

Aturan validasi:

| Field | Aturan |
|-------|--------|
| name | wajib, 3 - 255 karakter |
| email | wajib, format email, tidak boleh sama dengan profile lain |
| phone | opsional, angka, 10 - 15 digit |
| address | opsional |
| gender | wajib, `L` atau `P` |

Status error:

| Kondisi | Status |
|---------|--------|
| JSON rusak / validasi gagal / id bukan angka | 400 |
| profile tidak ditemukan | 404 |
| email sudah dipakai | 409 |
| error database / server | 500 |

Format response (dari boilerplate):

```json
{
  "meta": {
    "title": "success",
    "message": "create profile success",
    "error": null,
    "time": "2026-12-06T19:42:48+07:00"
  },
  "data": { "id": 1, "name": "Budi Santoso", "...": "..." }
}
```

Contoh curl:

```bash
curl http://localhost:8080/api/v1/profiles
curl http://localhost:8080/api/v1/profiles/1
curl -X POST http://localhost:8080/api/v1/profiles -H 'Content-Type: application/json' \
  -d '{"name":"Budi Santoso","email":"budi@mail.com","phone":"081234567890","address":"Jakarta","gender":"L"}'
curl -X PUT http://localhost:8080/api/v1/profiles/1 -H 'Content-Type: application/json' \
  -d '{"name":"Budi S","email":"budi@mail.com","gender":"L"}'
curl -X DELETE http://localhost:8080/api/v1/profiles/1
```

PUT di sini mengganti seluruh data, jadi field opsional yang tidak dikirim (phone, address) akan jadi kosong.

## Testing (Bruno)

Buka Bruno, pilih Open Collection, lalu arahkan ke folder `bruno/`. Bisa juga lewat CLI:

```bash
cd bruno
npx @usebruno/cli run
```

Request diurutkan dari 01 sampai 16 dan saling bergantung (id dari request 02 dipakai di request berikutnya), jadi jalankan satu collection sekaligus.

Hasil tes terakhir (PostgreSQL 17 di Docker, aplikasi dijalankan dengan `go run main.go`):

| Skenario | Status | Hasil |
|----------|--------|-------|
| 01 Health Check | 200 | PASS |
| 02 Create Profile | 201 | PASS |
| 03 Create Profile - Duplicate Email | 409 | PASS |
| 04 Create Profile - Invalid Body | 400 | PASS |
| 05 Create Profile - Missing Required Fields | 400 | PASS |
| 06 Create Profile - Invalid Email | 400 | PASS |
| 07 Create Profile - Invalid Gender | 400 | PASS |
| 08 Get Profiles | 200 | PASS |
| 09 Get Profile By ID | 200 | PASS |
| 10 Get Profile - Invalid ID | 400 | PASS |
| 11 Get Profile - Not Found | 404 | PASS |
| 12 Update Profile | 200 | PASS |
| 13 Update Profile - Not Found | 404 | PASS |
| 14 Delete Profile | 200 | PASS |
| 15 Get Deleted Profile | 404 | PASS |
| 16 Delete Profile - Not Found | 404 | PASS |

Total 16/16 request, 17/17 assertion, 3/3 test.

Persistensi juga dicek manual: profile dibuat lewat API, dicek langsung di tabel `profile` pakai `psql`, lalu aplikasi dimatikan dan dijalankan ulang. Data masih bisa diambil lewat `GET /api/v1/profiles/:id`.

## Catatan / Keterbatasan

- **Field `meta.error` tampil `{}` atau `[{}, ...]`.** Ini perilaku bawaan boilerplate. Field `Error` di `ApiResponseMeta` bertipe `error` (interface). `encoding/json` hanya bisa membaca field yang di-export, sedangkan error dari `errors.New` isinya field `s` yang tidak di-export, jadi hasilnya objek kosong `{}`. Error validasi dari Gin berupa slice `validator.ValidationErrors`, jadi hasilnya array berisi `{}`. Pesan error yang sebenarnya tetap tercetak di log server (`fmt.Println` di `ApiResponse`), dan client tetap dapat info dari `meta.title`, `meta.message`, dan HTTP status. Sengaja tidak diubah karena helper ini milik boilerplate.
- Saat start, log koneksi postgres (`postgres [...] connected`) menampilkan URL database lengkap dengan password. Ini juga bawaan boilerplate, aman untuk lokal tapi sebaiknya dimatikan kalau dipakai di server.
- `DELETE` mengembalikan 200 + body (bukan 204) supaya formatnya tetap konsisten pakai `ApiResponse`.
- Belum ada pagination di list profile.
