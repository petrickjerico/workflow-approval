# Workflow Approval

API untuk mengelola workflow, langkah workflow, dan permintaan persetujuan.

## Cara menjalankan aplikasi

Prasyarat: Go 1.27 atau lebih baru dan server MySQL yang dapat diakses.

1. Buat database MySQL dan pengguna yang memiliki izin untuk membuat serta
   mengubah tabel di database tersebut.
2. Salin konfigurasi contoh dan isi nilai koneksi pada file `.env`:

   ```sh
   cp env.example .env
   ```

3. Jalankan aplikasi dari direktori proyek:

   ```sh
   go mod download
   go run .
   ```

Server berjalan di `http://localhost:8080`. Dokumentasi Swagger tersedia di
`http://localhost:8080/swagger/index.html`.

Untuk menjalankan pengujian:

```sh
go test ./...
```

## Konfigurasi database

Aplikasi menggunakan MySQL dan membaca file `.env` dari direktori kerja:

| Variabel      | Keterangan                      |
| ------------- | ------------------------------- |
| `DB_HOST`     | Host server MySQL               |
| `DB_PORT`     | Port server MySQL               |
| `DB_USERNAME` | Nama pengguna MySQL             |
| `DB_PASSWORD` | Kata sandi MySQL                |
| `DB_DATABASE` | Nama database yang sudah dibuat |

File `.env` harus tersedia meskipun variabel lingkungan telah diatur. GORM
menjalankan `AutoMigrate` untuk tabel workflow, workflow step, dan request saat
aplikasi dimulai. Jangan menyimpan kredensial database di repositori.

## Daftar endpoint API

Semua endpoint berada pada `http://localhost:8080`. Parameter `{id}` adalah
UUID. Endpoint yang menerima body menggunakan JSON.

| Metode | Endpoint                 | Keterangan                                                                  |
| ------ | ------------------------ | --------------------------------------------------------------------------- |
| `POST` | `/workflows`             | Membuat workflow; body: `{"name":"Purchase Approval"}`                      |
| `GET`  | `/workflows`             | Menampilkan semua workflow                                                  |
| `GET`  | `/workflows/{id}`        | Menampilkan workflow berdasarkan ID                                         |
| `POST` | `/workflows/{id}/steps`  | Membuat step; body berisi `workflow_id`, `level`, `actor`, dan `conditions` |
| `GET`  | `/workflows/{id}/steps`  | Menampilkan step untuk workflow                                             |
| `POST` | `/requests`              | Membuat request; body berisi `workflow_id`, `current_step`, dan `amount`    |
| `GET`  | `/requests/{id}`         | Menampilkan request berdasarkan ID                                          |
| `POST` | `/requests/{id}/approve` | Menyetujui request yang berstatus `PENDING`                                 |
| `POST` | `/requests/{id}/reject`  | Menolak request yang berstatus `PENDING`                                    |

Saat membuat workflow step, `workflow_id` mengacu kepada UUID yang bisa dilihat melalui `GET /workflows`. Masukkan dalam body dan gunakan ID yang sama
dengan parameter URL. Implementasi saat ini memvalidasi bentuk ID dalam parameter URL, tetapi menggunakan `workflow_id` dari body untuk menyimpan step.

Request baru harus memiliki `current_step: 1` dan `amount` lebih besar dari 0.
Respons JSON menggunakan field `success`, `data`, dan `error`; kode kesalahan
HTTP bergantung pada endpoint dan jenis kesalahan.

## Penjelasan design decision

- Kode dibagi menjadi handler HTTP, service untuk business logic, repository
  untuk akses database, dan model untuk data serta Data Transfer Objects (DTO).
- GORM menangani akses MySQL dan migrasi skema. ID dibuat sebagai UUID, dan
  pasangan `workflow_id` dan `level` pada workflow step memiliki indeks unik.
- Request baru lansung disimpan dengan status `PENDING`. Operasi approve dan reject
  hanya menerima request yang masih `PENDING` dan menyimpan status akhir
  `APPROVED` atau `REJECTED` (setelah itu tidak bisa ganti status lagi).
- Mutex pada `RequestService` menserialkan operasi approve dan reject melalui
  instance service yang sama. Pengujian unit menggunakan mock SQL dengan
  dialek MySQL, sehingga tidak memerlukan server MySQL.

## Asumsi dan trade-off

- Mutex hanya berlaku dalam satu instance service, bukan antarproses atau
  antarserver. Operasi `Save` dan `Delete` juga tidak menggunakan mutex tersebut.
- Approval dan rejection langsung menetapkan status akhir. `current_step` tidak
  bertambah, dan `actor` serta `conditions` pada workflow step belum dievaluasi
  dalam proses persetujuan.
- Endpoint belum menerapkan autentikasi atau otorisasi aktor. Beberapa kesalahan
  bisnis dan request yang tidak ditemukan pada endpoint approve/reject saat ini
  dikembalikan sebagai HTTP 500.
- Handler pembuatan workflow saat ini dapat panic setelah penyimpanan berhasil
  karena memeriksa pesan dari error yang bernilai `nil`. Akibatnya respons
  sukses tidak terkirim meskipun workflow mungkin sudah tersimpan.
