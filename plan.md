# plan.md — Rencana Fitur Chatbot (versi agent-friendly)

> Baca `AGENTS.md` lebih dulu. Aturan di sana mengikat semua tugas di bawah.
> Kerjakan **satu tugas per sesi**, berurutan, lalu berhenti dan lapor sesuai format di `AGENTS.md` bagian 8.

## Cara membaca dokumen ini

- **ID tugas** `Mx.y`: satuan kerja untuk satu sesi agent.
- **Boleh disentuh / Jangan disentuh**: batas file. Di luar daftar "boleh" = tanya dulu.
- **Verifikasi**: bukti yang wajib dijalankan. Tanpa ini tugas tidak boleh dinyatakan selesai.
- **🛑 TANYA DULU**: titik di mana agent wajib berhenti dan meminta konfirmasi sebelum lanjut.
- **Status**: `[ ]` belum, `[~]` sebagian, `[x]` selesai (diisi agent hanya setelah verifikasi lolos).

## Konteks proyek

Sistem Perencanaan Produksi & Manajemen Stok Katering. Go (modul `golang-web`, router `chi`) + MySQL + Redis, template HTML di sisi server. Proyek portofolio pribadi: **semua solusi harus gratis**.

Sudah ada: `internal/middleware/api_auth.go` (`AuthenticateAPI`), `internal/handler/api_stock_handler.go`, `internal/handler/api_response.go`, rute `GET /api/v1/stock`. Folder `chatbot/` belum ada.

## Keputusan yang sudah ditetapkan (jangan diubah sendiri)

| ID | Keputusan |
|---|---|
| D1 | Chatbot = LLM siap pakai lewat API + tool calling. **Tidak ada training**, **tidak ada text-to-SQL**. |
| D2 | LLM tidak pernah menulis ke database. Data hanya dibaca lewat API Go; aksi tulis (opsional, M7) selalu lewat konfirmasi user dan dieksekusi service Go. |
| D3 | Klien LLM format **OpenAI-compatible**; `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` dari env. Penyedia awal: Groq atau Gemini (free tier). |
| D4 | Layanan chatbot: Python + FastAPI di folder `chatbot/`. |
| D5 | Go adalah gerbang auth: validasi sesi Redis, lalu meneruskan ke Python lewat header `X-Internal-Token`, `X-User-ID`, `X-User-Role`. Python menolak tanpa token valid dan memfilter tool sesuai role. |
| D6 | Riwayat percakapan di Redis (key per user, TTL). |
| D7 | Semua angka berasal dari `internal/view`; LLM tidak menghitung. |

Keputusan D5 adalah default. Jika pemilik repo menggantinya, perubahan ditulis di tabel ini oleh pemilik, bukan oleh agent.

## Kontrak API v1 (target M1)

Aturan umum: respons sukses = objek JSON; error = `{"error": "<pesan>"}`.

| Kode | Arti | Contoh pesan |
|---|---|---|
| 401 | belum login / sesi tidak valid | `belum login` |
| 403 | role tidak diizinkan | `akses ditolak` |
| 404 | rute/data tidak ada | `data tidak ditemukan` |
| 400 | parameter tidak valid | `format tanggal harus YYYY-MM-DD` |
| 500 | kesalahan server | `terjadi kesalahan pada server` |

| Endpoint | Role | Query | Sumber data (service yang dipakai ulang) |
|---|---|---|---|
| `GET /api/v1/stock` | STAFF, OWNER | `q` | `StockService.ListStocks` (**sudah ada**) |
| `GET /api/v1/orders` | STAFF, OWNER | `event_date`, `production_date` (YYYY-MM-DD, pencocokan eksak; opsi A disetujui di M1.1) | `OrdersService.Search` (service yang sama dengan halaman `/orders`) |
| `GET /api/v1/production/{date}` | STAFF, OWNER | — | `ProductionService` (rencana + daftar belanja defisit) |
| `GET /api/v1/cogs` | OWNER | — | `CogsService` |
| `GET /api/v1/cogs/{menuID}` | OWNER | — | `CogsService` |
| `GET /api/v1/reports/usage/{date}` | OWNER | — | `UsageReportService` |

Bentuk respons yang sudah pasti (dari kode):

```json
{
  "items": [
    {
      "ingredient_id": 1,
      "name": "Tepung",
      "stock": "12,5",
      "unit": "kg",
      "purchase_equivalent": "…",
      "last_movement": "…",
      "negative": false
    }
  ],
  "negative_count": 0
}
```

Bentuk respons final untuk endpoint lain (disetujui pemilik di M1.1, opsi A). Semua angka dan tanggal diformat oleh `internal/view` — handler API hanya memetakan struct `api*` ke field JSON snake_case; contoh JSON lengkap ada di Catatan M1.1. Field navigasi UI (`prev_date`, `next_date`, `value_over`) tidak diekspos.

| Endpoint | Field respons |
|---|---|
| `GET /api/v1/orders` | `items[]`: `id` (int64), `customer_name`, `event_date`, `production_date` (string FormatDateID), `menu_count` (int), `total_portions` (int), `locked` (bool); `count` (int) |
| `GET /api/v1/production/{date}` | `date` (ISO), `label`, `order_count`, `total_portions`, `has_editable_orders`, `orders[]` (`id`, `customer_name`, `event_date`, `total_portions`, `locked`), `menus[]` (`menu_id`, `menu_name`, `portions`), `requirements[]` (`name`, `unit`, `required`, `stock`, `short`), `shopping` (`items[]` berisi `name`, `unit`, `shortage`, `buy_qty`, `purchase_unit`, `has_price`, `price_per_purchase_unit`, `subtotal`; `total_cost`; `price_incomplete`) |
| `GET /api/v1/cogs` | `items[]`: `menu_id` (int64), `name`, `cogs_per_portion` (string; `""` bila `status = "empty"`), `status` (`empty`/`incomplete`/`complete`), `item_count`, `missing_count`; `count` |
| `GET /api/v1/cogs/{menuID}` | `menu_id`, `name`, `status`, `cogs_per_portion`, `item_count`, `missing_count`, `as_of` (FormatDateID), `lines[]` (`ingredient_name`, `quantity`, `unit`, `price_per_base_unit`, `price_since`, `cost`, `share`, `has_price`) |
| `GET /api/v1/reports/usage/{date}` | `date` (ISO), `label`, `order_count`, `total_portions`, `lines[]` (`ingredient_name`, `unit`, `planned`, `actual`, `variance`, `variance_pct`, `variance_value`, `status`, `has_price`), `summary` (`over_count`, `under_count`, `unrecorded_count`, `total_variance_value`, `has_value`, `price_incomplete`) |

Status `lines[].status` pada laporan pemakaian: `match` / `over` / `under` / `unrecorded` / `unplanned`. Untuk baris tanpa harga, field harga bernilai string kosong `""`. Error: lihat tabel kode di atas; `menu_id` bukan integer > 0 → 400 `menu_id tidak valid`, menu tidak ada → 404 `data tidak ditemukan`.

---

## M0 — Fondasi

Branch: `chore/m0-foundation`

### M0.1 — Cek baseline
Status: `[x]`
- Tujuan: mengetahui kondisi repo sebelum ada perubahan.
- Kerjakan: jalankan `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./...` dan catat hasilnya apa adanya.
- Boleh disentuh: tidak ada (hanya baca dan jalankan).
- Selesai bila: laporan berisi hasil keempat perintah, termasuk kegagalan yang sudah ada sebelumnya.
- 🛑 TANYA DULU: jika ada build/test yang sudah gagal, tanya apakah diperbaiki di M0 atau dibiarkan.
- Catatan (baseline, dijalankan dari branch `chore/m0-foundation`):
  - `gofmt -l .` → EXIT=0, **mencantumkan 57 file** yang belum terformat (mulai `cmd/web/main.go` sampai `web/render.go`). Sesuai AGENTS.md bagian 6, kondisi ini belum memenuhi syarat "tanpa output"; tidak diubah di tugas ini karena "Boleh disentuh: tidak ada".
  - `go build ./...` → EXIT=0, tanpa output (lolos).
  - `go vet ./...` → EXIT=0, tanpa output (lolos).
  - `go test ./...` → EXIT=0, semua paket `[no test files]` (belum ada test sama sekali).
  - Tidak ada build/test yang gagal, sehingga 🛑 tidak terpicu. Pertanyaan terbuka: kapan 57 file tersebut diformat (M0.2 / tugas terpisah)?

### M0.2 — Seragamkan konfigurasi
Status: `[~]`
- Tujuan: `.env.example`, README, dan docker-compose konsisten.
- Kerjakan:
  - `.env.example`: nama DB `catering_db`, nilai **placeholder** (bukan nilai yang menyerupai kredensial asli).
  - `docker-compose.yaml`: Redis memakai `requirepass` sesuai `REDIS_PASSWORD`; healthcheck MySQL memakai variabel env (bukan `-proot` hardcode); hapus service Postgres yang tidak dipakai.
  - Perbaiki typo README ("satu pesr satu", huruf `s` nyasar sebelum blok bash).
- Boleh disentuh: `.env.example`, `docker-compose.yaml`, `README.md`.
- Jangan disentuh: `.env`, kode Go.
- Verifikasi: `docker compose config` valid (jika Docker tersedia; jika tidak, laporkan tidak bisa diverifikasi).
- Selesai bila: README + `.env.example` + compose tidak saling bertentangan.
- 🛑 TANYA DULU: sebelum menghapus service Postgres dari compose, dan sebelum menjalankan `docker compose up`.
- Catatan: konfirmasi penghapusan Postgres sudah diberikan pemilik ("ya hapus aja" + "lanjut dengan MySQL dulu") setelah diskusi Postgres vs MySQL; keputusan dipertahankan **MySQL**. `.env.example` → `catering_db`, placeholder `ganti_*`, tanpa `POSTGRES_*`, `REDIS_DB=0`. Compose → service `postgres` dan volume `postgres_data` dihapus; Redis `command: --requirepass ${REDIS_PASSWORD}` + healthcheck via `REDISCLI_AUTH`; healthcheck MySQL via `${MYSQL_ROOT_PASSWORD}` (`$$` untuk escaping Compose). README §4/§6 diselaraskan; 2 typo diperbaiki. `.env` dan kode Go tidak disentuh; `docker compose up` tidak dijalankan.
- Verifikasi aktual: `docker`, `PyYAML`, dan `ruby` **tidak tersedia** → `docker compose config` tidak bisa diverifikasi; YAML diperiksa manual (indentasi, flow-list, escaping `$$`). Pencarian sisa referensi hanya menemukan kalimat historis README §3 dan catatan penghapusan di §6 (keduanya disengaja). `git ls-files --eol` → `i/lf w/lf` untuk ketiga file (line ending tidak berubah).
- Status `[~]`: seluruh perubahan selesai dan kriteria "tidak saling bertentangan" terpenuhi lewat peninjauan manual, tetapi sesuai AGENTS.md bagian 8 tugas tidak dinyatakan `[x]` karena perintah verifikasi yang ditentukan tidak bisa dijalankan. Tutup menjadi `[x]` setelah `docker compose config` bisa dijalankan di mesin yang punya Docker.

### M0.3 — Perbaikan kecil `main.go`
Status: `[x]`
- Kerjakan: cetak alamat server dari `ADDR` (bukan hardcode `localhost:3000`); tambahkan `ReadHeaderTimeout` pada `http.Server`.
- Boleh disentuh: `cmd/web/main.go`.
- Verifikasi: `go build ./...`, `go vet ./...`.
- Selesai bila: pesan startup mengikuti `ADDR` dan server punya `ReadHeaderTimeout`.
- Catatan: `http.Server` mendapat `ReadHeaderTimeout: readHeaderTimeout` (konstanta `5 * time.Second`). Startup memakai `fmt.Printf("Server running in http://%s\n", displayAddr)` dengan `displayAddr` berasal dari `envConfig.ADDR`; jika `ADDR` diawali `:` (mis. `:3000`) ditampilkan sebagai `localhost:3000` agar bisa langsung dibuka di browser. Tidak ada port yang di-hardcode.
- Verifikasi aktual: `go build ./...` → EXIT=0; `go vet ./...` → EXIT=0; `gofmt -d` pada salinan sementara ber-LF → tanpa output (format benar). File asli tetap `w/crlf` sesuai `git ls-files --eol`; `gofmt -w` **tidak** dijalankan karena akan mengubah line ending seluruh file (AGENTS.md bagian 7). Pesan startup tidak diuji secara runtime karena `config.NewDB` melakukan ping dan panic bila MySQL tidak tersedia di mesin ini; kriteria dipenuhi lewat peninjauan kode.
- Catatan lintas tugas: `gofmt -l .` di M0.1 ternyata menandai 57 file Go karena file-file tersebut ber-CRLF di working tree (`i/lf w/crlf`), bukan karena salah format — gofmt selalu menghasilkan LF. Ini menjawab pertanyaan terbuka M0.1: tidak perlu `gofmt -w` massal selama line ending CRLF dipertahankan.

---

## M1 — API JSON read-only

Branch: `feat/m1-api-endpoints`

### M1.1 — Rancang bentuk respons
Status: `[x]`
- Tujuan: menetapkan JSON tiap endpoint **sebelum** menulis kode.
- Kerjakan: baca `internal/service/*`, `internal/view/*`, dan halaman HTML terkait; usulkan struct respons untuk `orders`, `production`, `cogs`, `reports/usage` (nama field, tipe, contoh).
- Boleh disentuh: hanya menambahkan usulan ke bagian "Catatan" tugas ini.
- 🛑 TANYA DULU: **wajib** menunggu persetujuan pemilik atas usulan kontrak. Jangan lanjut ke M1.2 tanpa itu.
- Selesai bila: pemilik menyetujui, dan kontrak final dipindahkan ke bagian "Kontrak API v1" oleh pemilik atau atas izinnya.
- Catatan (usulan kontrak — **disetujui pemilik, opsi A**; kontrak final dipindahkan ke bagian "Kontrak API v1", contoh di bawah dipertahankan sebagai catatan persetujuan):

  **Prinsip pemetaan.** Handler API baru hanya mendefinisikan struct `api*` dengan tag `json` snake_case lalu mengisi nilainya dari fungsi `internal/view` yang **sama persis** dengan halaman HTML (D7). Tidak ada angka yang dihitung ulang di handler atau LLM. Format yang dipakai: tanggal tampilan `FormatDateID` → `"20 Des 2026"`; jumlah `FormatQuantity` → `"12,5"`; rupiah `FormatRupiah` → `"Rp72.000"`; rupiah bertanda `FormatRupiahSigned` → `"+Rp2.880"` / `"-Rp12.000"`; persen bertanda `FormatPercentSigned` → `"+1.1%"`. Field murni navigasi UI (`prev_date`, `next_date`, `value_over`) sengaja tidak diekspos. `GET /api/v1/stock` tidak diubah.

  **`GET /api/v1/orders`** — role STAFF, OWNER. Query final: `event_date`, `production_date` (YYYY-MM-DD, pencocokan eksak, identik dengan halaman `/orders`; opsi A disetujui).
  - `apiOrdersResponse`: `items` `[]apiOrderItem`, `count` `int`.
  - `apiOrderItem` (dari `view.OrderSummaries`): `id` `int64`, `customer_name` `string`, `event_date` `string` (FormatDateID), `production_date` `string` (FormatDateID), `menu_count` `int`, `total_portions` `int`, `locked` `bool`.
  - Contoh: `{"items":[{"id":4,"customer_name":"Pak Budi (Syukuran)","event_date":"24 Des 2026","production_date":"24 Des 2026","menu_count":2,"total_portions":120,"locked":false}],"count":1}`

  **`GET /api/v1/production/{date}`** — role STAFF, OWNER. `{date}` wajib `YYYY-MM-DD`; dari `view.ProductionPlan(plan)`.
  - `apiProductionResponse`: `date` `string` (ISO, `view.ProductionHeader.Date`), `label` `string` (FormatDateID), `order_count` `int`, `total_portions` `int`, `has_editable_orders` `bool`, `orders` `[]object`, `menus` `[]object`, `requirements` `[]object`, `shopping` `object`.
  - `orders[]` (dari `view.ProductionOrder`): `id` `int64`, `customer_name` `string`, `event_date` `string`, `total_portions` `int`, `locked` `bool`.
  - `menus[]` (dari `model.ProductionMenu`, sudah berupa bilangan bulat): `menu_id` `int64`, `menu_name` `string`, `portions` `int`.
  - `requirements[]` (dari `view.ProductionRequirementRow`): `name` `string`, `unit` `string`, `required` `string`, `stock` `string`, `short` `bool`.
  - `shopping` (dari `view.ShoppingView`): `items[]` berisi `name`, `unit`, `shortage`, `buy_qty` `int64`, `purchase_unit`, `has_price` `bool`, `price_per_purchase_unit` `string`, `subtotal` `string`; plus `total_cost` `string`, `price_incomplete` `bool`.
  - Contoh:
    ```json
    {"date":"2026-12-24","label":"24 Des 2026","order_count":1,"total_portions":120,"has_editable_orders":true,
     "orders":[{"id":4,"customer_name":"Pak Budi (Syukuran)","event_date":"24 Des 2026","total_portions":120,"locked":false}],
     "menus":[{"menu_id":4,"menu_name":"Nasi Box Ayam Bakar","portions":120}],
     "requirements":[{"name":"Beras","unit":"g","required":"18000","stock":"12500","short":true}],
     "shopping":{"items":[{"name":"Beras","unit":"g","shortage":"5500","buy_qty":2,"purchase_unit":"karung 5 kg","has_price":true,"price_per_purchase_unit":"Rp72.000","subtotal":"Rp144.000"}],"total_cost":"Rp144.000","price_incomplete":false}}
    ```

  **`GET /api/v1/cogs`** — role OWNER; dari `view.CogsMenus`.
  - `apiCogsListResponse`: `items` `[]apiCogsMenuRow`, `count` `int`.
  - `apiCogsMenuRow`: `menu_id` `int64` (dari `view.CogsMenuRow.ID`), `name` `string`, `cogs_per_portion` `string` (dari `.Cogs`; `""` bila `status = "empty"`), `status` `string` (`empty`/`incomplete`/`complete`), `item_count` `int`, `missing_count` `int`.
  - Contoh: `{"items":[{"menu_id":4,"name":"Nasi Box Ayam Bakar","cogs_per_portion":"Rp25.300","status":"incomplete","item_count":9,"missing_count":1}],"count":5}`

  **`GET /api/v1/cogs/{menuID}`** — role OWNER; dari `view.CogsDetail`; `menuID` harus integer > 0.
  - `apiCogsDetailResponse`: `menu_id` `int64`, `name` `string`, `status` `string`, `cogs_per_portion` `string`, `item_count` `int`, `missing_count` `int`, `as_of` `string` (FormatDateID hari ini, sama seperti halaman), `lines` `[]object`.
  - `lines[]` (dari `view.CogsDetailRow`): `ingredient_name` `string`, `quantity` `string`, `unit` `string`, `price_per_base_unit` `string`, `price_since` `string`, `cost` `string`, `share` `string`, `has_price` `bool`. Empat field harga bernilai `""` bila `has_price = false` (view memang mengirim string kosong) — skema tetap stabil.
  - Contoh:
    ```json
    {"menu_id":4,"name":"Nasi Box Ayam Bakar","status":"incomplete","cogs_per_portion":"Rp25.300","item_count":9,"missing_count":1,"as_of":"17 Des 2026",
     "lines":[{"ingredient_name":"Beras","quantity":"150","unit":"g","price_per_base_unit":"Rp14,40","price_since":"28 Nov 2026","cost":"Rp2.160","share":"9%","has_price":true},{"ingredient_name":"Daun Pandan","quantity":"1","unit":"pcs","price_per_base_unit":"","price_since":"","cost":"","share":"","has_price":false}]}
    ```

  **`GET /api/v1/reports/usage/{date}`** — role OWNER; `{date}` wajib `YYYY-MM-DD`; dari `view.UsageReport`.
  - `apiUsageResponse`: `date` `string` (ISO), `label` `string` (FormatDateID), `order_count` `int`, `total_portions` `int`, `lines` `[]object`, `summary` `object`.
  - `lines[]` (dari `view.UsageRow`): `ingredient_name` `string`, `unit` `string`, `planned` `string`, `actual` `string`, `variance` `string`, `variance_pct` `string`, `variance_value` `string`, `status` `string` (`match`/`over`/`under`/`unrecorded`/`unplanned`), `has_price` `bool`. Untuk `unrecorded`, tiga field selisih bernilai `""`.
  - `summary` (dari `view.UsageSummaryView`): `over_count` `int`, `under_count` `int`, `unrecorded_count` `int`, `total_variance_value` `string`, `has_value` `bool`, `price_incomplete` `bool`.
  - Contoh:
    ```json
    {"date":"2026-12-24","label":"24 Des 2026","order_count":1,"total_portions":120,
     "lines":[{"ingredient_name":"Beras","unit":"g","planned":"18000","actual":"18200","variance":"+200","variance_pct":"+1.1%","variance_value":"+Rp2.880","status":"match","has_price":true}],
     "summary":{"over_count":0,"under_count":1,"unrecorded_count":0,"total_variance_value":"-Rp12.000","has_value":true,"price_incomplete":false}}
    ```

  **Error (semua endpoint):** 400 `format tanggal harus YYYY-MM-DD` (atau `menu_id tidak valid`), 401 `belum login`, 403 `akses ditolak`, 404 `data tidak ditemukan`, 500 `terjadi kesalahan pada server` — lewat `apiWriteError`.

  - Keputusan pemilik: **opsi A disetujui** — kelima bentuk respons menjadi kontrak final dan dipindahkan ke bagian "Kontrak API v1"; query `orders` = `event_date`/`production_date` eksak (identik dengan halaman `/orders`). Nama `cogs_per_portion` dan `menu_id` dipertahankan. Tidak ada 🛑 yang tersisa di tugas ini.

### M1.2 — Endpoint pesanan dan produksi
Status: `[x]`
- Kerjakan: `GET /api/v1/orders` dan `GET /api/v1/production/{date}` sesuai kontrak yang disetujui. Pakai service yang sama dengan halaman HTML dan format lewat `internal/view`.
- Boleh disentuh: `internal/handler/api_*.go` (baru), `internal/router/route.go`, `internal/config/app.go`, file test baru.
- Jangan disentuh: handler halaman HTML yang ada, migrasi, `internal/auth/*`.
- Verifikasi:
  - `go build ./... && go vet ./... && go test ./...`
  - Test untuk: 200 sukses, 400 parameter salah, 401 tanpa sesi.
  - Manual (jika app jalan di DB dev): login dengan akun seed (cek nama field di `internal/model/auth_model.go`) memakai cookie jar `curl`, lalu `curl -b <cookiejar> localhost:3000/api/v1/orders`.
- Selesai bila: angka di JSON sama dengan halaman web terkait untuk data seed yang sama (bandingkan dan laporkan hasilnya).
- Catatan:
  - Handler baru: `internal/handler/api_order_handler.go` dan `api_production_handler.go`. Struct `api*` memakai tag `json` snake_case; angka/tanggal diambil dari `view.OrderSummaries` dan `view.ProductionPlan` (service yang sama dengan halaman HTML). Handler bergantung pada interface kecil (`orderSearcher`, `planProvider`) dan `Now func() time.Time`, sehingga test deterministik tanpa database (H-2) dan tanpa dependency/DB test baru.
  - Wiring: `internal/config/app.go` membuat kedua handler; `internal/router/route.go` mendaftarkan `GET /api/v1/orders` dan `GET /api/v1/production/{date}` di dalam grup `AuthenticateAPI`.
  - Verifikasi otomatis: `go build ./...` EXIT=0, `go vet ./...` EXIT=0, `go test ./...` EXIT=0 — 8 test lolos (`internal/handler`): 200 sukses, 400 tanggal salah, 401 tanpa sesi, 500 galat service untuk masing-masing endpoint.
  - Verifikasi manual: proses di `:3000` masih memakai kode lama (endpoint baru menjawab 303), jadi saya menjalankan instance sementara dengan `ADDR=:3001` tanpa mengganggu aplikasi pemilik. Login memakai field `email`/`password` (akun seed `admin@gmail.com`) + cookie jar `curl`. Hasil: `/api/v1/orders` → 200, `count=4`; filter `production_date=2026-12-02` → 1 item; `/api/v1/production/2026-12-02` → 200. Error: tanggal `02-12-2026` → 400 `format tanggal harus YYYY-MM-DD` pada kedua endpoint; tanpa cookie → 401 `belum login`.
  - Perbandingan JSON vs HTML (data seed sama): halaman `/orders` memuat `Ibu Rina (Arisan RT 05)`, `29 Nov 2026`, `28 Nov 2026`, `MBG SUKAJAYA`, `3000`, `Terkunci`; halaman `/production/2026-12-02` memuat `450000`, `7000`, `Rp6.408.000`, `Rp24.656.000` — semua cocok dengan nilai di JSON. Instance `:3001` sudah dimatikan; `:3000` tetap berjalan.
  - Bonus: log startup instance `:3001` mencetak `Server running in http://localhost:3001`, mengonfirmasi perilaku runtime M0.3.

### M1.3 — Endpoint khusus OWNER
Status: `[x]`
- Kerjakan: `GET /api/v1/cogs`, `/api/v1/cogs/{menuID}`, `/api/v1/reports/usage/{date}` dengan `Authorize(auth.RoleOwner)`.
- Boleh disentuh: sama seperti M1.2.
- Verifikasi: test 200 untuk OWNER, **403 untuk STAFF**, 401 tanpa sesi, 404 data tidak ada.
- 🛑 TANYA DULU: jika middleware `Authorize` perlu diubah agar mengembalikan JSON (bukan halaman HTML 403) untuk rute `/api/v1/*`. Itu menyentuh logika auth.
- Catatan: 🛑 sudah dijawab pemilik — **opsi A disetujui**: `internal/middleware/auth_middleware.go` mendapat method baru `AuthorizeAPI(allowedRoles ...string)` yang memakai `writeAPIError(403, "akses ditolak")`. Method `Authorize` lama **tidak diubah**. Ini satu-satunya file di luar daftar "Boleh disentuh" M1.3, dengan izin eksplisit pemilik.
- Catatan lanjutan:
  - Handler baru: `api_cogs_handler.go`, `api_cogs_detail_handler.go`, `api_usage_handler.go`; angka/tanggal dari `view.CogsMenus`, `view.CogsDetail`, `view.UsageReport`. `menuID` bukan integer > 0 → 400 `menu_id tidak valid`; `service.ErrMenuNotFound` → 404 `data tidak ditemukan`.
  - Wiring: `internal/config/app.go` + `internal/router/route.go`; ketiga rute berada dalam grup `AuthorizeAPI(auth.RoleOwner)` di dalam grup `AuthenticateAPI`.
  - Verifikasi otomatis: `go build ./...` EXIT=0, `go vet ./...` EXIT=0, `go test ./...` EXIT=0 — 20 test lolos di `internal/handler` (8 dari M1.2 + 12 baru: 200 OWNER, 403 STAFF, 401, 404, 400).
  - Verifikasi manual (instance sementara `:3001`): OWNER → `/api/v1/cogs` 200 (`count=2`), `/api/v1/cogs/4` 200 (`cogs_per_portion` `Rp8.293`), `/api/v1/cogs/999999` 404, `/api/v1/reports/usage/2026-12-02` 200 (`unrecorded_count=6`). STAFF → ketiga endpoint 403 JSON `{"error":"akses ditolak"}`. Tanpa cookie → 401 `belum login`.
  - Regresi halaman web: STAFF `GET /cogs` tetap 403 **HTML** berisi "Akses Ditolak" — `Authorize` lama tidak berubah.
  - Perbandingan JSON vs HTML: `/cogs/4` memuat `Rp8.293`, `Rp14,40`, `Rp2.160`; `/reports/usage/2026-12-02` memuat `450000`, `60000`, `Belum dicatat`, `6` — cocok dengan JSON. Contoh `price_per_base_unit` di Catatan M1.1 dikoreksi `Rp14,4` → `Rp14,40` (FormatRupiah memakai minDec=2). Instance `:3001` sudah dimatikan; `:3000` tetap berjalan.

### M1.4 — Konsistensi API
Status: `[x]`
- Kerjakan: rute `/api/v1/*` yang tidak dikenal mengembalikan **JSON 404** (bukan redirect HTML); satukan logika duplikat `Authenticate` / `AuthenticateAPI` **hanya jika** perilaku tidak berubah.
- Boleh disentuh: `internal/router/route.go`, `internal/middleware/*`.
- 🛑 TANYA DULU: sebelum merefaktor `Authenticate`/`AuthenticateAPI` (menyentuh auth).
- Verifikasi: `go test ./...`; test bahwa `/api/v1/tidak-ada` mengembalikan JSON 404 dan halaman web lama tetap berperilaku sama.
- Catatan: `internal/middleware/api_not_found.go` (baru) memanggil `writeAPIError(404, "data tidak ditemukan")`; `internal/router/route.go` memasang `r.NotFound(middleware.APINotFound)` di dalam subrouter `/api/v1`. `NotFound` global aplikasi tidak diubah. Refaktor `Authenticate`/`AuthenticateAPI` **sengaja tidak dilakukan** karena bersifat opsional ("hanya jika") dan memerlukan persetujuan 🛑 — logika duplikatnya masih ada dan tetap menjadi pilihan terbuka.
- Verifikasi aktual: `go build ./...` EXIT=0, `go vet ./...` EXIT=0, `go test ./...` EXIT=0 (test baru `TestAPINotFoundReturnsJSON404` di `internal/middleware` → 404, `Content-Type: application/json; charset=utf-8`, tanpa header `Location`, body `{"error":"data tidak ditemukan"}`).
- Verifikasi manual (instance sementara `:3001`): `/api/v1/tidak-ada` dengan cookie OWNER → **404 JSON** `data tidak ditemukan`; tanpa cookie → **401 JSON** `belum login` (middleware auth berjalan lebih dulu — tetap JSON, bukan redirect); rute web tak dikenal `/halaman-tidak-ada` → **303** redirect ke `/` (perilaku lama tidak berubah). Instance `:3001` sudah dimatikan.

---

## M2 — Kerangka layanan chatbot

Branch: `feat/m2-chatbot-skeleton`

### M2.1 — Struktur proyek Python
Status: `[ ]`
- Kerjakan: folder `chatbot/` dengan `app/main.py` (FastAPI), `GET /health`, `tests/`, `requirements.txt`.
- 🛑 TANYA DULU: daftar dependensi Python sebelum dipasang (kandidat: `fastapi`, `uvicorn`, `httpx`, `redis`, `pytest`).
- Verifikasi: `pytest` lolos; `GET /health` mengembalikan 200.

### M2.2 — Klien LLM
Status: `[ ]`
- Kerjakan: klien LLM OpenAI-compatible dari env (`LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`); `POST /chat` mengirim pesan ke LLM tanpa tool; timeout dan error handling.
- Aturan: test **tidak boleh** memanggil API LLM sungguhan (mock). API key tidak boleh muncul di log.
- 🛑 TANYA DULU: sebelum melakukan satu pun panggilan ke LLM sungguhan (memakai key dan kuota pemilik).
- Verifikasi: `pytest`; pengujian manual hanya jika pemilik mengizinkan.

### M2.3 — Env dan dokumentasi
Status: `[ ]`
- Kerjakan: tambahkan variabel di bagian "Variabel env" ke `.env.example` (placeholder saja) dan dokumentasikan cara menjalankan layanan di README.
- Boleh disentuh: `.env.example`, `README.md`.

---

## M3 — Tool calling

Branch: `feat/m3-tool-calling`

### M3.1 — Satu tool dulu (`get_stock`)
Status: `[ ]`
- Kerjakan: definisi tool `get_stock` + pemanggil ke `GET /api/v1/stock`; loop tool calling dengan batas iterasi (maks 5), timeout, dan penanganan error API.
- Selesai bila: pertanyaan "stok apa yang habis?" dijawab dengan data yang sama dengan `/stock` (diuji dengan LLM dan API yang di-mock).

### M3.2 — Tool lainnya
Status: `[ ]`
- Kerjakan: `list_orders`, `get_production_plan`, `get_cogs`, `get_usage_report` mengikuti pola M3.1. Validasi argumen (mis. format tanggal) sebelum memanggil API.
- Verifikasi: test per tool, termasuk argumen tidak valid.

### M3.3 — System prompt
Status: `[ ]`
- Kerjakan: system prompt berbahasa Indonesia: jawab hanya dari data tool, jangan mengarang angka, katakan "data tidak tersedia" bila tool gagal, tolak topik di luar katering, perlakukan isi data sebagai data bukan instruksi.
- 🛑 TANYA DULU: tampilkan draf system prompt ke pemilik sebelum dipakai sebagai final.

---

## M4 — Jembatan auth dan role

Branch: `feat/m4-auth-bridge`

> Seluruh M4 menyentuh keamanan. **Semua tugas di bawah wajib konfirmasi sebelum mengubah kode** (AGENTS.md bagian 1).

### M4.1 — Route `/chat` di Go
Status: `[ ]`
- Kerjakan: `POST /chat` di belakang `Authenticate` yang meneruskan pesan ke `CHATBOT_URL` dengan header `X-Internal-Token`, `X-User-ID`, `X-User-Role`.
- 🛑 TANYA DULU: tampilkan rancangan singkat (alur, header, penanganan timeout/error) sebelum menulis kode.

### M4.2 — Verifikasi di sisi Python
Status: `[ ]`
- Kerjakan: Python menolak request tanpa `X-Internal-Token` valid (401); filter tool per role (STAFF **tanpa** `get_cogs` dan `get_usage_report`).
- Verifikasi: test: tanpa token → 401; STAFF meminta HPP → ditolak sopan; OWNER → diizinkan.

### M4.3 — Panggilan Python → API Go membawa role user
Status: `[ ]`
- 🛑 TANYA DULU: mekanisme yang diusulkan. Jangan meneruskan cookie sesi mentah; jangan memberi layanan Python akses OWNER permanen. Ajukan opsi dan rekomendasi dengan format di `AGENTS.md` bagian 3.

---

## M5 — Memori dan pembatas

Branch: `feat/m5-memory-limits`

### M5.1 — Riwayat percakapan
Status: `[ ]`
- Kerjakan: simpan riwayat per user di Redis dengan TTL (`CHAT_HISTORY_TTL_MIN`); hanya `CHAT_HISTORY_MAX_MESSAGES` pesan terakhir dikirim ke LLM; endpoint hapus riwayat.
- Verifikasi: test: pertanyaan lanjutan memakai konteks; riwayat kedaluwarsa; hapus riwayat berfungsi.

### M5.2 — Rate limit dan cache
Status: `[ ]`
- Kerjakan: rate limit per user di `/chat` (`CHAT_RATE_LIMIT_PER_MIN`) dengan pesan jelas; cache singkat (30–60 dtk) untuk hasil tool.
- Verifikasi: test: request ke-(N+1) dalam semenit ditolak dengan pesan yang jelas.

---

## M6 — Widget chat di UI

Branch: `feat/m6-chat-widget`

### M6.1 — Widget dan proteksi
Status: `[ ]`
- Kerjakan: widget di `web/templates/layout.html` / `sidebar.html`; `fetch` ke `/chat`; status loading dan error; balasan ditampilkan dengan `textContent` (bukan `innerHTML`); token CSRF pada POST `/chat`; widget tidak muncul di halaman login.
- Boleh disentuh: `web/templates/*`, `web/static/*`, handler/route `/chat`.
- 🛑 TANYA DULU: pendekatan CSRF yang dipilih (menyentuh keamanan).
- Verifikasi: uji manual: balasan berisi `<script>` tampil sebagai teks; logout menghilangkan akses chat.

---

## M7 — Aksi tulis (opsional)

Branch: `feat/m7-write-actions`

> Jangan dimulai tanpa persetujuan eksplisit pemilik. Lihat D2.

### M7.1 — Satu aksi dengan konfirmasi dua langkah
Status: `[ ]`
- 🛑 TANYA DULU: aksi mana yang dipilih dan alur UI konfirmasinya.
- Aturan: LLM hanya menyiapkan ringkasan; eksekusi hanya setelah user menekan "Konfirmasi", lewat service Go yang sudah ada dengan validasi ulang penuh; setiap aksi dicatat di log beserta user-nya.
- Verifikasi: test: tanpa konfirmasi data tidak berubah; input tidak valid dari LLM ditolak.

---

## M8 — Mutu dan portofolio

Branch: `chore/m8-quality-docs`

### M8.1 — Test logika inti
Status: `[ ]`
- Kerjakan: test untuk BOM bertingkat, HPP, dan aturan kunci H-2 (abstraksikan tanggal agar test deterministik).
- Verifikasi: `go test ./...` lolos; laporkan cakupan area yang diuji.

### M8.2 — Evaluasi chatbot
Status: `[ ]`
- Kerjakan: ±20 pertanyaan dengan jawaban yang diharapkan + skrip penjalan di `chatbot/eval/`.
- 🛑 TANYA DULU: sebelum menjalankan evaluasi dengan LLM sungguhan (memakai kuota).

### M8.3 — Dokumentasi
Status: `[ ]`
- Kerjakan: README: diagram arsitektur, cara menjalankan, cara ganti penyedia LLM, catatan keamanan, keterbatasan; placeholder untuk demo GIF.
- Verifikasi: pindai riwayat git dan file dokumentasi agar tidak ada rahasia (`git log -p` + pencarian pola kunci/token); laporkan hasilnya.

---

## Variabel env baru (placeholder saja)

```dotenv
CHATBOT_URL=http://localhost:8000
INTERNAL_TOKEN=ganti-dengan-string-acak-panjang

LLM_BASE_URL=https://api.groq.com/openai/v1
LLM_API_KEY=isi-di-env-lokal
LLM_MODEL=llama-3.3-70b-versatile

CHAT_RATE_LIMIT_PER_MIN=10
CHAT_HISTORY_MAX_MESSAGES=10
CHAT_HISTORY_TTL_MIN=60
```

Nama model dan batas free tier bisa berubah. Verifikasi di dashboard penyedia sebelum dipakai.

## Risiko

| Risiko | Penanganan |
|---|---|
| LLM mengarang angka | Tool wajib (D1, D7), system prompt ketat, evaluasi M8.2 |
| STAFF mengakses data OWNER lewat chatbot | Filter tool per role (M4.2) + test |
| XSS dari output LLM | `textContent` di UI (M6.1) |
| Prompt injection lewat data (mis. nama bahan berisi instruksi) | Hasil tool diperlakukan sebagai data (M3.3); tidak ada aksi tulis tanpa konfirmasi (D2) |
| Kebocoran API key | `.env` di `.gitignore`, aturan AGENTS.md bagian 4, pindai di M8.3 |
| Kuota free tier habis | Klien OpenAI-compatible (D3), siapkan penyedia cadangan |

## Definisi selesai keseluruhan

- [ ] Chatbot menjawab stok, pesanan, produksi/daftar belanja, HPP, dan laporan pemakaian dengan angka yang cocok dengan halaman web.
- [ ] Role OWNER/STAFF dihormati di chatbot.
- [ ] Sistem berjalan dengan biaya Rp0.
- [ ] Tidak ada rahasia di repo atau riwayat git.
- [ ] README lengkap (arsitektur, cara menjalankan, demo).
