# Catatan Code Walkthrough — Modul Produksi & Belanja
**Repositori:** `catering-planning-system-mysql` · **Bahasa:** Go + MySQL · **Tujuan:** cheat sheet untuk pertahanan kode (code defense) tingkat universitas.

> Catatan penting untuk penguji: modul Produksi **hanya merencanakan** (bersifat *read-only*). Tidak ada tombol "Selesaikan Produksi". Yang benar-benar ditulis ke database adalah **pencatatan pemakaian stok** di modul Stok (`/stock/usages`). Pemakaian inilah yang nantinya memengaruhi stok dan laporan produksi. Hal ini dijelaskan di Bagian 1.3.

---

## 1. Peta Arsitektur & Alur Eksekusi End-to-End

### 1.1 Peta lapisan (layer map)

```
Browser
  │  GET /production  |  GET /production/{date}  |  POST /stock/usages
  ▼
internal/router/route.go:93-94, 121-130        ← daftar rute + middleware
  ▼
internal/middleware/auth_middleware.go:28-53  ← cek cookie session_id (Redis)
  ▼
internal/handler/production_handler.go:31/64   ← baca query/URL, panggil service
internal/handler/stock_handler.go:130/156      ← (cabang pencatatan pemakaian)
  ▼
internal/service/production_service.go:28/45   ← otak: transaksi, BOM, defisit
internal/service/stock_service.go:246/279      ← (cabang pencatatan pemakaian)
  ▼
internal/repository/production_repository.go:22/51/73  ← SQL MySQL
internal/repository/order_repository.go:22     ← ambil pesanan per production_date
internal/repository/stock_repository.go:67/74/86      ← (cabang pencatatan)
  ▼
MySQL 8.0 (catering_db: orders, order_items, recipes, recipe_items,
           ingredients, ingredient_prices, stock_movements)
  ▼
internal/view/production.go:42/49  +  view/explosion.go:73  +  view/stock.go:97
  ▼
web/templates/pages/production/index.html / show.html
  ▼
web/render.go:53 → web/templates/layout.html → browser
```

### 1.2 Alur A — membuka `/production` (daftar tanggal produksi)

| Langkah | `file:baris` | Penjelasan singkat |
|---|---|---|
| 1 | `internal/router/route.go:48`, `:93` | Rute `/production` masuk grup `Authenticate`, dipetakan ke `ProductionHandler.Index`. |
| 2 | `internal/middleware/auth_middleware.go:28-53` | Cookie `session_id` dicek ke Redis; kalau tidak ada → redirect `/auth/login`. |
| 3 | `internal/handler/production_handler.go:31-46` | `Index` membaca query `?date=`. Jika ada dan valid (`:35-40`) → redirect ke `/production/YYYY-MM-DD`; jika invalid → tampilkan error (`:41`); jika kosong → `renderIndex` (`:45`). |
| 4 | `internal/handler/production_handler.go:48-62` | `renderIndex` memanggil `ListUpcoming`, lalu menyiapkan data template: `title`, `active`, `errors`, `date`, `dates`. |
| 5 | `internal/service/production_service.go:28-43` | `ListUpcoming` membuka transaksi **read-only** (`:30`), memanggil repository (`:35`), menghitung `AllLocked` per tanggal (`:39-41`), lalu `Commit` (`:42`). `defer tx.Rollback()` (`:34`) menjamin rollback otomatis bila error. |
| 6 | `internal/repository/production_repository.go:22-49` | Query agregasi `orders` + `order_items`: `COUNT(DISTINCT o.id)`, `SUM(portions)`, `MAX(event_date)` untuk `production_date >= today`, `LIMIT 60`. |
| 7 | `internal/view/production.go:42-48` | `ProductionDates` mengubah `time.Time` jadi label Indonesia (`FormatDateID`) dan tanggal ISO untuk URL. |
| 8 | `web/templates/pages/production/index.html:32-50` | `{{range .dates}}` menampilkan tabel; `{{if .AllLocked}}` memilih badge "Pesanan terkunci" atau "Masih dapat berubah". |
| 9 | `web/render.go:53-71` | Template dieksekusi dengan layout bersama (`layout.html`, `sidebar.html`, `form-errors.html`) dan ditulis sebagai HTML UTF-8. |

### 1.3 Alur B — memilih tanggal `/production/{date}` (intinya: rencana produksi)

| Langkah | `file:baris` | Penjelasan singkat |
|---|---|---|
| 1 | `internal/router/route.go:94` | `{date}` ditangkap chi sebagai path value. |
| 2 | `internal/handler/production_handler.go:64-69` | `Show` mem-parse tanggal dengan `timeutil.ParseDateISO`; invalid → 404. |
| 3 | `internal/handler/production_handler.go:71-75` | Panggil `GetPlan(ctx, date, time.Now())`. |
| 4 | `internal/service/production_service.go:47` | `BeginTx` dengan `ReadOnly: true` **dan** `Isolation: sql.LevelRepeatableRead` → semua query melihat snapshot yang konsisten. |
| 5 | `internal/service/production_service.go:52` → `internal/repository/order_repository.go:22-49` | Ambil semua pesanan dengan `production_date = tanggal` (filter `? IS NULL OR ... = DATE(?)`). |
| 6 | `internal/service/production_service.go:56-61` | Loop pesanan: tandai `Locked`, jumlahkan `TotalPortions`, dan cek `HasEditableOrders`. |
| 7 | `internal/service/production_service.go:62` → `production_repository.go:51-71` | Ambil total porsi per menu (`SUM(oi.portions) GROUP BY menu_id`). |
| 8 | `internal/service/production_service.go:66` → `production_repository.go:73-148` | Ambil kebutuhan bahan: CTE rekursif BOM + stok + harga terbaru. |
| 9 | `internal/service/production_service.go:70`, `:148-203` | `BuildRequirements` (status Kurang/Cukup) dan `BuildShoppingList` (defisit + jumlah beli + biaya). |
| 10 | `internal/service/production_service.go:75-78` | `Commit`, kembalikan `model.ProductionPlan`. |
| 11 | `internal/handler/production_handler.go:77-87` | `view.ProductionPlan` memecah plan jadi 5 data template; render `production/show.html`. |
| 12 | `web/templates/pages/production/show.html:74-86, 104-124, 144-161, 190-222` | Tampilkan tabel pesanan (status terkunci), total per menu, kebutuhan bahan, dan daftar belanja. |

### 1.4 Alur C — "menyelesaikan produksi" / mencatat pemakaian stok

Karena Produksi tidak punya endpoint tulis, satu-satunya aksi nyata adalah mencatat **USAGE**:

| Langkah | `file:baris` | Penjelasan singkat |
|---|---|---|
| 1 | `internal/router/route.go:126-127` | `GET /stock/usages/new` → form; `POST /stock/usages` → `CreateUsage`. |
| 2 | `internal/handler/stock_handler.go:130-133` | `NewUsagePage` mengisi default `movement_date` dan `production_date` = hari ini (WIB). |
| 3 | `internal/handler/stock_handler.go:156-180` | `CreateUsage` decode form (`:158`), panggil `RecordUsage` (`:162`), tangani error validasi (`:168-171`), tangani peringatan stok negatif (`:173-177`), lalu redirect ke `/stock/movements`. |
| 4 | `internal/service/stock_service.go:246-260` | `RecordUsage` validasi tanggalproduksi (`:248-251`), catatan (`:252-255`), lalu **membalik tanda** quantity dengan `NegateForUsage` (`:259`, implementasi `:59`) dan meneruskan ke `recordNegative` dengan tipe `"USAGE"`. |
| 5 | `internal/service/stock_service.go:279-311` | `recordNegative`: `BeginTx` (`:280`), `defer Rollback` (`:284`), kunci baris bahan `FOR UPDATE` (`:285`), hitung stok proyeksi (`:292`), minta konfirmasi bila negatif (`:296-298`), `InsertUsage`/`InsertAdjustment` (`:299-303`), `Commit` (`:307`). |
| 6 | `internal/repository/stock_repository.go:86-89` | `INSERT INTO stock_movements (... type='USAGE' ... production_date ...)`, quantity di-`CAST(... AS DECIMAL(18,4))`. |
| 7 | Umpan balik ke Produksi | Karena `stock` CTE di `production_repository.go:95-98` menjumlahkan **semua** `stock_movements`, pemakaian yang dicatat langsung mengubah angka "Stok Saat Ini" dan daftar belanja. Kolom `production_date`-nya dipakai laporan pemakaian (`reports/usage`). |

---

## 2. Bedah Per File — "Ini Bagian Apa & Fungsinya Apa"

### 2.1 `internal/router/route.go`

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `type RouteConfig` `:13-26` | Kerangka/wadah semua handler yang akan dipasang ke router. | Menyimpan `chi.Router`, semua handler (termasuk `ProductionHandler`, `StockHandler`), dan middleware auth supaya bisa dipanggil dari `Setup()`. | 12 field → satu struct konfigurasi. |
| `Setup()` `:28-38` | Tempat pemasangan awal. | Pasang file statis `/web/static/*` (`:29-30`), redirect 404 ke `/` (`:32-34`), lalu panggil grup rute (`:36-37`). | Tidak ada → efek samping berupa rute terdaftar. |
| `SetupAuthRoutes()` `:46-131`, `r.Use(Authenticate)` `:48` | Grup rute yang **wajib login**. | Semua rute di dalam grup dicek sesi Redis dulu. | `chi.Router` → rute terlindungi. |
| `r.Get("/production", ...Index)` `:93` | Rute daftar tanggal. | Mengarahkan GET `/production` ke `ProductionHandler.Index`. | HTTP GET → `Index`. |
| `r.Get("/production/{date}", ...Show)` `:94` | Rute detail satu tanggal. | `{date}` dibaca lewat `r.PathValue("date")` di handler. | HTTP GET + path date → `Show`. |
| `r.Route("/stock", ...)` `:121-130`, `GET /stock` `:122`, `GET /stock/movements` `:123`, `GET/POST /stock/usages` `:126-127` | Rute modul Stok yang dipakai Produksi. | Menyediakan monitoring stok, riwayat mutasi, dan form pencatatan pemakaian. | HTTP → handler stock. |
| `r.Group(Authorize(RoleOwner))` `:95-102` | Pembatasan HPP & laporan. | Hanya OWNER yang boleh `/cogs` dan `/reports/usage`; STAFF dapat 403. | Role → izin. |

### 2.2 `internal/config/app.go` (perakitan dependency)

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `type BootstrapConfig` `:20-27` | Kantong koneksi & utilitas dari `main.go`. | Menampung `DB`, `RedisClient`, logger, decoder form, validator, dan router. | 6 field → struct. |
| `Bootstrap()` `:29-85` | "Rakitan" aplikasi (dependency wiring). | Membuat repo (`:31-40`), service (`:43-51`), handler (`:54-64`), middleware (`:67`), lalu memasang rute (`:70-85`). Baris `:37` = `productionRepo`, `:47` = `productionService`, `:60` = `productionHandler`, `:77` = disuntik ke router. | `*BootstrapConfig` → aplikasi siap dipakai. |

### 2.3 `internal/handler/production_handler.go`

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `type ProductionHandler` `:17-21` | Struct handler (3 field: `Log`, `Renderer`, `ProductionService`). | Menjadi jembatan HTTP → service. Tidak berisi logika bisnis. | 3 field → struct. |
| `NewProductionHandler()` `:23-29` | Konstruktor. | Menyuntik logger, renderer, dan service. | `log, renderer, production` → `*ProductionHandler`. |
| `Index()` `:31-46` | Handler halaman daftar tanggal. | Baca `?date=` (`:33`). `if raw != ""` (`:35`): parse (`:36`), valid → redirect 303 (`:38`), invalid → error "Format tanggal tidak valid" (`:41`). Tanpa query → `renderIndex` (`:45`). | `http.ResponseWriter, *http.Request` → HTML/redirect. |
| `renderIndex()` `:48-62` | Fungsi render biasa (dipakai dua cabang `Index`). | Panggil `ListUpcoming` (`:49`), cek error (`:51-54`), susun data template (`:56-61`) termasuk `date` hari ini dan `dates` hasil `view.ProductionDates`. | `writer, ctx, now, errs` → HTML `production/index.html`. |
| `Show()` `:64-88` | Handler halaman rencana satu tanggal. | Parse path date (`:65`), 404 bila invalid (`:66-68`), panggil `GetPlan` (`:71`), `view.ProductionPlan` (`:77`), render 6 data template (`:79-87`). | `writer, request` → HTML `production/show.html`. |
| `fail()` `:90-93` | Penanganan error seragam. | Tulis log dengan error (`:91`) dan balas 500 "Terjadi kesalahan pada server" (`:92`). | `writer, err, message` → respons 500. |

### 2.4 `internal/service/production_service.go` — **otak modul**

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `type ProductionService` `:17-22` | Struct service. | Menyimpan logger, `*sql.DB`, repo produksi, dan repo pesanan (dipakai untuk ambil order + status kunci). | 4 field → struct. |
| `NewProductionService()` `:24-26` | Konstruktor. | Menyuntik keempat dependency secara posisional. | `log, db, production, orders` → `*ProductionService`. |
| `ListUpcoming()` `:28-43` | Ambil ringkasan tanggal produksi. | `today` dari WIB (`:29`); `BeginTx` read-only (`:30`); `defer Rollback` (`:34`); panggil repo (`:35`); **loop** `:39-41` mengisi `AllLocked`; `Commit` (`:42`). | `ctx, now` → `[]ProductionDateSummary, error`. |
| `if err != nil` `:31-33, :36-38` | Guard error. | Gagal buka transaksi / query → langsung return error (rollback otomatis oleh `defer`). | — |
| `for i := range rows` `:39-41` | Loop penandaan status. | Untuk setiap tanggal, `AllLocked = OrderLocked(MaxEventDate, today)`. | `rows` → `rows` dengan flag terisi. |
| `GetPlan()` `:45-79` | **Fungsi utama** merakit seluruh rencana produksi. | Transaksi read-only + repeatable read (`:47`); ambil order (`:52`), menu (`:62`), kebutuhan (`:66`), hitung belanja (`:70`), rakit `ProductionPlan` (`:74`), commit (`:75`). | `ctx, date, now` → `*ProductionPlan, error`. |
| `total, editable := 0, false` `:56` + `for` `:57-61` | Loop akumulasi pesanan. | `orders[i].Locked = OrderLocked(...)` (`:58`); `total += TotalPortions` (`:59`); `editable = editable || !Locked` (`:60`) → true jika masih ada pesanan yang bisa diubah. | `orders` → `total`, `editable`. |
| `if err = tx.Commit()` `:75-77` | Penutup transaksi. | Kalau commit gagal, plan tidak dikembalikan. | `error` → `plan`/error. |
| `parseRat()` `:81-87` | Parser desimal aman. | `big.Rat.SetString` (`:82`) mengubah string MySQL ("72000.00") jadi rasional eksak; `if !ok` (`:83`) → error. | `string` → `*big.Rat, error`. |
| `ratString()` `:88-138` | Formatter rasional → string desimal. | Jika bulat → `Num().String()` (`:89-91`). `for` `:96-103` menghitung faktor 2; `for` `:105-112` menghitung faktor 5; `if d != 1` (`:113-115`) → pakai `RatString()`; `for` `:121-126` skala pembilang; `if n < 0` (`:128-131`) simpan tanda; `if len(text) <= scale` (`:133-135`) padding nol; `:136-137` susun "123.45" dan buang nol berlebih. | `*big.Rat` → `string`. |
| `ceilDiv()` `:139-146` | **Rumus pembulatan satuan beli.** | `q = shortage / base` (`:140`); `QuoRem` (`:141`); `if rem > 0 → quo+1` (`:142-144`) → *ceiling*. Contoh: 36 ml / 5000 ml → 1 jerigen. | `a, b *big.Rat` → `*big.Int` (jumlah paket). |
| `BuildRequirements()` `:148-160` | Penentu status Kurang/Cukup per bahan. | `for` `:150-158`; parse kebutuhan & stok (`:151-152`); `if required != nil && stock != nil` (`:154`) lalu `short = required.Cmp(stock) > 0` (`:155`). | `[]ProductionRequirementRow` → `[]ProductionRequirement`. |
| `BuildShoppingList()` `:161-203` | **Perhitungan defisit & biaya belanja.** | `for` `:164-200`; parse `required`, `stock`, `base` (`:165-176`); `shortage = required - stock` (`:177`); `if shortage <= 0 → continue` (`:178-180`); `buy = ceilDiv(shortage, base)` (`:181`); `if !buy.IsInt64()` (`:182-184`) jaga overflow; `if price == nil` (`:186-188`) → `PriceIncomplete = true`; `else` `:189-198` `subtotal = buy * price` (`:193`) dan `total.Add` (`:197`). | `[]ProductionRequirementRow` → `ShoppingList, error`. |

**Rumus kunci yang bisa diucapkan ke dosen:**
- Kebutuhan bahan = `Σ (porsi menu × quantity resep / yield_qty)` — dihitung SQL di repo `:84` dan `:90`.
- Stok gudang = `SUM(quantity)` semua mutasi — repo `:96-98`.
- Defisit = `kebutuhan − stok` — service `:177`.
- Jumlah beli = `⌈defisit / isi per satuan beli⌉` — service `:139-146`, dipanggil `:181`.
- Estimasi biaya = `jumlah beli × harga satuan beli` — service `:193`, total `:197-201`.

### 2.5 `internal/repository/production_repository.go` — **semua SQL produksi**

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `type ProductionRepository` `:12-14` | Struct repository. | Menyimpan logger; semua method menerima `*sql.Tx` dari service. | 1 field → struct. |
| `NewProductionRepository()` `:16-20` | Konstruktor. | Menyuntik logger. | `logger` → `*ProductionRepository`. |
| `ListUpcomingDates()` `:22-49` | Query daftar tanggal. | SQL `:23-31`: `SELECT production_date, COUNT(DISTINCT o.id), COALESCE(SUM(oi.portions),0), MAX(event_date) ... WHERE production_date >= ? GROUP BY production_date ORDER BY production_date LIMIT 60`. `tx.Query(..., today)` (`:33`); **loop** `for rows.Next()` `:40-46` scan 4 kolom. | `tx, today` → `[]ProductionDateSummary, error`. |
| `ListMenuTotals()` `:51-71` | Query total porsi per menu. | SQL `:53`: join `orders → order_items → recipes`, `SUM(oi.portions)`, `GROUP BY oi.menu_id, r.name`. `if err` `:56-58`; loop `:62-68`. | `tx, productionDate` → `[]ProductionMenu, error`. |
| `ListRequirements()` `:73-148` | **Query paling penting: BOM bertingkat + stok + harga.** | Lihat bedah CTE di bawah. `tx.Query(query, productionDate, today)` (`:127`); `for` `:134-145` scan 8 kolom; `if price.Valid` `:140-143` mengubah NULL jadi `*string`. | `tx, productionDate, today` → `[]ProductionRequirementRow, error`. |

**Bedah CTE di `ListRequirements` (`production_repository.go:74-125`)**

| CTE / baris | Ini Bagian Apa | Fungsinya Apa |
|---|---|---|
| `menu_totals` `:75-80` | Akar perhitungan. | `SUM(oi.portions)` per menu untuk tanggal produksi itu, di-`CAST(... AS DECIMAL(18,6))`. Placeholder `?` di `:79` = production date. |
| `exploded` `:81-88` | **Multi-level BOM explosion.** | Anchor `:82`: tiap menu mulai dengan `qty = total porsi`, `depth = 0`. Rekursi `:84`: `e.qty * ri.quantity / r.yield_qty` — turun ke `sub_recipe_id`; `WHERE e.depth < 20` (`:88`) mencegah loop tak hingga. |
| `requirements` `:89-94` | Agregasi bahan. | `ROUND(SUM(e.qty * ri.quantity / r.yield_qty), 4)` untuk item yang `ingredient_id IS NOT NULL` → jumlah tiap bahan per porsi produksi. |
| `stock` `:95-98` | Stok gudang. | `SUM(quantity)` dari `stock_movements` dikelompokkan per bahan (PURCHASE +, USAGE −, ADJUSTMENT ±). |
| `latest_price` `:99-108` | Harga acuan terbaru. | Join dengan subquery `MAX(effective_from)` yang **≤ tanggal hari ini** (`:105`) → harga berlaku saat ini, bukan harga masa depan. |
| `SELECT` `:109-124` | Output ke Go. | `:114-116` mengubah `DECIMAL` jadi string bersih: `CAST(... AS CHAR)` → `TRIM(TRAILING '0')` → `TRIM(TRAILING '.')` → `COALESCE/NULLIF` (mencegah "" atau NULL). `:117-119` harga boleh NULL. `LEFT JOIN` `:122-123` membuat stok/harga yang missing tetap tampil. `ORDER BY i.name` `:124`. |

### 2.6 `internal/repository/order_repository.go` (potongan yang dipakai Produksi)

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `ListSummaries()` `:22-49` | Query daftar pesanan (dipanggil `GetPlan:52`). | SQL `:23-31`: `LEFT JOIN order_items`, `COUNT(oi.menu_id)`, `COALESCE(SUM(oi.portions),0)`, filter opsional `(? IS NULL OR o.event_date = DATE(?))` dan `(? IS NULL OR o.production_date = DATE(?))` (`:27-28`), `GROUP BY`, `ORDER BY`. `tx.Query(query, eventDate, eventDate, productionDate, productionDate)` (`:33`) — Produksi mengirim `eventDate=nil`, `productionDate=&date`. Loop `:40-46`. | `tx, *time.Time, *time.Time` → `[]OrderSummary, error`. |

### 2.7 `internal/service/order_service.go` & `internal/timeutil/date.go` (aturan kunci H−2)

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `const lockedMessage` `:24` | Teks pesan UI. | "Pesanan terkunci karena tanggal acara kurang dari 2 hari lagi". | konstanta string. |
| `OrderLocked()` `:36` | **Aturan kunci H−2.** | `DaysUntil(eventDate, today) < 2` → true bila acara kurang dari 2 hari lagi. Dipakai di `production_service.go:40` dan `:58`. | `eventDate, today` → `bool`. |
| `DaysUntil()` `timeutil/date.go:32-36` | Selisih hari. | `:33-34` normalisasi jam ke 00:00 UTC, `:35` `(e-d).Hours()/24` dibulatkan ke `int`. | `eventDate, today` → `int`. |
| `Today()` `timeutil/date.go:12-15` | Aman timezone. | Ubah `now` ke WIB (UTC+7, `:8`), ambil Y/M/D, kembalikan tanggal 00:00 UTC supaya perbandingan tanggal konsisten. | `time.Time` → `time.Time`. |
| `ParseDateISO()` `:17-23` | Parser tanggal URL/form. | Terima hanya `YYYY-MM-DD` (`:18-19`), kembalikan UTC. | `string` → `time.Time, error`. |
| `FormatDateISO()` `:25`, `FormatDateID()` `:27-30` | Formatter tampilan. | ISO untuk URL/value input; Indonesia ("30 Nov 2026") untuk label. | `time.Time` → `string`. |

### 2.8 `internal/model/production_model.go` (DTO)

| Struct & baris | Ini Bagian Apa | Fungsinya Apa | Field penting |
|---|---|---|---|
| `ProductionRequirementRow` `:7-16` | Hasil **mentah** query SQL. | Sengaja semua angka berupa `string` (`:6`) agar presisi `DECIMAL` tidak hilang. Field: `IngredientID`, `Name`, `BaseUnit`, `PurchaseUnit`, `BaseQtyPerPurchaseUnit`, `RequiredQty`, `StockQty`, `PricePerPurchaseUnit *string` (nullable). |
| `ProductionMenu` `:18-22` | Baris tabel "Total per Menu". | `MenuID`, `MenuName`, `Portions`. |
| `ProductionDateSummary` `:24-30` | Baris daftar tanggal. | `Date`, `OrderCount`, `TotalPortions`, `MaxEventDate`, `AllLocked`. |
| `ProductionRequirement` `:32-38` | Baris tabel "Kebutuhan Bahan Baku". | `Name`, `Unit`, `Required`, `Stock`, `Short bool`. |
| `ShoppingItem` `:40-49` | Baris tabel "Daftar Belanja". | `Name`, `Unit`, `Shortage`, `BuyQty`, `PurchaseUnit`, `HasPrice`, `PricePerPurchaseUnit`, `Subtotal`. |
| `ShoppingList` `:51-55` | Ringkasan belanja. | `Items`, `TotalCost`, `PriceIncomplete bool`. |
| `ProductionPlan` `:57-65` | Paket hasil `GetPlan`. | `Date`, `Orders`, `Menus`, `TotalPortions`, `HasEditableOrders`, `Requirements`, `Shopping`. |

### 2.9 `internal/view/production.go` (penterjemah data → template)

| Nama & baris | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `ProductionDateRow` `:10-14`, `ProductionHeader` `:15-19`, `ProductionOrder` `:20-25`, `ProductionRequirementRow` `:26-29`, `ShoppingRow` `:30-35`, `ShoppingView` `:36-40` | Struct siap pakai template. | Menyimpan versi string dari angka desimal + flag boolean untuk badge. | — |
| `ProductionDates()` `:42-48` | Konversi daftar tanggal. | `for` `:44-46` membuat label Indonesia + tanggal ISO + `AllLocked`. | `[]model.ProductionDateSummary` → `[]ProductionDateRow`. |
| `ProductionPlan()` `:49-69` | **Pecah plan jadi 5 bagian template.** | `:50` header (prev/next date pakai `AddDate(0,0,±1)`); loop order `:52-54`; loop requirement `:56-58` dengan `FormatQuantity`; loop shopping `:60-67`, `if row.HasPrice` `:62-65` isi harga/subtotal. | `*model.ProductionPlan` → 5 nilai (header, orders, menus, requirements, shopping). |
| `FormatRupiahString()` `:71-81` | Format uang dari string. | `big.Rat.SetString` (`:72`), `if !ok` (`:73-75`) kembalikan apa adanya; `decimals=2`, `if r.IsInt()` (`:77-79`) jadi 0; delegasi ke `FormatRupiah`. | `string` → `string` ("Rp540.000"). |
| `FormatQuantity()` `view/explosion.go:73-87` | Format jumlah. | `FloatString(2)` (`:78`), buang nol belakang (`:79-82`), `if out=="" || "-"` (`:83-85`) → "0". Dipanggil `view/production.go:57,61`. | `string` → `string`. |
| `FormatRupiah()` `view/ingredient_price_view.go:83-117` | Format Rupiah final. | `FloatString(maxDec)` (`:93`), tanda negatif (`:94-95`), pemisah ribuan titik (`:105-110`), awalan "Rp" (`:112`), koma desimal (`:113-115`). | `*big.Rat, minDec, maxDec` → `string`. |

### 2.10 Template HTML

**`web/templates/pages/production/index.html`**

| Baris | Ini Bagian Apa | Fungsinya Apa |
|---|---|---|
| `1-4` | Definisi blok `content` + judul. | Menampilkan heading "Produksi & Belanja". |
| `6-14` | Form filter `GET /production`. | Input tanggal `name="date"` (`:9`) + tombol Lihat (`:12`). |
| `16` | Tempat error validasi. | Memanggil partial `form-errors`. |
| `20-52` | Tabel daftar tanggal. | Header `:23-29`; `{{range .dates}}` `:32`; tautan `/production/{{.Date}}` `:34`; angka `:35-36`; **`{{if .AllLocked}}` `:38`** badge "Pesanan terkunci" vs "Masih dapat berubah"; `{{else}}` `:46-49` baris kosong. |

**`web/templates/pages/production/show.html`**

| Baris | Ini Bagian Apa | Fungsinya Apa |
|---|---|---|
| `2-28` | Header halaman. | Judul tanggal (`:4`), ringkasan "X pesanan · Y porsi" (`:6`), tombol Sebelumnya/Berikutnya (`:10-19`) dan `window.print()` (`:20-26`). |
| `30-45` | Form ganti tanggal. | `GET /production` dengan value `.production.Date`. |
| `47-52` | `{{if .production.HasEditableOrders}}`. | Peringatan: kebutuhan bisa berubah sampai semua pesanan terkunci (H−2). |
| `53-57` | `{{if not .orders}}`. | Tampilkan pesan "Tidak ada pesanan..." bila kosong. |
| `74-86` | Tabel Pesanan + **`{{if .Locked}}` `:82-83`**. | Badge **Terkunci** / **Dapat diubah** — status berasal dari `OrderLocked`. |
| `104-124` | Tabel "Total per Menu". | `{{range .menus}}` `:104`, `{{else}}` `:109-115`, footer total `:117-124`. |
| `144-161` | **Tabel "Kebutuhan Bahan Baku"** + **`{{if .Short}}` `:150-151`**. | Badge **Kurang** / **Cukup** — status dari `BuildRequirements:155`. |
| `171-175` | Catatan metode. | Menjelaskan bahwa perbandingan hanya terhadap stok saat ini (tidak mengurangi tanggal lain). |
| `190-213` | **Tabel "Daftar Belanja"**. | `{{range .shopping.Rows}}` `:190`; kekurangan `:194`; **`{{.BuyQty}} {{.PurchaseUnit}}` `:195`** (hasil `ceilDiv`); `{{if .HasPrice}}` `:197,203` harga & subtotal atau "Belum ada harga". |
| `215-222` | Footer total biaya. | `.shopping.TotalCost` `:219`. |
| `226-231` | `{{if .shopping.PriceIncomplete}}`. | Hint bahwa biaya belum lengkap jika ada bahan tanpa harga. |

**`web/render.go:14-15, 19-21, 23-51, 53-71`** — `//go:embed templates` menyisipkan file HTML ke binary; `NewRenderer` menggabungkan `layout.html`, `sidebar.html`, `form-errors.html` dengan setiap halaman (`:28-48`); `Render` mencari template berdasarkan nama (`:54`), mengeksekusi `"layout"` (`:63`), menulis HTML dengan header UTF-8 (`:69-70`).

### 2.11 Terkait: pencatatan & monitoring stok (dipakai Produksi)

| `file:baris` | Ini Bagian Apa | Fungsinya Apa | Parameter → Hasil |
|---|---|---|---|
| `internal/handler/stock_handler.go:35-56` | `Index()` — halaman `/stock`. | Ambil `?q=`, panggil `ListStocks` (`:42`), kirim `negativeCount` (`:52`) dan `view.StockRows` (`:54`) ke template. | request → HTML `stocks/index.html`. |
| `internal/handler/stock_handler.go:58-100` | `Movements()` — riwayat mutasi. | Bangun filter (`:59-64`), panggil `ListMovements` (`:66`), susun pagination (`:93-98`). | request → HTML `stocks/movements.html`. |
| `internal/handler/stock_handler.go:130-133` | `NewUsagePage()`. | Form pemakaian dengan tanggal hari ini (WIB) sebagai default. | request → HTML `stocks/usage.html`. |
| `internal/handler/stock_handler.go:156-180` | `CreateUsage()`. | Decode form (`:158`), `RecordUsage` (`:162`), `if fe != nil` (`:168`) error validasi, `if res.Warning != ""` (`:173`) minta konfirmasi dengan tombol "Tetap Catat", sukses → redirect (`:179`). | POST → redirect/HTML. |
| `internal/handler/stock_handler.go:240-267` | `renderUsage()`. | `if warn != ""` (`:248-250`) ganti label tombol jadi "Tetap Catat"; kirim `warning`, opsi bahan, dan form data ke template. | form + error + warning → HTML. |
| `internal/model/stock_model.go:15-22` | `CreateUsageRequest`. | Field form: `movement_date`, `production_date`, `ingredient_id`, `quantity`, `note`, `confirm_negative`. | DTO form. |
| `internal/model/stock_model.go:31-35, 47-50` | `StockRecord`, `StockWriteResult`. | `StockRecord` dipakai tabel stok; `StockWriteResult` membawa `Warning` untuk konfirmasi stok negatif. | DTO. |
| `internal/service/stock_service.go:21-22, 33-40` | Regex + `ParsePositiveQuantity()`. | Hanya terima `\d{1,12}(\.\d{1,6})?` dan nilai > 0 → menolak "1e3", "1/3", negatif. | `string` → `string, bool`. |
| `internal/service/stock_service.go:59` | `NegateForUsage()`. | `return "-" + q` — mengubah jumlah pemakaian positif dari form menjadi quantity negatif di `stock_movements`. | `string` → `string`. |
| `internal/service/stock_service.go:60-77` | `ListStocks()`. | `BeginTx` (`:61`), repo (`:66`), **loop** `:71-75` menghitung `negativeCount` via `view.IsNegative`, `Commit` (`:76`). | `ctx, SearchStockRequest` → `[]StockRecord, int, error`. |
| `internal/service/stock_service.go:187-195` | `validateBase()`. | Parsing tanggal (`:188`), ID bahan (`:189`), quantity (`:190`), gabung error (`:192-194`). | `date,id,qty,now` → `time.Time, int64, string, ValidatorErrors`. |
| `internal/service/stock_service.go:246-260` | `RecordUsage()`. | Validasi `production_date` wajib ISO (`:248-251`), catatan ≤200 karakter (`:252-255`), lalu `recordNegative(..., NegateForUsage(q), ..., "USAGE")` (`:259`). | `ctx, CreateUsageRequest, now` → `StockWriteResult, errors, error`. |
| `internal/service/stock_service.go:279-311` | `recordNegative()` — **transaksi tulis**. | `BeginTx` `:280`; `defer Rollback` `:284`; `LockIngredient ... FOR UPDATE` `:285`; `ProjectedStock` `:292`; `if negative && confirm != "1"` `:296-298` → kembalikan warning tanpa menulis; `if typ == "USAGE"` `:299-303` pilih `InsertUsage` atau `InsertAdjustment`; `Commit` `:307`. | `ctx,id,d,delta,p,note,confirm,now,typ` → `StockWriteResult, errors, error`. |
| `internal/repository/stock_repository.go:67-72` | `LockIngredient()`. | `SELECT ... FOR UPDATE` mengunci baris bahan agar dua transaksi tidak bertabrakan. | `tx, id` → `*IngredientOption, error`. |
| `internal/repository/stock_repository.go:74-79` | `ProjectedStock()`. | `SUM(quantity) + CAST(? AS DECIMAL(18,4))` → string stok proyeksi + boolean apakah negatif. Dipakai untuk warning. | `tx, id, delta` → `string, bool, error`. |
| `internal/repository/stock_repository.go:86-89` | `InsertUsage()`. | `INSERT ... VALUES (?, DATE(?), 'USAGE', CAST(? AS DECIMAL(18,4)), DATE(?), NULLIF(?,''))`. `production_date` wajib ada (sesuai CHECK migrasi). | `tx,id,d,q,p,n` → `error`. |
| `internal/repository/stock_repository.go:82` | Konversi satuan saat pembelian. | `CAST(? AS DECIMAL) * i.base_qty_per_purchase_unit` — jumlah karung/jerigen dikalikan isinya menjadi gram/ml. | — |
| `db/migrations/20261113150959_create_table_stock_movements.up.sql:1-26` | Skema tabel mutasi. | `:5` CHECK tipe `PURCHASE/USAGE/ADJUSTMENT`; `:6` quantity `DECIMAL(18,4)`; `:8` `production_date`; `:10-20` CHECK: PURCHASE harus > 0, USAGE harus < 0 **dan** punya production_date; `:24-26` index. | — |
| `db/migrations/20261113150738_create_table_recipes.up.sql:1-26` | Skema BOM. | `:4` tipe resep `PREPARED/COMPONENT/MENU`; `:5` `yield_qty`; `:12-13` `ingredient_id` XOR `sub_recipe_id`; `:18-20` larangan self-reference. | — |
| `internal/view/stock.go:43-46` | `IsNegative()`. | `big.Rat.Sign() < 0` → true. Dipakai `stock_service.go:72`. | `string` → `bool`. |
| `internal/view/stock.go:55-74` | `StockEquivalent()` / `equivalent()`. | Membagi stok (gram/ml) dengan `base_qty_per_purchase_unit` untuk menampilkan e.g. "1 karung 5 kg". | `q,b,u` → `string`. |
| `internal/view/stock.go:97-107` | `StockRows()`. | Loop `:99-105` membangun baris tabel stok dengan `FormatQuantity`, `StockEquivalent`, `IsNegative`. | `[]StockRecord` → `[]StockRow`. |
| `web/templates/pages/stocks/usage.html:12-74` | Form pencatatan pemakaian. | `:13` hidden `confirm_negative`; `:16-24` tanggal pemakaian (max hari ini); `:28-37` tanggal produksi; `:41-46` pilihan bahan + stok; `:51-61` jumlah dalam satuan dasar; `:71` tombol submit (label berubah jadi "Tetap Catat" saat warning). | — |

---

## 3. Peta Cepat — "Kalau Dosen Tanya X, Buka File & Baris Ini"

| Pertanyaan dosen | File & baris yang harus dibuka | Jawaban singkat (bisa dibacakan) |
|---|---|---|
| **Di mana logika pengambilan daftar pesanan berdasarkan `production_date`?** | `internal/service/production_service.go:52` → `internal/repository/order_repository.go:22-49` (SQL `:23-31`, filter `:27-28`, bind `:33`) | `GetPlan` meneruskan `productionDate` ke `ListSummaries`; query memakai `(? IS NULL OR o.production_date = DATE(?))` dan `GROUP BY` pesanan. |
| **Di mana kode pemecahan resep bertingkat (*Multi-Level BOM explosion*)?** | `internal/repository/production_repository.go:81-88` (CTE `exploded`), terutama rumus `:84` dan batas `:88`; akar di `:75-80`; agregasi di `:89-94` | CTE rekursif `UNION ALL`: tiap level mengalikan `e.qty × ri.quantity / r.yield_qty`, maksimal 20 level. |
| **Di mana rumus perbandingan kebutuhan vs stok dan defisit belanja?** | `internal/service/production_service.go:148-160` (`short = required.Cmp(stock) > 0` di `:155`) dan `:161-203` (`shortage = required − stock` di `:177`, `continue` di `:178`) | Status Kurang/Cukup di `BuildRequirements`; defisit dihitung di `BuildShoppingList`. |
| **Di mana logika konversi/pembulatan satuan beli (gram → karung, ml → jerigen)?** | `internal/service/production_service.go:139-146` (`ceilDiv`) dipanggil di `:181`; konversi pembelian di `internal/repository/stock_repository.go:82`; tampilan di `internal/view/stock.go:64-74` dan `internal/view/explosion.go:73-87` | `⌈kekurangan / base_qty_per_purchase_unit⌉` → jumlah paket;`quantity × base_qty` saat mencatat pembelian. |
| **Di mana query SQL dan transaksi saat mencatat pemakaian stok?** | `internal/handler/stock_handler.go:156-180` → `internal/service/stock_service.go:246-260` → `:279-311` (`BeginTx :280`, `Rollback :284`, `FOR UPDATE :285`, `Commit :307`) → `internal/repository/stock_repository.go:86-89` | Alur tulis lengkap dengan `FOR UPDATE`, cek stok negatif, dan konfirmasi "Tetap Catat". |
| **Di mana transaksi saat **membaca** rencana produksi?** | `internal/service/production_service.go:30-42` (`ListUpcoming`) dan `:47-78` (`GetPlan`, `ReadOnly + RepeatableRead`) | Transaksi read-only menjaga konsistensi semua angka dalam satu snapshot. |
| **Di mana status pesanan "Terkunci" ditentukan?** | `internal/service/order_service.go:36` → `internal/timeutil/date.go:32-36`; dipakai di `production_service.go:40,58`; tampil di `show.html:82-83` | `DaysUntil(event, today) < 2` → locked (aturan H−2). |
| **Di mana template tabel kebutuhan bahan, daftar belanja, dan status terkunci?** | `web/templates/pages/production/show.html:144-161` (kebutuhan + badge `:150`), `:190-222` (belanja + total `:219`), `:74-86` (status pesanan `:82`); daftar tanggal di `index.html:32-50` (badge `:38`) | Semua data sudah disiapkan `view.ProductionPlan` di `internal/view/production.go:49-69`. |
| **Kenapa angka desimal tidak meleset despite `FLOAT`?** | `internal/model/production_model.go:6-16` (semua angka `string`), `internal/repository/production_repository.go:114-119` (DECIMAL → CHAR), `internal/service/production_service.go:81-87` (`big.Rat`), `internal/view/explosion.go:73-87` (pembulatan hanya saat tampil) | MySQL `DECIMAL` dikirim sebagai string, dihitung dengan `math/big.Rat`, dibulatkan hanya di layer tampilan. |
| **Kenapa harga yang dipakai bisa berubah tiap hari?** | `internal/repository/production_repository.go:99-108` (subquery `MAX(effective_from)` dengan syarat `effective_from <= ?` di `:105`), nilai `today` dikirim dari `production_service.go:127` | Harga acuan terbaru yang **sudah berlaku** pada hari itu yang dipilih. |
| **Apakah stok dihitung per tanggal produksi?** | Tidak — `internal/repository/production_repository.go:95-98` menjumlahkan seluruh `stock_movements`; lihat juga catatan di `show.html:171-175` | Stok bersifat "saat ini", jadi bahan yang sama bisa tampak cukup di dua tanggal berbeda. |
| **Di mana validasi agar pemakaian wajib punya tanggal produksi?** | `internal/service/stock_service.go:248-251` (form), `db/migrations/20261113150959_create_table_stock_movements.up.sql:14-20` (CHECK database) | Dijaga dua lapis: aplikasi dan constraint MySQL. |
