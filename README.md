# Sistem Perencanaan Produksi & Manajemen Stok Katering (Versi Go + MySQL + Redis)

Aplikasi web internal untuk mengelola operasional katering: mulai dari bahan baku dan riwayat harga, resep bertingkat, pesanan pelanggan, perencanaan produksi dan daftar belanja, mutasi stok, perhitungan HPP, hingga laporan pemakaian. Versi ini menggunakan **MySQL** sebagai database (menggantikan PostgreSQL) dan **Redis** sebagai penyimpanan sesi login. Antarmuka dirender langsung dari template HTML di sisi server.

---

## 1. Judul & Deskripsi Singkat

**Sistem Perencanaan Produksi & Manajemen Stok Katering — edisi Go + MySQL + Redis.**

Aplikasi ini membantu dapur katering merencanakan produksi harian berdasarkan pesanan, menghitung kebutuhan bahan secara bertingkat (BOM), memantau stok, menentukan harga pokok penjualan (HPP), dan membandingkan rencana pemakaian dengan pemakaian aktual. Semua data operasional disimpan di database MySQL `catering_db`; sesi login disimpan di Redis dengan cookie `session_id`.

---

## 2. Fitur Utama & Hak Akses Role

### Fitur Utama

- **Master Bahan & Riwayat Harga** — CRUD bahan baku dengan satuan dasar (`g`, `ml`, `pcs`), satuan pembelian, dan faktor konversi `base_qty_per_purchase_unit`. Setiap bahan memiliki riwayat harga per tanggal efektif (`effective_from`); harga terbaru yang digunakan dalam perhitungan.
- **Resep Bertingkat / Multi-Level BOM** — resep bertipe `PREPARED`, `COMPONENT`, dan `MENU`. Item resep boleh berupa bahan mentah **atau** sub-resep, sehingga bisa dibuat pohon resep beberapa level. Query rekursif (`WITH RECURSIVE`) melakukan *explosion* kebutuhan bahan, dengan validasi siklus dan larangan referensi ke diri sendiri.
- **Pesanan & Aturan Kunci H-2** — pesanan memiliki `event_date` dan `production_date` (produksi tidak boleh setelah acara). Tanggal acara minimal **2 hari dari hari ini** saat dibuat atau diubah. Pesanan otomatis **terkunci** ketika sisa hari menuju acara `< 2`, sehingga tidak bisa diedit lagi. Penghapusan item pesanan hanya untuk `OWNER`.
- **Perencanaan Produksi & Daftar Belanja Defisit** — halaman `/production` merangkum jadwal produksi mendatang; `/production/{date}` menampilkan total porsi per menu, explosion kebutuhan bahan, stok saat ini, dan **daftar belanja** untuk bahan yang defisit (jumlah pembelian dibulatkan ke atas per satuan pembelian). Jika harga suatu bahan belum ada, daftar belanja ditandai belum lengkap.
- **Mutasi Stok** — tiga jenis pergerakan: `PURCHASE` (positif, menyimpan total biaya), `USAGE` (negatif, wajib memiliki tanggal produksi), dan `ADJUSTMENT` (positif/negatif). Riwayat mutasi dapat difilter dan dihalaman, dengan penguncian baris saat transaksi penulisan.
- **Perhitungan HPP / COGS** — halaman `/cogs` dan `/cogs/{menuID}` menghitung biaya tiap porsi menu dari resep bertingkat dan harga bahan per satuan dasar. Status perhitungan: `empty` (tanpa item), `incomplete` (ada bahan tanpa harga), atau `complete`.
- **Laporan Pemakaian Rencana vs Aktual** — halaman `/reports/usage` membandingkan jumlah rencana dari BOM dengan pemakaian aktual dari mutasi stok. Toleransi selisih **5%**; status: `match`, `over`, `under`, `unrecorded`, atau `unplanned`, lengkap dengan nilai rupiah selisihnya.
- **Manajemen User** — CRUD pengguna, ganti password, dan penetapan role `OWNER` atau `STAFF`.
- **Dashboard Ringkasan** — halaman `/` menampilkan jumlah bahan, resep/menu, pesanan aktif dan terkunci, jadwal produksi mendatang, status HPP, serta jumlah bahan yang stoknya habis/negatif.
- **Autentikasi berbasis sesi Redis** — login membuat sesi di Redis dan cookie `session_id`; seluruh halaman (kecuali login) memerlukan sesi aktif.

### Hak Akses berdasarkan `internal/router/route.go`

| Modul / Rute | Tamu (belum login) | `STAFF` | `OWNER` |
|---|---|---|---|
| `GET/POST /auth/login`, `POST /auth/logout`, `/web/static/*` | ✅ | ✅ | ✅ |
| `/` — dashboard ringkasan | ❌ | ✅ | ✅ |
| `/ingredients/*` — lihat, tambah, ubah, hapus bahan & riwayat harga | ❌ | ✅ | ✅ |
| `/recipes/*` — lihat, tambah, ubah, hapus resep & item resep | ❌ | ✅ | ✅ |
| `/orders/*` — lihat, buat, ubah, hapus pesanan & item (kecuali hapus item) | ❌ | ✅ | ✅ |
| `POST /orders/{id}/items/{menuID}/delete` — hapus item pesanan | ❌ | ❌ | ✅ |
| `/production`, `/production/{date}` — perencanaan produksi & belanja | ❌ | ✅ | ✅ |
| `/cogs`, `/cogs/{menuID}` — perhitungan HPP | ❌ | ❌ | ✅ |
| `/reports/usage`, `/reports/usage/{date}` — laporan pemakaian | ❌ | ❌ | ✅ |
| `/users/*` — lihat, tambah, ubah, hapus user & ganti password | ❌ | ❌ | ✅ |
| Rute lain yang tidak terdaftar | di-redirect ke `/` | di-redirect ke `/` | di-redirect ke `/` |

> Semua rute di atas (kecuali `/auth/*` dan file statis) berada di dalam grup middleware `Authenticate`. Grup tambahan `Authorize(auth.RoleOwner)` membatasi HPP, laporan pemakaian, manajemen user, dan penghapusan item pesanan. Jika role tidak diizinkan, server menampilkan halaman **403 Akses Ditolak**.

---

## 3. Tech Stack

- **Go** — modul `golang-web` (directive `go 1.26.5` di `go.mod`).
  - Router: `github.com/go-chi/chi/v5`
  - Database: `database/sql` + `github.com/go-sql-driver/mysql`
  - Session store: `github.com/redis/go-redis/v9`
  - Hash password: `golang.org/x/crypto/bcrypt`
  - Logging: `github.com/sirupsen/logrus`, konfigurasi env: `github.com/joho/godotenv`
  - Validasi & binding form: `github.com/go-playground/validator/v10` dan `form/v4`
  - Perhitungan desimal presisi: `math/big.Rat`
- **MySQL 8.0+ / MariaDB 10.4+** — memakai `AUTO_INCREMENT`, `CHECK`, `DECIMAL(18,4)`, foreign key, dan CTE rekursif.
- **Redis** — menyimpan data sesi login (key `session:<session_id>`).
- **Server-rendered HTML** — template `html/template` melalui `web/render.go`, dengan file CSS statis di `web/static/`.

---

## 4. Struktur Direktori

```text
.
├── cmd/
│   └── web/                  # entry point aplikasi (main.go)
├── db/
│   ├── migrations/           # 6 file *.up.sql + pasangan *.down.sql
│   └── seed.sql              # data demo (dapat dijalankan ulang)
├── internal/
│   ├── auth/                 # konstanta role OWNER/STAFF & context
│   ├── config/               # env, koneksi DB, Redis, logger, bootstrap
│   ├── entity/               # struct yang memetakan tabel database
│   ├── handler/              # handler HTTP (request → service → template)
│   ├── middleware/           # Authenticate & Authorize
│   ├── model/                # DTO request/response & bentuk data template
│   ├── repository/           # query SQL, termasuk session_repository.go (Redis)
│   ├── router/               # definisi seluruh rute
│   ├── service/              # logika bisnis (BOM, HPP, produksi, laporan)
│   ├── timeutil/             # helper tanggal
│   ├── validator/            # validasi form
│   └── view/                 # formatter data untuk template
├── web/
│   ├── static/               # styles.css
│   └── templates/            # layout.html, sidebar.html, pages/, partials/
├── .env.example              # contoh konfigurasi
├── docker-compose.yaml       # service opsional (mysql/redis)
├── go.mod / go.sum
└── README.md
```

---

## 5. Prasyarat & Setup Database MySQL

### Prasyarat

- **Go 1.26.5** atau lebih baru.
- **MySQL 8.0+** (disarankan 8.0.16+ agar constraint `CHECK` benar-benar ditegakkan) atau **MariaDB 10.2+**.
- **Redis** (local atau remote) yang dapat diakses aplikasi.
- Opsional: MySQL Workbench, phpMyAdmin, atau XAMPP untuk mengelola database.

### Membuat database `catering_db`

Jalankan sebagai user dengan hak membuat database:

```sql
CREATE DATABASE catering_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;
```

Lewat CLI:

```bash
mysql -u root -p -e "CREATE DATABASE catering_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

### Urutan eksekusi migrasi dan seed

File `.up.sql` **wajib** dijalankan berurutan karena ada foreign key antartabel. Setelah itu jalankan `db/seed.sql` untuk data demo.

| No | File | Isi |
|---|---|---|
| 1 | `db/migrations/20261113150144_create_table_ingredients.up.sql` | tabel `ingredients` |
| 2 | `db/migrations/20261113150558_create_table_ingredient_prices.up.sql` | tabel `ingredient_prices` |
| 3 | `db/migrations/20261113150738_create_table_recipes.up.sql` | tabel `recipes` dan `recipe_items` |
| 4 | `db/migrations/20261113150911_create_table_orders.up.sql` | tabel `orders` dan `order_items` |
| 5 | `db/migrations/20261113150959_create_table_stock_movements.up.sql` | tabel `stock_movements` |
| 6 | `db/migrations/20261127141354_create_table_users.up.sql` | tabel `users` |
| 7 | `db/seed.sql` | data demo (2 akun, bahan, harga, resep, pesanan, mutasi stok) |

**Via MySQL Workbench / phpMyAdmin:** buka database `catering_db`, lalu *Import* / jalankan SQL file satu per satu sesuai urutan tabel di atas.

**Via CLI (bash / Command Prompt):**

```bash
mysql -u root -p catering_db < db/migrations/20261113150144_create_table_ingredients.up.sql
mysql -u root -p catering_db < db/migrations/20261113150558_create_table_ingredient_prices.up.sql
mysql -u root -p catering_db < db/migrations/20261113150738_create_table_recipes.up.sql
mysql -u root -p catering_db < db/migrations/20261113150911_create_table_orders.up.sql
mysql -u root -p catering_db < db/migrations/20261113150959_create_table_stock_movements.up.sql
mysql -u root -p catering_db < db/migrations/20261127141354_create_table_users.up.sql
mysql -u root -p catering_db < db/seed.sql
```

**Via PowerShell** (operator `<` tidak didukung): gunakan `Get-Content ... | mysql -u root -p catering_db`, atau masuk ke client MySQL dan jalankan `SOURCE db/migrations/nama_file.up.sql;` satu per satu.

> `db/seed.sql` diawali `TRUNCATE` pada semua tabel, jadi **aman dijalankan ulang**, tetapi akan **menghapus data yang sudah ada**. Jangan dijalankan pada database produksi.

---

## 6. Konfigurasi Environment (`.env`)

Salin contoh konfigurasi:

```bash
cp .env.example .env          # Linux / macOS
```

```powershell
Copy-Item .env.example .env   # PowerShell
```

Contoh `.env` yang disarankan untuk panduan ini (database `catering_db`, MySQL XAMPP dengan root tanpa password, Redis tanpa password):

```dotenv
ADDR=:3000
LOG_LEVEL=6

DB_DSN=root:@tcp(127.0.0.1:3306)/catering_db?parseTime=true&loc=Local

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_DB=0
# REDIS_PASSWORD=            # kosongkan jika Redis tidak memakai password
```

### Penjelasan variabel

| Variabel | Penjelasan |
|---|---|
| `ADDR` | Alamat listen HTTP server. Default kode: `:8080`; contoh di atas `:3000`. Diakses melalui `http://localhost:3000`. |
| `DB_DSN` | DSN `go-sql-driver/mysql`: `user:password@tcp(host:port)/database?parseTime=true&loc=Local`. Parameter **`parseTime=true` wajib** agar kolom `DATE`/`DATETIME` terbaca sebagai `time.Time`; `loc=Local` menjaga zona waktu lokal. Untuk XAMPP dengan root tanpa password, bagian password dikosongkan: `root:@tcp(...)`. |
| `REDIS_HOST` | Host Redis. Default: `localhost`. |
| `REDIS_PORT` | Port Redis. Default: `6379`. |
| `REDIS_DB` | Nomor database Redis. Default `0` jika tidak diisi. `.env.example` memakai `0`. |
| `REDIS_PASSWORD` | Password Redis. Kosongkan jika Redis tidak dilindungi password. `.env.example` memakai placeholder `ganti_password_redis`; `docker-compose.yaml` memakai nilai ini untuk `requirepass`. |
| `LOG_LEVEL` | Level log **angka** sesuai `logrus`: `6=Trace`, `5=Debug`, `4=Info`, `3=Warn`, `2=Error`, `1=Fatal`, `0=Panic`. Nilai bukan angka (mis. `debug`) jatuh ke `1` (Fatal). |

> **Catatan penting:** `.env.example` sekarang memakai `catering_db`, nilai placeholder (bukan kredensial asli), `REDIS_DB=0`, serta hanya variabel `MYSQL_*` dan `REDIS_*` — service Postgres sudah dihapus dari `docker-compose.yaml`. Variabel `MYSQL_*` dipakai oleh compose, sedangkan aplikasi membaca `DB_DSN`; keduanya harus diisi dengan nilai yang saling cocok. Sesuaikan dengan database yang Anda buat di bagian 5. Selain itu, `godotenv.Load()` **tidak menimpa** variabel lingkungan yang sudah ada di shell — jika `DB_DSN` sudah diekspor di terminal, nilai itulah yang akan dipakai aplikasi.

---

## 7. Cara Menjalankan Aplikasi

Pastikan MySQL dan Redis sudah berjalan, database `catering_db` sudah terisi migrasi + seed, dan file `.env` sudah sesuai.

```bash
go mod tidy
go run ./cmd/web
```

Atau build lalu jalankan biner:

```bash
go build ./cmd/web
./web          # Linux/macOS
.\web.exe      # Windows
```

Saat startup, aplikasi akan melakukan ping ke MySQL dan Redis, lalu mencetak:

```text
Server running in http://localhost:3000
```

Buka browser di **http://localhost:3000**. Jika belum login, Anda akan diarahkan ke halaman `/auth/login`. Setelah login, halaman utama menampilkan ringkasan operasional.

---

## 8. Akun Demo Bawaan

Kredensial berikut dibuat oleh `db/seed.sql` (kata sandi sama untuk kedua akun, tersimpan sebagai hash Bcrypt):

| Email | Password | Role | Hak Akses Utama |
|---|---|---|---|
| `admin@gmail.com` | `12345678` | `OWNER` | Semua modul, termasuk HPP, laporan pemakaian, manajemen user, dan penghapusan item pesanan |
| `staff@gmail.com` | `12345678` | `STAFF` | Modul operasional (bahan, resep, pesanan, produksi, stok), **tanpa** HPP, laporan pemakaian, manajemen user, dan penghapusan item pesanan |

Hash Bcrypt pada seed sudah diverifikasi cocok dengan password `12345678`. Selain akun, seed juga mengisi contoh bahan, riwayat harga, resep/menu, pesanan, dan mutasi stok agar seluruh fitur dapat langsung dicoba (termasuk kondisi stok defisit dan harga yang belum lengkap).
