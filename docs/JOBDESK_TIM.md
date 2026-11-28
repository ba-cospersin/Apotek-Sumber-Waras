# JOBDESK TIM — SISTEM STOK APOTEK BERBASIS BATCH

### Apotek Sumber Waras

Status acuan: **29 November 2026**

Dokumen ini menggabungkan pembagian tugas tim dan catatan kerja Backend Lead menjadi satu acuan. Aturan bisnis, matriks authorization, struktur database, dan status implementasi tetap mengikuti **`docs/RANCANGAN_FINAL.md`**. Dokumen ini menjawab satu hal yang tidak dijelaskan di rancangan: **setiap orang memegang file apa, wajib membaca file apa, dan harus membuktikan apa.**

Kode final saat ini berada di branch `merge-FE`. Branch `main` belum memuat seluruh integrasi dan harus diperbarui melalui Pull Request sebelum dianggap rilis.

---

## A. PETA PERAN

| Peran | Nama | Fokus utama | Modul kode |
|---|---|---|---|
| Backend Lead & Integrator | — | Fondasi, route, session, kontrak, integrasi, review, pengujian | `cmd/`, `internal/app/`, `config/`, `database/`, `middleware/`, `router/`, `view/`, `auth/`, migration/seed, `tests/support`, `tests/akses`, `tests/halaman` |
| Frontend Developer 1 | Nuzul | Login, layout, komponen UI, data master, penerimaan, persediaan, opname, kedaluwarsa | `web/templates/` halaman terkait, `web/static/css/` terkait, `web/static/js/` terkait |
| Frontend Developer 2 | Restu | Kasir, retur, dashboard, laporan, struk | `web/templates/` halaman terkait, `web/static/css/` terkait, `web/static/js/` terkait |
| Backend Developer 1 — Owner | Rizki | Akun, data master, dashboard, agregasi laporan | `internal/auth/` (koordinasi), `internal/owner/` |
| Backend Developer 2 — Kasir | Zidan | Penjualan, FEFO, pembayaran, retur, laba | `internal/cashier/` |
| Backend Developer 3 — Gudang | Hanan | Penerimaan, batch, persediaan, opname, blokir, tindak lanjut | `internal/warehouse/` |

**Aturan utama:** setiap orang memiliki modulnya sendiri, tetapi wajib membaca modul lain yang berhubungan. Backend Lead tidak mengambil alih query dan business logic milik anggota.

---

## B. TANGGUNG JAWAB DAN FILE WAJIB DIBACA

### 1. Backend Lead & Integrator

**Tanggung jawab**

1. Menjaga arsitektur `cmd → app → router → handler → service → repository → MySQL`.
2. Menjaga kontrak URL, HTTP method, nama field, format JSON, dan status code.
3. Memasang `RequireLogin` dan `RequireRole` pada semua route halaman dan endpoint.
4. Menjaga satu connection pool database dan dependency wiring di `internal/app`.
5. Menjaga migration/seed berurutan dan tidak merusak data.
6. Melakukan review PR, menguji alur lintas modul, dan memperbarui dokumentasi.
7. Menjaga aturan stok yang sama dipakai Kasir dan Gudang.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `cmd/server/main.go` | Urutan startup: config → database → `app.New` → HTTP server. |
| `internal/app/app.go` | Satu-satunya tempat merakit renderer, auth, router, dan seluruh modul. |
| `internal/config/config.go` | Pembacaan `.env`/environment dan validasi konfigurasi wajib. |
| `internal/database/db.go` | Pembuatan dan pengaturan connection pool MySQL. |
| `internal/model/user.go` | Model `User` yang dipakai auth, middleware, dan tampilan. |
| `internal/middleware/auth.go` | Cookie `session`, validasi token, `RequireLogin`, `CurrentUser`, dan header `no-store`. |
| `internal/middleware/role.go` | `RequireRole` dan respons `403`. |
| `internal/router/router.go` | `pagePaths`, `pageConfigs`, `pageRoles`, route statis, `/health`, dan route login. |
| `internal/router/page_renderer.go` | Renderer halaman server-side dan pengisian `PageData`. |
| `internal/view/templates.go` | Embed template, `RenderPage`, `RenderLogin`, label role, dan avatar. |
| `internal/auth/handler.go` | Alur `GET/POST /login`, `POST /logout`, dan `GET /profil`. |
| `internal/auth/repository.go` | Pencarian user, session hash SHA-256, retry deadlock, validasi sesi. |
| `internal/auth/service.go` | bcrypt, token acak, penolakan akun nonaktif, dan pesan login yang aman. |
| `internal/owner/*_handler.go`, `internal/owner/*_service.go` | Kontrak dan aturan data master, pengguna, dashboard, dan laporan. |
| `internal/cashier/handler.go`, `service.go`, `stok_kasir.go`, `retur_service.go` | Alur penjualan/retur dan aturan stok yang harus sama dengan gudang. |
| `internal/warehouse/handler.go`, `service.go`, `types.go` | Alur penerimaan, batch, opname, blokir, dan disposal. |
| `migrations/001_init.sql` … `006_add_batch_blocked_by.sql` | Urutan perubahan skema dan alasan setiap migration. |
| `seed/001_users.sql` … `009_clean_supplier_names.sql` | Data demo dan skenario status batch. |
| `tests/support/support.go` | Helper DB uji, server HTTP, login, fixture, dan cleanup. |
| `tests/akses/akses_test.go` | Matriks 12 halaman × 3 role dan akses API. |
| `tests/halaman/*_test.go` | Kontrak route, header, profil, dan render Data Master. |
| `docs/RANCANGAN_FINAL.md` | Acuan tunggal aturan bisnis, authorization, DB, dan status implementasi. |
| `tests/README.md` | Konvensi penempatan dan cara menjalankan tes. |

**Definisi selesai:** `go test ./...` lulus, seluruh route role benar, migration+seed bersih, dan tidak ada endpoint yang mengubah stok di luar service.

---

### 2. Backend Owner — Rizki

**Tanggung jawab**

1. Manajemen akun: tambah, ubah, reset password, aktif/nonaktif, dan role.
2. Data master: obat, satuan/konversi, harga jual, dan PBF.
3. Validasi duplikasi kode obat, nama PBF, dan satuan per obat.
4. Dashboard Owner: KPI, grafik, komposisi stok, alert, aktivitas, opname terakhir.
5. Agregasi laporan stok, kedaluwarsa, laba, dan kerugian.
6. Koordinasi dengan Lead untuk session/middleware dan dengan Kasir/Gudang untuk sumber data.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `internal/auth/handler.go`, `repository.go`, `service.go` | Login, logout, session, dan reset password. Jangan ubah kontrak tanpa Lead. |
| `internal/owner/user.go` | Tipe baris/user baru dan error validasi. |
| `internal/owner/user_handler.go` | Daftar, tambah, ubah, reset password, aktif/nonaktif. |
| `internal/owner/user_repository.go` | Query pengguna, pengecekan duplikat, dan aturan Owner terakhir. |
| `internal/owner/user_service.go` | Normalisasi nama/username/email/role/password dan validasi. |
| `internal/owner/user_view.go` | Inisial, label role, badge, dan tanggal. |
| `internal/owner/dashboard.go` | Struktur data dashboard. |
| `internal/owner/dashboard_repository.go` | Query KPI, tren 7 hari, batch, aktivitas, opname. |
| `internal/owner/dashboard_service.go` | Penyusunan dashboard dan status jadwal opname. |
| `internal/owner/dashboard_handler.go`, `dashboard_routes.go` | Render `/dashboard` khusus Owner. |
| `internal/owner/DataMaster_handler.go` | Aksi data master dan pemetaan error ke status HTTP. |
| `internal/owner/DataMaster_view.go` | Helper dialog, format input, dan teks pencarian. |
| `internal/owner/Datamaster_routes.go` | Route data master khusus Owner. |
| `internal/owner/Medicine.go`, `Medicine_repository.go`, `Medicine_service.go` | CRUD obat, kategori, stok minimum, dan satuan dasar otomatis. |
| `internal/owner/Unit.go`, `Unit_repository.go`, `Unit_service.go` | Satuan, konversi, harga jual, dan aturan satuan dasar. |
| `internal/owner/Supplier.go`, `Supplier_repository.go`, `Supplier_service.go` | CRUD PBF dan validasi nama unik. |
| `internal/owner/Laporan_handler.go` | Empat tab laporan dan filter. |
| `internal/owner/Laporan_Repository.go` | Query stok per batch, lapisan, dan kerugian. |
| `internal/owner/Laporan_Service.go` | Status batch, rentang tanggal, dan agregasi laba. |
| `internal/owner/Laporan_type.go`, `Laporan_view.go` | Tipe laporan dan format tampilan. |
| `web/templates/dashboard.html`, `data_master.html`, `manajemen_pengguna.html`, `laporan.html` | Kontrak field dan data yang dikirim ke UI. |
| `tests/owner/owner_test.go` | Skenario sukses/gagal data master, pengguna, reset password. |

**Batas:** Backend Owner tidak mengubah aturan stok/FEFO. Untuk laporan laba, gunakan `LabaProvider` yang diisi service Kasir pada `LaporanService.Laba` agar angka sama dengan `/laporan/laba`.

---

### 3. Backend Kasir — Zidan

**Tanggung jawab**

1. Pencarian obat yang memiliki stok boleh dijual.
2. Konversi satuan, harga jual, dan validasi pembayaran.
3. FEFO, alokasi multi-lapisan, penguncian, dan pengurangan stok.
4. Penyimpanan penjualan, snapshot harga, dan struk.
5. Retur konsumen, refund historis, dan kelayakan stok.
6. Laba kotor, laba bersih setelah retur, dan margin.
7. Pengujian transaksi bersamaan dan stok tidak negatif.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `internal/cashier/handler.go` | Route JSON, parsing body, status error, dan struk. |
| `internal/cashier/service.go` | `CariObat`, `Jual`, `Struk`, validasi, dan transaksi database. |
| `internal/cashier/repository.go` | Query obat/satuan, `DBTX`, `WithTx`, dan pencarian yang hanya menampilkan stok boleh dijual. |
| `internal/cashier/stok_kasir.go` | Aturan `AKTIF`, `qty_sisa > 0`, ED > 1 bulan, serta tambah/kurangi stok. |
| `internal/cashier/fefo.go` | Urutan ED lalu `tanggal_terima`, dan alokasi qty per lapisan. |
| `internal/cashier/hitung.go` | Konversi, pembulatan, total item, kembalian, dan validasi pembayaran. |
| `internal/cashier/types.go` | Kontrak input/output JSON dan error. |
| `internal/cashier/retur_repository.go` | Transaksi asal, kunci alokasi, total retur sebelumnya, dan penyimpanan retur. |
| `internal/cashier/retur_service.go` | Batas retur kumulatif, refund, kelayakan satu kali, dan penambahan stok. |
| `internal/cashier/laba_repository.go`, `laba_service.go` | Laba per transaksi, ringkasan, margin, dan retur. |
| `tests/cashier/alur_test.go` | Alur HTTP sukses/gagal kasir dan retur. |
| `tests/cashier/integration_test.go` | Multi-batch, dua kasir, retur bersamaan, laba, dan batas ED. |
| `web/templates/kasir.html`, `web/templates/retur.html`, `web/templates/cashier/struk_penjualan.html` | Field yang dikirim frontend dan data yang ditampilkan. |
| `web/static/js/kasir.js`, `retur.js`, `struk.js` | Urutan request, nama field, dan penanganan error UI. |

**Batas:** fungsi stok tidak boleh diubah hanya di Kasir. Jika aturan berubah, samakan dengan `internal/warehouse/service.go` dan `internal/cashier/stok_kasir.go`, lalu minta review Lead.

---

### 4. Backend Gudang — Hanan

**Tanggung jawab**

1. Penerimaan faktur PBF dan identitas batch.
2. Lapisan penerimaan, konversi qty, harga beli, dan validasi ED.
3. Cek stok per batch, penelusuran, dan status jual.
4. Blokir batch beserta alasan, waktu, dan user.
5. Stock opname, selisih, dan alokasi penyesuaian per lapisan.
6. Pemusnahan/retur PBF, kompensasi, dan nilai kerugian.
7. Konsistensi stok setelah penerimaan, penjualan, retur, opname, dan disposal.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `internal/warehouse/handler.go` | Endpoint JSON/form, preview opname, opsi penerimaan, dan detail. |
| `internal/warehouse/service.go` | Aturan penerimaan, batch, blokir, opname, disposal, status jual, dan ringkasan. |
| `internal/warehouse/repository.go` | Query/transaksi, penguncian, retry deadlock, dan insert/update. |
| `internal/warehouse/respons.go` | Respons JSON vs form, redirect `?ok/?error`, dan pemetaan error. |
| `internal/warehouse/types.go` | Kontrak input/output dan error modul gudang. |
| `internal/cashier/stok_kasir.go` | Aturan stok yang harus sama dengan kasir. |
| `tests/gudang/gudang_test.go` | Penerimaan, duplikat, batch diblokir, opname, blokir, disposal. |
| `web/templates/penerimaan.html`, `cek_stok.html`, `stock_opname.html`, `kedaluwarsa.html` | Field dan data yang dipakai UI gudang. |
| `web/static/js/penerimaan.js`, `cek_stok.js`, `stock_opname.js`, `kedaluwarsa.js`, `gudang-common.js` | Kontrak request/response dan alur dialog. |

**Batas:** batch `DIBLOKIR` tidak boleh menerima stok baru dan tidak boleh diopname. Tindak lanjut `RUSAK`/`PENARIKAN` wajib setelah blokir.

---

### 5. Frontend Developer 1 — Nuzul

**Tanggung jawab**

1. Login, layout utama, sidebar, header, profil, dan komponen UI bersama.
2. Halaman Data Master dan Manajemen Pengguna.
3. Halaman Penerimaan Barang.
4. Halaman Cek Stok & Batch.
5. Halaman Stock Opname.
6. Halaman Kedaluwarsa & Blokir.
7. Menjaga Design System dan menghubungkan halaman ke endpoint Owner/Gudang.

**Catatan:** branch `Fe_Nujul` berisi FE awal. Implementasi final sudah dirombak dan berada di file di bawah ini. Gunakan file final sebagai acuan, bukan template lama di branch tersebut.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `docs/RANCANGAN_FINAL.md` BAB IV dan BAB VII | Peta halaman, menu per role, dan struktur file. |
| `web/templates/layouts/base.html` | Kerangka halaman, urutan CSS/JS, dan versi cache. |
| `web/templates/partials/sidebar.html` | Menu dan pembatasan role. |
| `web/templates/partials/header.html` | Judul, tanggal, profil, logout. |
| `web/templates/auth/login.html` | Form login dan pesan error. |
| `web/templates/profil.html` | Kartu profil tanpa sidebar. |
| `web/templates/data_master.html` | Tab obat/satuan/PBF dan dialog. |
| `web/templates/manajemen_pengguna.html` | Daftar akun, dialog, reset password. |
| `web/templates/penerimaan.html` | Form faktur, baris obat, riwayat. |
| `web/templates/cek_stok.html` | Ringkasan, filter, detail batch. |
| `web/templates/stock_opname.html` | Form opname, preview, riwayat. |
| `web/templates/kedaluwarsa.html` | Batch bermasalah, blokir, disposal. |
| `web/static/css/base.css`, `layout.css`, `login.css` | Token warna, tipografi, tombol, form, tabel, sidebar. |
| `web/static/css/data_master.css`, `manajemen_pengguna.css`, `penerimaan.css`, `cek_stok.css`, `stock_opname.css`, `kedaluwarsa.css` | Gaya halaman yang menjadi tanggung jawabnya. |
| `web/static/js/interactions.js`, `layout.js`, `login.js` | Toast, dialog, sidebar mobile, validasi login. |
| `web/static/js/data_master.js` | Dialog dan tab data master. |
| `web/static/js/penerimaan.js` | Opsi PBF/obat/batch, baris dinamis, total, simpan. |
| `web/static/js/gudang-common.js` | Helper fetch/format/dialog halaman gudang. |
| `web/static/js/cek_stok.js`, `stock_opname.js`, `kedaluwarsa.js` | Filter, detail, preview, blokir, disposal. |
| `internal/owner/DataMaster_handler.go`, `Medicine_service.go`, `Unit_service.go`, `Supplier_service.go` | Field dan validasi data master. |
| `internal/owner/user_handler.go`, `user_service.go` | Field akun dan reset password. |
| `internal/warehouse/handler.go`, `respons.go` | Endpoint dan format respons gudang. |
| `tests/halaman/*_test.go` | Kontrak render dan route yang tidak boleh berubah. |

---

### 6. Frontend Developer 2 — Restu

**Tanggung jawab**

1. Halaman Kasir, keranjang, pembayaran, dan struk.
2. Halaman Retur Konsumen.
3. Dashboard Owner.
4. Halaman Laporan empat tab.
5. Menjaga konsistensi Design System bersama FE 1.
6. Menghubungkan halaman ke endpoint Kasir/Owner/Gudang.

**File wajib dibaca dan dipahami**

| File | Yang harus dipahami |
|---|---|
| `docs/RANCANGAN_FINAL.md` BAB IV | Layout, menu, dan isi halaman. |
| `web/templates/layouts/base.html`, `web/templates/partials/header.html`, `web/templates/partials/sidebar.html` | Kerangka dan komponen bersama. |
| `web/templates/kasir.html` | Pencarian, keranjang, pembayaran, dialog struk. |
| `web/templates/cashier/struk_penjualan.html` | Struk dan aturan cetak. |
| `web/templates/retur.html` | Transaksi asal, alokasi batch, refund, kelayakan. |
| `web/templates/dashboard.html` | KPI, grafik, komposisi, alert, aktivitas. |
| `web/templates/laporan.html` | Empat tab, filter, paginasi, detail lapisan. |
| `web/static/css/kasir.css`, `retur.css`, `struk_penjualan.css` | Gaya transaksi dan retur. |
| `web/static/css/dashboard.css`, `laporan.css` | Gaya dashboard dan laporan. |
| `web/static/js/kasir.js` | Cari obat, keranjang, qty, pembayaran, struk. |
| `web/static/js/retur.js` | Cari transaksi, qty, refund, simpan, kelayakan. |
| `web/static/js/laporan.js` | Buka/tutup detail lapisan. |
| `web/static/js/struk.js` | Cetak struk. |
| `internal/cashier/handler.go`, `types.go` | Kontrak JSON kasir/retur. |
| `internal/cashier/service.go`, `retur_service.go`, `laba_service.go` | Aturan yang menentukan data yang tampil. |
| `internal/owner/dashboard_service.go`, `Laporan_Service.go` | Data dashboard dan laporan. |
| `tests/cashier/alur_test.go`, `tests/owner/owner_test.go` | Skenario sukses/gagal yang harus tetap berjalan. |

---

## C. PETA MENU FRONTEND DAN BACKEND

| No | Menu | Frontend | Backend utama | File UI utama |
|---:|---|---|---|---|
| 1 | Data Master | FE 1 | Backend Owner | `data_master.html`, `data_master.css`, `data_master.js` |
| 2 | Manajemen Pengguna | FE 1 | Backend Owner | `manajemen_pengguna.html`, `manajemen_pengguna.css` |
| 3 | Penerimaan Barang | FE 1 | Backend Gudang | `penerimaan.html`, `penerimaan.css`, `penerimaan.js` |
| 4 | Cek Stok, Opname, Kedaluwarsa | FE 1 | Backend Gudang | `cek_stok.html`, `stock_opname.html`, `kedaluwarsa.html` + CSS/JS terkait |
| 5 | Kasir / Penjualan | FE 2 | Backend Kasir | `kasir.html`, `kasir.css`, `kasir.js` |
| 6 | Retur Konsumen | FE 2 | Backend Kasir | `retur.html`, `retur.css`, `retur.js` |
| 7 | Dashboard | FE 2 | Backend Owner | `dashboard.html`, `dashboard.css` |
| 8 | Laporan | FE 2 | Backend Owner + data Kasir/Gudang | `laporan.html`, `laporan.css`, `laporan.js` |
| 9 | Login, layout, profil | FE 1 | Backend Lead/Owner | `web/templates/auth/login.html`, `web/templates/layouts/base.html`, `web/templates/partials/*`, `web/templates/profil.html` |

Dashboard dan laporan digabung sebagai satu kelompok FE 2 agar beban FE 1 dan FE 2 seimbang. Halaman Manajemen Pengguna dan Profil dimasukkan ke FE 1 karena masih bagian dari fondasi/data master.

---

## D. KONTRAK ROUTE DAN RESPONS

### Halaman

| Halaman | URL | Role |
|---|---|---|
| Login | `/login` | publik |
| Dashboard | `/dashboard` | OWNER |
| Kasir | `/kasir` | OWNER, KASIR |
| Penerimaan | `/penerimaan` | OWNER, GUDANG |
| Cek Stok | `/cek-stok` | OWNER, GUDANG |
| Retur | `/retur` | OWNER, KASIR |
| Stock Opname | `/stock-opname` | OWNER, GUDANG |
| Kedaluwarsa | `/kedaluwarsa` | OWNER, GUDANG |
| Laporan | `/laporan` | OWNER |
| Data Master | `/data-master` | OWNER |
| Manajemen Pengguna | `/manajemen-pengguna` | OWNER |
| Profil | `/profil` | semua |
| Struk | `/struk-penjualan?id=...` | OWNER, KASIR |

### Endpoint aksi utama

| Modul | Endpoint |
|---|---|
| Auth | `POST /login`, `POST /logout`, `GET /profil` |
| Kasir | `GET /kasir/obat`, `POST /kasir/transaksi`, `GET /kasir/struk/{id}` |
| Retur | `GET /retur/penjualan/{id}`, `POST /retur`, `GET /retur/riwayat`, `POST /retur/{id}/kelayakan` (Owner) |
| Laba | `GET /laporan/laba` (Owner) |
| Data Master | `POST /data-master/obat`, `POST /data-master/obat/{id}/edit`, `POST /data-master/obat/{id}/status`, `POST /data-master/obat/{id}/satuan`, `POST /data-master/satuan/{id}/edit`, `POST /data-master/satuan/{id}/status`, `POST /data-master/pbf`, `POST /data-master/pbf/{id}/edit` |
| Pengguna | `POST /manajemen-pengguna`, `POST /manajemen-pengguna/{id}/edit`, `POST /manajemen-pengguna/{id}/status` |
| Penerimaan | `GET/POST /gudang/penerimaan`, `GET /gudang/penerimaan/{id}` |
| Persediaan | `GET /gudang/persediaan`, `GET /gudang/persediaan/ringkasan`, `GET /gudang/persediaan/batch/{id}`, `POST /gudang/persediaan/batch/{id}/blokir` |
| Opname | `GET/POST /gudang/stock-opname`, `GET /gudang/stock-opname/{id}`, `GET /gudang/stock-opname/preview`, `GET /gudang/opsi/penerimaan` |
| Disposal | `GET/POST /gudang/tindak-lanjut` |
| Alias form | `POST /penerimaan`, `POST /stock-opname`, `POST /kedaluwarsa/{id}/blokir`, `POST /kedaluwarsa/tindak-lanjut` |

**Format JSON:** sukses `{"data": ...}`, gagal `{"error": "..."}`.

**Format form:** sukses `303` ke halaman asal dengan `?ok=...`; gagal validasi `303` dengan `?error=...`, sedangkan konflik data dapat mengembalikan `4xx`.

**Status yang harus dipertahankan:** `400` validasi, `401` belum login, `403` role salah, `404` data tidak ditemukan, `409` konflik stok/duplikat/status final.

---

## E. URUTAN KERJA DAN STATUS

| Tahap | Isi | Status |
|---:|---|---|
| 1 | Kesepakatan kebutuhan, role, ERD, struktur folder, kontrak | Selesai |
| 2 | Fondasi Go, database, login/session, layout, komponen UI | Selesai |
| 3 | Data master dan penerimaan barang | Selesai |
| 4 | Penjualan, FEFO, pembayaran, cek stok | Selesai |
| 5 | Retur, stock opname, blokir, disposal | Selesai |
| 6 | Dashboard dan empat tab laporan | Selesai |
| 7 | Integrasi dan pengujian keseluruhan | Selesai di `merge-FE`; `main` masih perlu PR merge |

**Pekerjaan yang masih berjalan**

1. Merge `merge-FE` ke `main` melalui PR, lalu verifikasi ulang.
2. Merge arsip `Fe_Nujul` setelah `main` final, jika kredit kontribusi FE awal ingin dicatat.
3. Menjaga tes dan dokumentasi tetap sinkron setiap ada perubahan.

---

## F. ATURAN KOORDINASI

1. **Kontrak dulu, kode kemudian.** Perubahan URL, method, nama field, atau format respons harus disepakati Backend Lead + FE terkait.
2. **Frontend tidak mengubah field sendiri.** Jika butuh field baru, minta backend menambahkannya di handler/service, bukan menebak dari UI.
3. **Backend tidak mengubah respons diam-diam.** Jika response berubah, beri tahu FE dan perbarui tes.
4. **Aturan stok satu versi.** Kasir dan Gudang wajib memakai aturan yang sama: `AKTIF`, `qty_sisa > 0`, ED > 1 bulan, dan blokir batch. Implementasi saat ini ada di `internal/cashier/stok_kasir.go` dan `internal/warehouse/service.go`; perubahan salah satu harus disamakan.
5. **Tidak ada edit stok langsung.** Semua perubahan stok melalui penerimaan, penjualan, retur layak jual, opname, atau disposal.
6. **Migration dan seed milik Lead.** Anggota yang menambah kolom/tabel mengajukan migration dan meminta review.
7. **Design System milik FE 1.** FE 2 mengikuti token dan komponen di `base.css`; perubahan global dibahas berdua.
8. **Git:** satu branch per modul, PR ke `main`, tidak force-push branch orang lain, `.env` tidak di-commit. Untuk PR multi-author gunakan **Merge commit** atau **Rebase and merge**, bukan Squash.
9. **Pelaporan:** setiap anggota melaporkan file yang diubah, tes yang dijalankan, dan kendala. Jika belum selesai, sebutkan bagian yang sudah dan belum.
10. **Definisi selesai:** kode terbaca, build/test lulus, kondisi sukses dan gagal diuji, tidak melanggar `RANCANGAN_FINAL.md`.

---

## G. TEKNOLOGI

| Bagian | Teknologi |
|---|---|
| Bahasa backend | Go |
| HTTP server | `net/http` |
| Template | `html/template` |
| Frontend | HTML, CSS, JavaScript |
| Database | MySQL |
| Akses database | `database/sql` |
| Autentikasi | bcrypt + session server-side (SHA-256) |
| Version control | Git dan GitHub |
| Pengujian | `go test`, tes black-box/sistem di `tests/` |

---

## H. MENJALANKAN DAN MEMVERIFIKASI

```bash
cp .env.example .env          # Windows: Copy-Item .env.example .env
go mod download
go run ./cmd/migrate
go run ./cmd/seed
go run ./cmd/server
```

Pemeriksaan:

```bash
go test ./...
go vet ./...

# ASW = Apotek Sumber Waras; tes integrasi memakai database uji
ASW_INTEGRASI=1 DB_NAME=proyek_pemweb_test go test ./tests/... -v -count=1
```

PowerShell:

```powershell
$env:ASW_INTEGRASI='1'
$env:DB_NAME='proyek_pemweb_test'
go test ./tests/... -v -count=1
```

Database uji harus berakhiran `_test` agar tes tidak menyentuh database `proyek_pemweb`.

---

## I. BATAS YANG TIDAK BOLEH DILANGGAR

1. Tiga role saja: `OWNER`, `KASIR`, `GUDANG`.
2. Kasir mencatat retur, Owner menilai kelayakan, Gudang tidak menangani retur konsumen.
3. Stok hanya kembali jika retur `LAYAK_JUAL`.
4. Batch diblokir tidak boleh dijual, tidak boleh menerima stok baru, dan tidak boleh diopname.
5. Retur kumulatif tidak boleh melebihi qty yang dibeli.
6. Disposal tidak boleh melebihi sisa lapisan penerimaan.
7. Harga historis pada transaksi tidak boleh diubah.
8. Route role lain harus ditolak server, bukan hanya disembunyikan di sidebar.
9. Halaman Kasir hanya menampilkan obat yang punya stok boleh dijual.
10. Jangan mengubah `docs/RANCANGAN_FINAL.md` tanpa keputusan pemilik proyek.

---

## J. REFERENSI

- Aturan bisnis, authorization, database, dan status implementasi: `docs/RANCANGAN_FINAL.md`.
- Konvensi tes: `tests/README.md`.
- Status rincian fitur dan hasil audit: `docs/RANCANGAN_FINAL.md` bagian **7.4 Status Implementasi dan Hasil Audit**.
- Struktur file lengkap: `docs/RANCANGAN_FINAL.md` BAB VII.
