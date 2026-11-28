# RANCANGAN FINAL
## SISTEM STOK APOTEK BERBASIS BATCH
### APOTEK SUMBER WARAS

Dokumen ini merupakan rancangan final sekaligus acuan implementasi proyek **Apotek Sumber Waras**. Isinya disusun mengikuti struktur laporan BAB I sampai BAB VI, kemudian dilengkapi BAB VII tentang struktur proyek dan penjelasan setiap berkas. Dokumen ini menggantikan versi ringkas sebelumnya dan **tidak boleh diubah tanpa keputusan eksplisit pemilik proyek**.

Status acuan: **29 November 2026**.

## Daftar Singkatan

| Singkatan | Arti |
|---|---|
| **ASW** | **Apotek Sumber Waras** (nama proyek dan apotek dalam studi kasus) |
| PBF | Pedagang Besar Farmasi |
| FEFO | First Expired, First Out |
| ED | Expired Date, yaitu tanggal kedaluwarsa |
| HPP | Harga Pokok Penjualan |
| FR | Functional Requirement (kebutuhan fungsional) |
| PK / FK | Primary Key / Foreign Key |

Singkatan **ASW** juga dipakai sebagai awalan penanda milik proyek, misalnya environment variable `ASW_INTEGRASI` yang menandakan bahwa tes integrasi Apotek Sumber Waras boleh dijalankan.

---

# BAB I PENDAHULUAN

## 1.1 Latar Belakang

Apotek Sumber Waras merupakan apotek kecil dengan lima karyawan, dua di antaranya bertugas sebagai kasir. Pencatatan persediaan obat saat ini dilakukan secara manual melalui buku dan sebagian spreadsheet sehingga catatan stok sering tidak sesuai dengan jumlah barang yang sebenarnya. Kondisi ini menyulitkan pemantauan persediaan, meningkatkan risiko kesalahan pencatatan, dan menyebabkan obat berpotensi kedaluwarsa sebelum terjual.

Obat diterima dari Pedagang Besar Farmasi (PBF) beberapa kali dalam seminggu dan disertai faktur penerimaan. Setiap obat memiliki nomor batch dan tanggal kedaluwarsa yang harus ditelusuri. Satu jenis obat dapat diterima melalui beberapa pengiriman dengan nomor batch, tanggal kedaluwarsa, dan harga beli yang berbeda. Selain itu, obat dapat dibeli dalam berbagai satuan, seperti box, strip, tablet, botol, atau tube, dengan isi kemasan yang berbeda untuk setiap jenis obat. Pembeli umumnya membeli dalam satuan kecil, sehingga sistem perlu mendukung konversi satuan dan penetapan harga jual untuk setiap satuan.

Permasalahan lain adalah banyaknya obat yang kedaluwarsa karena barang baru diletakkan di depan rak sehingga barang lama tertinggal. Apotek membutuhkan sistem yang secara otomatis menentukan pengeluaran stok berdasarkan prinsip FEFO (First Expired, First Out), yaitu mengutamakan batch dengan tanggal kedaluwarsa terdekat. Obat yang memasuki batas satu bulan sebelum tanggal kedaluwarsa tidak boleh dijual, tetapi stoknya tetap harus tercatat dan terlihat untuk ditindaklanjuti. Sistem juga harus memeriksa ketersediaan stok sebelum transaksi diselesaikan agar kasir tidak menjual barang melebihi jumlah yang dapat dijual.

Apotek juga membutuhkan mekanisme pengembalian obat yang dapat ditelusuri ke transaksi dan batch asal. Ketika konsumen mengembalikan obat, sistem harus membedakan barang yang layak dijual kembali dengan barang yang perlu ditahan atau tidak layak dijual. Selain itu, apotek perlu dapat menelusuri batch tertentu jika terjadi penarikan obat dari peredaran, serta mencatat pemusnahan atau pengembalian stok kepada PBF. Pada akhir bulan, stock opname dilakukan untuk membandingkan catatan sistem dengan jumlah fisik. Selisih yang terjadi harus tercatat sebagai riwayat penyesuaian, bukan sekadar mengganti angka stok.

Perbedaan harga beli antar batch juga mempengaruhi perhitungan laba. Laba kotor penjualan perlu dihitung berdasarkan harga jual pada saat transaksi dan harga beli dari lapisan penerimaan yang benar-benar dikeluarkan. Perubahan harga jual setelah transaksi tidak boleh mengubah riwayat penjualan. Oleh karena itu, diperlukan aplikasi Sistem Stok Apotek Berbasis Batch yang mampu mengelola persediaan, penjualan, retur, stock opname, serta laporan secara terintegrasi untuk meningkatkan akurasi pencatatan dan membantu mengurangi kerugian akibat obat kedaluwarsa atau bermasalah.

## 1.2 Tujuan

Tujuan perancangan aplikasi Sistem Stok Apotek Berbasis Batch pada Apotek Sumber Waras adalah sebagai berikut.

1. Mengelola data obat, satuan, konversi satuan, serta harga jual setiap satuan secara terstruktur.
2. Mencatat penerimaan barang dari PBF berdasarkan faktur, identitas batch fisik, jumlah penerimaan, tanggal kedaluwarsa, dan harga beli.
3. Menerapkan pengeluaran stok secara otomatis menggunakan prinsip FEFO serta mencegah penjualan ketika stok yang memenuhi syarat tidak mencukupi.
4. Mencatat retur konsumen dan menelusuri batch asal obat yang dikembalikan.
5. Mencatat hasil stock opname beserta selisih dan penyesuaian stok secara terstruktur.
6. Menghitung laba kotor per transaksi berdasarkan harga jual dan harga beli historis, serta menyajikan laporan stok dan kerugian obat.
7. Membatasi akses fitur berdasarkan tiga role, yaitu Owner, Kasir, dan Gudang, dengan pemeriksaan role di sisi server.

## 1.3 Lingkup Aplikasi

Lingkup aplikasi Sistem Stok Apotek Berbasis Batch pada Apotek Sumber Waras meliputi enam kelompok utama berikut.

1. **Pengelolaan data obat dan satuan**, meliputi data obat, satuan jual, konversi satuan, dan harga jual setiap satuan.
2. **Penerimaan barang dari PBF**, meliputi pencatatan faktur, identitas batch fisik, jumlah penerimaan, tanggal kedaluwarsa, dan harga beli setiap penerimaan.
3. **Penjualan dengan FEFO**, meliputi validasi stok, pengambilan stok otomatis, pembayaran tunai dan nontunai, perhitungan kembalian, serta pencetakan struk.
4. **Retur penjualan dan penelusuran batch**, meliputi pencatatan pengembalian obat dari konsumen, pemeriksaan kondisi obat, perhitungan refund, serta penelusuran dan pemblokiran batch yang ditarik dari peredaran.
5. **Pengelolaan stok dan stock opname**, meliputi pencatatan selisih stok, pemblokiran obat yang tidak boleh dijual, serta pencatatan pemusnahan atau pengembalian stok ke PBF.
6. **Laporan dan pemantauan**, meliputi laporan stok per batch, daftar obat mendekati kedaluwarsa, laba kotor per transaksi, laporan kerugian, dan ringkasan dashboard.

## 1.4 Batasan Sistem

Aplikasi dirancang untuk memenuhi kebutuhan utama Apotek Sumber Waras tanpa mencakup seluruh fungsi operasional dan akuntansi apotek. Batasan sistem adalah sebagai berikut.

1. Sistem menggunakan tiga role, yaitu Owner, Kasir, dan Gudang. Sistem tidak menyediakan pendaftaran akun secara publik. Pembuatan, perubahan, reset password, dan penonaktifan akun dilakukan oleh Owner.
2. Login menggunakan **username atau email** dan password. Password disimpan sebagai hash bcrypt. Setiap akun hanya memiliki satu sesi aktif; sesi berlaku maksimal 8 jam dan berakhir setelah 30 menit tanpa aktivitas.
3. Stok dicatat dalam satuan dasar setiap obat. Konversi satuan dan harga jual ditentukan untuk masing-masing jenis obat. Sistem tidak mengelola status kemasan utuh dan kemasan yang sudah dibuka secara terpisah.
4. Pengeluaran stok dilakukan secara otomatis berdasarkan prinsip FEFO. Jika tanggal kedaluwarsanya sama, stok dari lapisan penerimaan yang lebih dahulu diterima diprioritaskan.
5. Obat dengan tanggal kedaluwarsa satu bulan atau kurang dari tanggal transaksi tidak boleh dijual. Batch yang diblokir karena penarikan atau masalah mutu juga tidak boleh dijual, tetapi seluruh stok terkait tetap tercatat.
6. Retur konsumen tidak dibatasi berdasarkan jumlah hari sejak transaksi. Setiap retur harus merujuk pada transaksi penjualan yang berhasil, dan jumlah kumulatif retur tidak boleh melebihi jumlah yang dibeli. Nilai refund menggunakan harga jual historis pada transaksi asli.
7. Obat yang dikembalikan konsumen tidak otomatis menjadi stok layak jual. Obat harus menjalani pemeriksaan kondisi dan kelayakan sebelum dapat ditambahkan kembali ke stok yang boleh dijual.
8. Pengembalian stok ke PBF, pemusnahan, dan tindak lanjut penarikan batch dicatat secara terpisah dari retur konsumen. Jumlah tindak lanjut tidak boleh melebihi stok yang tersisa pada lapisan penerimaan terkait.
9. Pembayaran nontunai dicatat berdasarkan metode dan jumlah pembayaran yang dikonfirmasi petugas. Sistem tidak terintegrasi langsung dengan penyedia pembayaran.
10. Sistem tidak mencakup pengelolaan resep elektronik, manajemen pelanggan, pengadaan otomatis, integrasi langsung dengan sistem PBF atau BPOM, maupun pembukuan akuntansi lengkap.
11. Pergerakan stok harus dapat ditelusuri melalui catatan penerimaan, penjualan, retur, stock opname, atau tindak lanjut batch. Sistem tidak mengizinkan perubahan stok tanpa catatan transaksi yang terkait.
12. Tidak ada fitur membuka kembali batch yang sudah diblokir. Batch yang diblokir hanya dapat ditindaklanjuti melalui pemusnahan atau pengembalian ke PBF.
13. Nomor batch pada data dummy memakai format `KODE-BULAN-TAHUN-URUT` berdasarkan bulan dan tahun kedaluwarsa, misalnya `PAR-01-2028-01`. Pada data nyata, nomor batch mengikuti nomor yang tercetak pada kemasan.

---

# BAB II ANALISIS KEBUTUHAN

## 2.1 Pengguna Sistem (Aktor)

Sistem memiliki tiga aktor utama, yaitu Owner, Kasir, dan Petugas Gudang. Setiap aktor mempunyai hak akses berdasarkan tanggung jawabnya dalam pengelolaan stok dan pelayanan transaksi.

| Aktor | Peran | Hak Akses |
|---|---|---|
| **Owner (Pemilik)** | Pengambil keputusan dan penentu harga jual | Seluruh fitur, termasuk dashboard, laporan laba kotor dan kerugian, pengaturan harga jual, peninjauan kelayakan obat retur, pemblokiran batch, dan manajemen pengguna. |
| **Kasir** | Melayani transaksi penjualan dan pengembalian obat dari konsumen | Penjualan, pemeriksaan stok yang boleh dijual, pencatatan retur konsumen berdasarkan transaksi asal, dan pencetakan struk. |
| **Petugas Gudang** | Mengelola penerimaan barang dan persediaan fisik | Penerimaan barang dari PBF, pemeriksaan stok per batch, stock opname, pemblokiran batch, serta pencatatan pemusnahan atau pengembalian stok ke PBF. |

Sistem tidak menyediakan pendaftaran akun secara publik. Akun pengguna dibuat dan dikelola oleh Owner, sedangkan menu yang tersedia bagi setiap pengguna menyesuaikan role yang dimilikinya. Pengawasan dan keputusan yang memerlukan kewenangan khusus dilakukan sesuai pembagian tanggung jawab internal apotek tanpa menambahkan role baru pada aplikasi.

**Gambar 2.1 Diagram Use Case Pada Proyek Aplikasi Sistem Stok Apotek Berbasis Batch**

### 2.1.1 Matriks Authorization (Final)

Keterangan: ✅ = boleh, ❌ = tidak boleh.

| No | Aksi | Owner | Kasir | Gudang | Catatan |
|---:|---|:---:|:---:|:---:|---|
| 1 | Login dan logout | ✅ | ✅ | ✅ | Semua role. |
| 2 | Lihat profil sendiri | ✅ | ✅ | ✅ | Halaman profil hanya menampilkan data. |
| 3 | Ubah informasi akun sendiri | ❌ | ❌ | ❌ | Perubahan akun dilakukan Owner melalui Manajemen Pengguna. |
| 4 | Buat akun pengguna | ✅ | ❌ | ❌ | Owner melalui Manajemen Pengguna. |
| 5 | Ubah, reset password, dan nonaktifkan akun | ✅ | ❌ | ❌ | Gunakan `is_active`; tidak ada hard delete agar riwayat tetap utuh. |
| 6 | Lihat daftar pengguna | ✅ | ❌ | ❌ | Manajemen Pengguna hanya Owner. |
| 7 | Dashboard | ✅ | ❌ | ❌ | Dashboard dan laporan untuk Owner. |
| 8 | Laporan stok, kedaluwarsa, laba kotor, kerugian | ✅ | ❌ | ❌ | Laporan hanya Owner. |
| 9 | Lihat menu/data master (obat, satuan, konversi, PBF) | ✅ | ❌ | ❌ | Gudang boleh membaca data obat/PBF sebagai referensi formulir penerimaan, tetapi tidak membuka menu Data Master. |
| 10 | Tambah/ubah data master | ✅ | ❌ | ❌ | Data Master hanya Owner. |
| 11 | Ubah harga jual | ✅ | ❌ | ❌ | Harga jual ditentukan Owner. |
| 12 | Mencatat penjualan | ✅ | ✅ | ❌ | Owner memiliki seluruh fitur; Kasir melayani penjualan. |
| 13 | Cetak struk | ✅ | ✅ | ❌ | Mengikuti transaksi penjualan. |
| 14 | Melihat seluruh penjualan | ✅ | ❌ | ❌ | Owner dapat melihat semua transaksi. |
| 15 | Melihat penjualan yang ia layani sendiri | ✅ | ✅ | ❌ | Owner melihat semua; Kasir hanya transaksi miliknya pada alur retur. |
| 16 | Mencatat retur konsumen | ✅ | ✅ | ❌ | Retur konsumen berdasarkan transaksi asal. |
| 17 | Melihat riwayat/detail retur konsumen | ✅ | ✅ | ❌ | Kasir perlu melihat retur yang ia catat. |
| 18 | **Meninjau/menetapkan kelayakan retur** | ✅ | ❌ | ❌ | **Hanya Owner.** |
| 19 | Mencatat penerimaan barang dari PBF | ✅ | ❌ | ✅ | Owner dan Gudang. |
| 20 | Melihat riwayat penerimaan | ✅ | ❌ | ✅ | Owner dan Gudang. |
| 21 | Mencatat stock opname | ✅ | ❌ | ✅ | Owner dan Gudang. |
| 22 | Melihat stok per batch dan penelusuran batch | ✅ | ❌ | ✅ | Kasir melihat stok boleh dijual di halaman Kasir, bukan halaman Cek Stok global. |
| 23 | Blokir batch | ✅ | ❌ | ✅ | Pemblokiran berlaku untuk seluruh lapisan penerimaan batch tersebut. |
| 24 | Tindak lanjut pemusnahan / retur ke PBF | ✅ | ❌ | ✅ | Berbeda dari retur konsumen. |
| 25 | Manajemen pengguna | ✅ | ❌ | ❌ | Hanya Owner. |

### 2.1.2 Koreksi terhadap Matriks Awal

1. **“Meninjau kelayakan obat untuk di retur”**: Gudang ❌, bukan ✅. Hanya Owner ✅. Kasir ❌.
2. **“Login dan ubah informasi akun”**: login dan lihat profil ✅ untuk semua; **ubah akun hanya Owner**. Tidak ada self-service perubahan akun.
3. **“Melihat penjualan milik sendiri”**: dipisah menjadi “melihat seluruh penjualan” (Owner) dan “melihat penjualan yang ia layani” (Kasir). Owner tidak memiliki konsep “penjualan milik sendiri”.
4. **“Melihat dan mengubah penerimaan, opname, dan pemusnahan”**: istilah yang benar adalah **mencatat** dan **melihat riwayat**. Perubahan stok tanpa catatan transaksi tidak diperbolehkan.
5. **“Buat dan penghapusan akun”**: gunakan **buat, ubah, nonaktifkan**. Tidak ada penghapusan permanen akun.
6. **“Lihat data master”**: Gudang ❌ untuk menu Data Master, tetapi boleh membaca data obat/PBF pada formulir penerimaan.
7. **“Lihat stok per batch”**: Kasir ❌ untuk halaman Cek Stok global. Kasir tetap melihat jumlah stok boleh dijual di halaman Kasir dan batch asal pada alur retur.

## 2.2 Kebutuhan Fungsional

| Kode | Kebutuhan | Penjelasan |
|---|---|---|
| FR-01 | Login | Pengguna masuk menggunakan username atau email dan password. Menu dan tindakan yang tersedia menyesuaikan role pengguna. |
| FR-02 | Manajemen pengguna | Owner dapat membuat, mengubah, mereset password, dan menonaktifkan akun pengguna serta menentukan role. |
| FR-03 | Pengelolaan data obat | Pengguna yang berwenang dapat menambah, mengubah, dan menonaktifkan data obat, meliputi kode, nama, kategori, satuan dasar, dan stok minimum. |
| FR-04 | Pengelolaan satuan dan konversi | Sistem menyimpan satuan jual setiap obat, nilai konversi ke satuan dasar, dan harga jual untuk masing-masing satuan yang ditentukan Owner. |
| FR-05 | Pengelolaan data PBF | Sistem menyimpan data PBF, meliputi nama, alamat, dan informasi kontak. |
| FR-06 | Penerimaan barang per batch | Sistem mencatat faktur PBF, identitas batch fisik, tanggal kedaluwarsa, jumlah penerimaan, tanggal penerimaan, dan harga beli setiap lapisan penerimaan. |
| FR-07 | Penjualan dengan FEFO otomatis | Kasir memilih obat, satuan, dan jumlah. Sistem menentukan stok dari batch yang memenuhi syarat penjualan dengan memprioritaskan tanggal kedaluwarsa terdekat. Jika stok harus diambil dari beberapa lapisan penerimaan, setiap alokasi dicatat secara terpisah. Sistem memvalidasi pembayaran, menghitung kembalian untuk pembayaran tunai, menyimpan transaksi yang berhasil, dan mencetak struk. |
| FR-08 | Validasi stok sebelum transaksi | Sistem menghitung ketersediaan stok yang memenuhi syarat penjualan dan memberi tahu kasir jika jumlahnya tidak mencukupi. Sistem melakukan pemeriksaan ulang sebelum transaksi disimpan. |
| FR-09 | Pemblokiran penjualan obat | Sistem tidak mengizinkan penjualan batch yang sudah memasuki batas satu bulan sebelum kedaluwarsa atau berstatus diblokir. Stok tetap tercatat dan ditampilkan untuk ditindaklanjuti. Halaman Kasir hanya menampilkan obat yang masih memiliki stok boleh dijual. |
| FR-10 | Retur penjualan | Kasir dapat mencatat pengembalian obat konsumen berdasarkan transaksi dan alokasi batch asal. Retur tidak dibatasi jumlah hari, tetapi jumlah kumulatif retur tidak boleh melebihi jumlah yang dibeli. Sistem mencatat alasan, jenis pengembalian, kondisi obat, status kelayakan, dan nilai refund berdasarkan harga jual historis. |
| FR-11 | Stock opname | Petugas Gudang atau Owner memasukkan hasil hitung fisik per batch fisik. Sistem membandingkan jumlah fisik dengan stok menurut sistem, mencatat selisih, dan menyimpan detail penyesuaian pada lapisan penerimaan yang terdampak. Catatan pemeriksaan bersifat opsional. |
| FR-12 | Laporan stok per batch | Sistem menampilkan stok setiap batch fisik beserta tanggal kedaluwarsa, status blokir, dan rincian lapisan penerimaan yang memuat jumlah tersisa serta harga beli. |
| FR-13 | Laporan obat mendekati kedaluwarsa | Sistem menampilkan batch yang mendekati atau sudah memasuki batas tidak boleh dijual serta batch yang sudah kedaluwarsa. |
| FR-14 | Laporan laba kotor per transaksi | Sistem menghitung laba kotor menggunakan selisih harga jual historis dan harga beli historis pada setiap alokasi stok yang benar-benar terjual, kemudian menyesuaikannya dengan laba dari barang yang diretur. |
| FR-15 | Dashboard | Sistem menampilkan ringkasan stok yang boleh dijual, peringatan stok minimum, obat mendekati kedaluwarsa, batch diblokir, hasil stock opname terakhir, laba kotor, dan kerugian. |
| FR-16 | Penelusuran dan pemblokiran batch | Pengguna dapat mencari nomor batch dan melihat penerimaan, stok tersisa, penjualan, dan retur yang terkait. Batch yang ditarik atau bermasalah dapat diblokir agar seluruh lapisan penerimaannya tidak digunakan dalam penjualan. |
| FR-17 | Tindak lanjut obat kedaluwarsa atau batch bermasalah | Petugas Gudang mencatat pemusnahan atau pengembalian stok ke PBF berdasarkan batch fisik dan lapisan penerimaan. Sistem membatasi jumlah tindak lanjut, mencatat petugas, alasan, tanggal, kompensasi jika ada, dan nilai kerugian. |
| FR-18 | Laporan kerugian obat | Sistem menampilkan kerugian akibat pemusnahan, pengembalian stok ke PBF, dan retur konsumen yang tidak layak jual, berdasarkan biaya perolehan historis serta kompensasi PBF jika ada. |

**Gambar 2.2 Diagram Fungsional Pada Proyek Aplikasi Sistem Stok Apotek Berbasis Batch**

## 2.3 Aturan Bisnis

1. **FEFO.** Pengeluaran stok memprioritaskan batch dengan tanggal kedaluwarsa paling dekat. Jika tanggal kedaluwarsanya sama, sistem memprioritaskan lapisan penerimaan yang lebih dahulu diterima.
2. **Batas penjualan.** Obat hanya dapat dijual jika tanggal kedaluwarsanya **lebih dari satu bulan** setelah tanggal transaksi dan batch tidak berstatus diblokir. Tanggal yang tepat satu bulan lagi tidak boleh dijual. Batch yang tidak memenuhi syarat dilewati dalam pemilihan FEFO. Transaksi hanya dapat diselesaikan jika jumlah stok yang memenuhi syarat mencukupi.
3. **Satuan dasar.** Seluruh jumlah stok disimpan dalam satuan dasar terkecil, misalnya tablet, kaplet, atau mililiter. Konversi satuan dibuat untuk masing-masing jenis obat agar perhitungan jumlah tetap akurat.
4. **Harga jual per satuan.** Owner menentukan harga jual untuk setiap satuan yang tersedia pada masing-masing obat. Harga jual per box, strip, tablet, botol, atau tube tidak harus proporsional.
5. **Harga historis.** Harga jual dan harga beli yang digunakan dalam transaksi disimpan sebagai snapshot. Perubahan harga jual pada data master tidak mengubah riwayat penjualan yang telah terjadi.
6. **Retur konsumen.** Retur tidak dibatasi jumlah hari sejak transaksi. Setiap retur wajib mengacu pada transaksi penjualan yang berhasil, dan jumlah kumulatif retur pada suatu alokasi penjualan **tidak boleh melebihi** jumlah yang dialokasikan pada transaksi asal. Retur sebagian dan retur penuh sama-sama diperbolehkan. Nilai refund menggunakan harga jual snapshot dari transaksi asal.
7. **Kelayakan obat retur.** Obat yang dikembalikan dicatat berdasarkan alokasi batch asal dan berstatus `MENUNGGU_PEMERIKSAAN`. Owner menetapkan `LAYAK_JUAL` atau `TIDAK_LAYAK_JUAL` satu kali. Hanya status `LAYAK_JUAL` yang menambahkan stok kembali ke lapisan penerimaan asal. Obat yang menunggu pemeriksaan atau tidak layak jual tidak dapat digunakan untuk memenuhi transaksi penjualan.
8. **Pengembalian ke PBF dan pemusnahan.** Pengembalian stok ke PBF atau pemusnahan mengacu pada batch fisik dan lapisan penerimaan yang terkait. Jumlah yang ditindaklanjuti tidak boleh melebihi sisa stok pada lapisan penerimaan tersebut. Nilai kerugian dihitung dari harga beli historis dikalikan jumlah yang ditindaklanjuti, dikurangi kompensasi PBF jika ada.
9. **Stock opname.** Petugas mencatat jumlah stok menurut sistem dan hasil hitung fisik per batch fisik. Selisih tidak boleh langsung menimpa angka stok, melainkan dicatat sebagai hasil opname dan ditindaklanjuti melalui penyesuaian yang dapat ditelusuri. Catatan pemeriksaan bersifat opsional, maksimal 1000 karakter, dan ditampilkan pada detail riwayat opname.
10. **Stok tidak negatif.** Setiap pengurangan stok harus memeriksa jumlah yang tersedia. Sistem tidak boleh mengizinkan stok negatif.
11. **Urutan penerimaan.** Dalam satu batch fisik dengan tanggal kedaluwarsa yang sama, stok dari lapisan penerimaan yang lebih dahulu diterima dikeluarkan terlebih dahulu.
12. **Validasi identitas batch.** Kombinasi obat dan nomor batch mengidentifikasi satu batch fisik. Jika nomor batch yang sama diterima kembali, sistem menggunakan identitas batch fisik yang sama dan memeriksa konsistensi tanggal kedaluwarsanya. Penerimaan baru tetap dicatat sebagai lapisan penerimaan terpisah agar harga beli dan faktur asal tidak tercampur. Melalui antarmuka penerimaan, nomor batch dipilih dari daftar batch yang sudah tercatat; pembuatan identitas batch baru dilakukan oleh layanan penerimaan ketika nomor batch belum ada.
13. **Laporan stok per batch.** Laporan dapat menampilkan total stok gabungan untuk satu batch fisik beserta rincian setiap lapisan penerimaan, harga beli, faktur asal, dan jumlah stok tersisa.
14. **Alokasi selisih stock opname.** Selisih dihitung dari jumlah fisik dikurangi jumlah menurut sistem pada satu batch fisik. Jika terdapat kekurangan, penyesuaian mengurangi lapisan penerimaan yang lebih dahulu diterima. Jika pengurangan melebihi stok pada lapisan tersebut, penyesuaian dilanjutkan ke lapisan berikutnya. Jika terdapat kelebihan, penyesuaian ditambahkan pada lapisan penerimaan paling akhir. Setiap lapisan yang disesuaikan dicatat sebagai detail opname sehingga total penyesuaian sama dengan selisih fisik.
15. **Laba kotor dan retur.** Laba kotor awal dihitung dari selisih harga jual snapshot dan harga beli snapshot dikalikan jumlah yang benar-benar terjual dari setiap lapisan penerimaan. Laba dari barang yang diretur mengurangi laba kotor transaksi. Jika barang retur tidak layak jual, biaya perolehannya dicatat secara terpisah pada laporan kerugian agar tidak terjadi penghitungan ganda.
16. **Pembulatan.** Harga per satuan dasar dapat disimpan dengan empat angka desimal. Total transaksi dibulatkan ke rupiah terdekat sesuai aturan sistem. Nilai pembayaran dan refund yang dicatat harus konsisten dengan nilai final pada struk atau catatan pengembalian dana.
17. **Validasi pembayaran.** Pembayaran tunai harus sama dengan atau lebih dari total transaksi. Kelebihan pembayaran menjadi kembalian yang ditampilkan pada layar dan struk. Pembayaran nontunai harus sama dengan total transaksi. Jika pembayaran tidak memenuhi ketentuan, sistem tidak menyimpan transaksi dan tidak mengurangi stok.
18. **Pemblokiran batch.** Batch yang ditarik atau dinyatakan bermasalah dapat ditandai sebagai diblokir. Pemblokiran berlaku untuk seluruh lapisan penerimaan dari batch fisik yang sama. Batch yang diblokir tetap tercatat untuk penelusuran, tetapi tidak dapat digunakan dalam penjualan. Penanganan stoknya dilakukan melalui proses tindak lanjut batch.
19. **Batch diblokir tidak menerima stok baru dan tidak boleh diopname.** Stok yang masih tersisa hanya dapat dikurangi melalui pemusnahan atau pengembalian ke PBF.
20. **Pemblokiran menyimpan jejak audit.** Alasan, waktu, dan pengguna yang memblokir disimpan di database. Tidak ada fitur membuka blokir.
21. **Stok minimum.** Jika jumlah stok yang memenuhi syarat penjualan sama dengan atau kurang dari stok minimum suatu obat, sistem menampilkan peringatan pada dashboard dan laporan stok.
22. **Tampilan kasir hanya berisi stok yang dapat dijual.** Obat yang seluruh batch-nya diblokir atau sudah memasuki batas satu bulan tidak ditampilkan di halaman Kasir. Label “Stok tidak cukup” hanya muncul ketika satuan yang dipilih melebihi stok yang benar-benar tersedia.
23. **Sesi dan keamanan.** Setiap akun hanya memiliki satu sesi aktif. Satu sesi berarti **satu token per akun, bukan satu tab**: semua tab pada browser yang sama memakai cookie yang sama, sehingga membuka beberapa tab tidak membuat sesi baru. Login dari browser atau perangkat lain menggantikan sesi lama. Reset password oleh Owner menghapus sesi lama. Route halaman dan endpoint memeriksa role di server, bukan hanya menyembunyikan menu di sidebar.

## 2.4 Kebutuhan Non-Fungsional

1. **Konkurensi.** Dua kasir yang memproses obat yang sama secara bersamaan tidak boleh menyebabkan stok negatif atau pengambilan stok ganda. Pemeriksaan dan pengurangan stok dilakukan dalam satu transaksi database dengan penguncian baris lapisan penerimaan yang digunakan dan validasi ulang ketersediaannya.
2. **Integritas data.** Relasi antar tabel dijaga dengan primary key, foreign key, dan batasan pada jumlah stok serta jumlah retur. Jumlah alokasi batch pada suatu rincian penjualan harus sama dengan jumlah yang dicatat dalam satuan dasar.
3. **Keamanan.** Password disimpan dalam bentuk hash bcrypt. Token sesi disimpan sebagai hash SHA-256 di database dan dikirim ke browser melalui cookie `HttpOnly`. Hak akses dibatasi berdasarkan tiga role, yaitu OWNER, KASIR, dan GUDANG.
4. **Keterlacakan.** Perubahan stok harus dapat ditelusuri melalui catatan penerimaan, penjualan, retur, stock opname, atau tindak lanjut batch, beserta pengguna dan waktu pencatatannya.
5. **Kemudahan penggunaan.** Antarmuka dirancang sederhana agar kasir dapat memproses transaksi dengan cepat, sedangkan penerimaan, stock opname, dan tindak lanjut stok dapat dilakukan tanpa mencampur fungsi antarmodul.
6. **Konsistensi tampilan.** Seluruh halaman memakai palet, tipografi, komponen tabel, tombol, dan status yang sama sehingga navigasi antar role tetap mudah dipahami.

---

# BAB III ALUR PROSES UTAMA

## 3.1 Penerimaan Barang

Proses penerimaan barang dimulai ketika Petugas Gudang menerima obat dari PBF beserta faktur. Sistem mencatat penerimaan berdasarkan identitas batch fisik dan lapisan penerimaan agar jumlah stok dan harga beli setiap pengiriman dapat ditelusuri. Tahapan penerimaan barang adalah sebagai berikut.

1. Petugas Gudang memilih PBF, memasukkan nomor faktur dan tanggal faktur, serta mencatat tanggal penerimaan barang.
2. Untuk setiap obat yang diterima, petugas memilih obat, satuan, jumlah, harga beli, serta nomor batch. Nomor batch dipilih dari daftar batch yang sudah tercatat untuk obat tersebut; tanggal kedaluwarsa terisi otomatis dan tidak dapat diubah dari formulir.
3. Sistem memeriksa apakah kombinasi obat dan nomor batch sudah tercatat pada tabel `batches`. Jika sudah, sistem menggunakan identitas batch fisik yang sama dan memeriksa konsistensi tanggal kedaluwarsanya. Jika belum, layanan penerimaan membuat identitas batch fisik baru. Melalui antarmuka, pembuatan batch baru tidak disediakan agar nomor batch dan tanggal kedaluwarsa konsisten dengan data yang sudah ada.
4. Batch yang berstatus `DIBLOKIR` ditolak dan tidak boleh menerima lapisan penerimaan baru.
5. Sistem menyimpan setiap penerimaan sebagai baris baru pada tabel `batch_receipts`, yang terhubung dengan faktur dan identitas batch fisik.
6. Jumlah penerimaan dikonversi ke satuan dasar. Sistem mencatat jumlah awal, sisa stok awal, harga beli per satuan dasar, dan tanggal penerimaan.
7. Setelah seluruh data valid, sistem menyimpan penerimaan dan menambah stok yang tersedia. Harga beli per satuan wajib lebih dari 0.
8. Nomor faktur yang sama untuk PBF yang sama ditolak agar tidak terjadi pencatatan ganda.

Satu identitas batch fisik dapat mempunyai beberapa lapisan penerimaan. Pemisahan ini memungkinkan sistem mengelola harga beli dan jumlah stok setiap penerimaan tanpa menggabungkan riwayat faktur yang berbeda. Halaman penerimaan menampilkan riwayat faktur beserta detail setiap lapisan dan tombol untuk membuka detail.

## 3.2 Penjualan

Proses penjualan dilakukan oleh Kasir melalui halaman kasir. Sistem menentukan stok yang dapat dijual menggunakan prinsip FEFO serta memeriksa ketersediaan stok sebelum transaksi diselesaikan. Tahapan penjualan adalah sebagai berikut.

1. Kasir mencari obat berdasarkan nama atau kode. Daftar hanya memuat obat yang memiliki minimal satu lapisan boleh dijual, sehingga obat yang seluruh batch-nya diblokir atau mendekati kedaluwarsa tidak muncul.
2. Kasir memilih obat, satuan, dan jumlah yang dibeli konsumen.
3. Sistem mengonversi jumlah ke satuan dasar dan memeriksa ketersediaan stok yang memenuhi syarat penjualan. Batch yang diblokir atau sudah memasuki batas satu bulan sebelum kedaluwarsa tidak dapat digunakan.
4. Jika stok yang boleh dijual tidak mencukupi, sistem menampilkan peringatan dan transaksi tidak dapat diselesaikan.
5. Sistem menentukan pengambilan stok menggunakan FEFO dan menampilkan total harga sesuai satuan yang dipilih. Jika satu rincian penjualan menggunakan beberapa lapisan penerimaan, sistem menyimpan setiap alokasi secara terpisah.
6. Kasir memilih metode pembayaran dan memasukkan jumlah bayar. Sistem memeriksa ketentuan pembayaran. Jika pembayaran tidak memenuhi ketentuan, transaksi ditolak tanpa menyimpan penjualan atau mengurangi stok.
7. Jika pembayaran valid, sistem menyimpan transaksi penjualan beserta rincian barang, alokasi stok, dan snapshot harga yang digunakan. Pengurangan stok dilakukan dalam transaksi database yang sama dengan penguncian dan validasi ulang stok agar tidak terjadi pengambilan ganda oleh dua kasir.
8. Setelah transaksi berhasil disimpan, sistem menampilkan kembalian jika diperlukan dan menampilkan struk. Struk dapat dibuka kembali melalui halaman `/struk-penjualan?id=...`.

Sistem tidak menyimpan kolom kembalian secara terpisah karena nilainya dihitung dari jumlah bayar dikurangi total transaksi. Jika transaksi gagal divalidasi, seluruh perubahan data yang belum diselesaikan dibatalkan.

## 3.3 Retur

Retur penjualan digunakan untuk mencatat pengembalian obat dari konsumen. Proses ini harus merujuk pada transaksi penjualan yang berhasil agar jumlah, harga jual, dan batch asal dapat ditelusuri. Tahapan retur penjualan adalah sebagai berikut.

1. Kasir mencari transaksi penjualan yang telah berhasil menggunakan nomor transaksi atau ID penjualan.
2. Kasir memilih rincian obat beserta alokasi batch yang dikembalikan, lalu memasukkan jumlah pengembalian, jenis pengembalian, alasan, dan kondisi obat.
3. Sistem tidak membatasi retur berdasarkan jumlah hari. Sistem memastikan transaksi asal tersedia dan jumlah kumulatif retur tidak melebihi jumlah yang dibeli pada alokasi terkait. Retur sebagian dan retur penuh sama-sama diperbolehkan.
4. Sistem menghitung nilai refund berdasarkan harga jual snapshot transaksi asal.
5. Retur disimpan pada tabel `returns` dengan status `MENUNGGU_PEMERIKSAAN`. Stok **belum** ditambahkan pada tahap ini.
6. Owner memeriksa kondisi fisik obat dan menetapkan kelayakan satu kali:
   - `LAYAK_JUAL`: jumlah retur ditambahkan kembali ke lapisan penerimaan asal dan boleh dijual kembali selama batch tidak diblokir dan belum memasuki batas kedaluwarsa.
   - `TIDAK_LAYAK_JUAL`: stok tidak ditambahkan; biaya perolehan dicatat sebagai kerugian.
7. Sistem menyimpan riwayat retur beserta pengguna, waktu, jumlah, nilai refund, alasan, status kelayakan, dan nomor retur.

Jenis pengembalian yang tersedia pada formulir retur konsumen adalah:

1. Salah membeli atau perubahan resep.
2. Obat rusak atau dugaan masalah mutu.
3. Kesalahan penyerahan oleh apotek.
4. Pengembalian akibat penarikan resmi.

Jenis pengembalian tersebut digunakan untuk mengelompokkan alasan retur dari konsumen. Pengembalian stok dari apotek kepada PBF dan pemusnahan obat dicatat melalui proses tindak lanjut batch, bukan sebagai retur konsumen. Tombol penetapan kelayakan hanya muncul untuk Owner; Kasir hanya melihat status “Menunggu Pemeriksaan”.

## 3.4 Stock Opname Akhir Bulan

Stock opname dilakukan untuk membandingkan jumlah stok menurut sistem dengan jumlah fisik yang ditemukan. Pencatatan dilakukan berdasarkan identitas batch fisik agar hasil penghitungan dapat dibandingkan dengan total stok dari seluruh lapisan penerimaan yang terkait. Tahapan stock opname adalah sebagai berikut.

1. Petugas Gudang melakukan penghitungan fisik berdasarkan identitas batch fisik, yaitu obat, nomor batch, dan tanggal kedaluwarsa.
2. Petugas memilih obat dan batch, lalu memasukkan hasil hitung fisik. Sistem menghitung jumlah stok menurut sistem dengan menjumlahkan seluruh sisa stok dari lapisan penerimaan yang terhubung dengan batch fisik tersebut.
3. Sistem menampilkan pratinjau selisih dan alokasi penyesuaian sebelum data disimpan.
4. Petugas dapat mengisi catatan pemeriksaan. Catatan bersifat opsional dan tidak menjadi syarat penyimpanan.
5. Sistem menyimpan jumlah stok menurut sistem dan jumlah fisik yang ditemukan. Selisih dihitung dari jumlah fisik dikurangi jumlah menurut sistem.
6. Jika terdapat selisih, sistem mengalokasikan penyesuaian ke lapisan penerimaan berdasarkan aturan bisnis. Setiap lapisan yang disesuaikan dicatat pada tabel `stock_opname_details`.
7. Sistem memperbarui stok sesuai penyesuaian dan menyimpan riwayat opname. Jumlah fisik hasil penghitungan tetap dapat ditelusuri, sedangkan perubahan stok setiap lapisan penerimaan tercatat secara terpisah.
8. Batch yang berstatus `DIBLOKIR` tidak boleh diopname.

Jika terdapat kekurangan stok, penyesuaian dialokasikan terlebih dahulu ke lapisan penerimaan yang lebih dahulu diterima. Jika terdapat kelebihan stok, penyesuaian dialokasikan ke lapisan penerimaan yang paling akhir diterima. Kebijakan ini digunakan untuk tujuan pencatatan stok dan biaya, bukan untuk menyatakan bahwa petugas mengetahui secara fisik lapisan penerimaan asal setiap barang yang dihitung.

## 3.5 Penelusuran dan Pemblokiran Batch

Proses penelusuran dan pemblokiran batch digunakan untuk mengetahui keberadaan stok serta riwayat pergerakan obat yang mempunyai nomor batch tertentu. Fungsi ini juga mendukung penanganan ketika terdapat batch yang ditarik atau dinyatakan bermasalah. Tahapan penelusuran dan pemblokiran batch adalah sebagai berikut.

1. Pengguna membuka halaman Cek Stok dan mencari obat, kode obat, atau nomor batch.
2. Sistem menampilkan identitas batch fisik, tanggal kedaluwarsa, status blokir, seluruh lapisan penerimaan yang terkait, stok tersisa, serta status jual yang dihitung dari tanggal.
3. Jika terdapat penarikan resmi atau masalah yang mengharuskan penghentian penjualan, pengguna yang berwenang menandai batch sebagai diblokir dan mencatat alasan.
4. Sistem menyimpan alasan, waktu, dan pengguna yang memblokir, lalu mencegah seluruh lapisan penerimaan dari batch fisik tersebut digunakan dalam penjualan.
5. Stok dan riwayat batch tetap ditampilkan untuk keperluan tindak lanjut.
6. Stok dari batch tersebut kemudian dapat ditangani melalui proses pemusnahan atau pengembalian ke PBF sesuai keputusan yang dicatat.

Pemblokiran tidak menghapus catatan stok. Status tersebut hanya mencegah batch digunakan dalam penjualan sehingga persediaan yang masih tersisa tetap dapat ditelusuri. Pemblokiran batch juga tersedia dari halaman Kedaluwarsa & Blokir.

## 3.6 Tindak Lanjut Obat Kedaluwarsa atau Batch Bermasalah

Proses tindak lanjut digunakan untuk mencatat penanganan stok yang tidak boleh dijual, termasuk obat kedaluwarsa, obat rusak, atau batch yang diblokir karena penarikan. Tahapan tindak lanjut adalah sebagai berikut.

1. Petugas Gudang membuka daftar obat mendekati kedaluwarsa, obat yang tidak boleh dijual, atau batch yang diblokir.
2. Petugas memilih batch fisik dan lapisan penerimaan yang akan ditindaklanjuti.
3. Petugas memilih jenis tindakan, yaitu pemusnahan atau pengembalian stok ke PBF, kemudian mencatat alasan, jumlah, sumber tindak lanjut, dan nilai kompensasi jika ada.
4. Sistem memastikan jumlah yang ditindaklanjuti tidak melebihi sisa stok pada lapisan penerimaan yang dipilih.
5. Tindak lanjut dengan alasan `RUSAK` atau `PENARIKAN` hanya boleh dilakukan setelah batch berstatus `DIBLOKIR`. Tindak lanjut dengan alasan `KEDALUWARSA` boleh dilakukan langsung pada batch yang belum diblokir.
6. Sistem menyimpan tindakan pada tabel `batch_disposals`, mengurangi stok yang ditindaklanjuti, dan menghitung nilai kerugian berdasarkan harga beli historis serta kompensasi yang diterima jika ada.
7. Setiap tindak lanjut dapat ditelusuri melalui batch fisik, lapisan penerimaan, pengguna yang mencatat, tanggal, jenis tindakan, dan jumlah yang dikeluarkan.

---

# BAB IV RANCANGAN TAMPILAN

## 4.1 Halaman Awal

Halaman awal aplikasi terdiri atas dua bagian.

1. **Halaman login.** Menampilkan kolom username atau email, password, dan tombol masuk. Pengguna yang berhasil login akan diarahkan ke halaman utama sesuai role: Owner ke `/dashboard`, Kasir ke `/kasir`, dan Gudang ke `/penerimaan`. Pesan kesalahan login dibuat umum agar tidak membocorkan apakah username atau password yang salah.
2. **Manajemen akun.** Pembuatan, perubahan, reset password, dan penonaktifan akun dilakukan melalui menu khusus Owner setelah login. Sistem tidak menyediakan pendaftaran akun secara publik.
3. **Halaman profil.** Setiap pengguna dapat membuka `/profil` untuk melihat nama, username, email, role, dan status akun. Halaman ini hanya menampilkan data; perubahan akun tetap dilakukan Owner.

## 4.2 Halaman Utama

Setelah login, pengguna masuk ke halaman utama yang menggunakan sidebar navigasi. Menu dan tindakan yang tersedia menyesuaikan role pengguna.

| Menu Sidebar | Owner | Kasir | Gudang | Isi |
|---|:---:|:---:|:---:|---|
| Dashboard | ✅ | ❌ | ❌ | Ringkasan stok yang boleh dijual, peringatan stok minimum, obat mendekati kedaluwarsa, batch diblokir, hasil stock opname terakhir, laba kotor, dan kerugian. |
| Kasir | ✅ | ✅ | ❌ | Pencarian obat, pemilihan satuan dan jumlah, keranjang, validasi stok, total transaksi, metode pembayaran, jumlah bayar, kembalian otomatis, dan struk. |
| Cek Stok & Batch | ✅ | ❌ | ✅ | Stok total per batch fisik, rincian lapisan penerimaan, nomor batch, tanggal kedaluwarsa, status blokir, dan status jual. |
| Penerimaan Barang | ✅ | ❌ | ✅ | Formulir faktur PBF, pemilihan batch yang sudah ada, serta pencatatan setiap lapisan penerimaan dan riwayat faktur. |
| Retur Konsumen | ✅ | ✅ | ❌ | Pencarian transaksi penjualan asal, pemilihan alokasi batch, jenis pengembalian, jumlah, alasan, kondisi obat, status kelayakan, dan nilai refund. |
| Stock Opname | ✅ | ❌ | ✅ | Input jumlah fisik per batch, perbandingan dengan stok sistem, pratinjau selisih, alokasi penyesuaian, dan riwayat opname. |
| Kedaluwarsa & Blokir | ✅ | ❌ | ✅ | Daftar batch yang tidak boleh dijual, pemblokiran batch, pencatatan pemusnahan atau pengembalian stok ke PBF, dan riwayat tindak lanjut. |
| Laporan | ✅ | ❌ | ❌ | Laporan stok per batch, daftar obat mendekati kedaluwarsa, laba kotor per transaksi, dan laporan kerugian. |
| Data Master | ✅ | ❌ | ❌ | Data obat, satuan, konversi, harga jual, dan PBF. |
| Manajemen Pengguna | ✅ | ❌ | ❌ | Pembuatan, perubahan, reset password, penonaktifan akun, dan pengaturan role; hanya untuk Owner. |

### 4.2.1 Akses Halaman per Role

| Halaman / URL | Owner | Kasir | Gudang |
|---|:---:|:---:|:---:|
| `/dashboard` | ✅ | ❌ | ❌ |
| `/kasir` | ✅ | ✅ | ❌ |
| `/penerimaan` | ✅ | ❌ | ✅ |
| `/cek-stok` | ✅ | ❌ | ✅ |
| `/retur` | ✅ | ✅ | ❌ |
| `/stock-opname` | ✅ | ❌ | ✅ |
| `/kedaluwarsa` | ✅ | ❌ | ✅ |
| `/laporan` | ✅ | ❌ | ❌ |
| `/data-master` | ✅ | ❌ | ❌ |
| `/manajemen-pengguna` | ✅ | ❌ | ❌ |
| `/profil` | ✅ | ✅ | ✅ |
| `/struk-penjualan?id=...` | ✅ | ✅ | ❌ |

Menu sidebar hanya menyembunyikan tautan. Pemeriksaan sebenarnya dilakukan di server melalui middleware `RequireLogin` dan `RequireRole`; pengguna yang membuka URL halaman role lain secara langsung akan menerima respons `403 Forbidden`.

Antarmuka kasir dirancang agar informasi stok dan total transaksi mudah dilihat saat pelayanan. Sementara itu, menu gudang difokuskan pada penerimaan, pengecekan persediaan, stock opname, dan tindak lanjut batch. Laporan stok membedakan stok yang masih tersedia untuk penjualan dengan stok yang tidak boleh dijual karena kedaluwarsa, pemblokiran, atau status pemeriksaan retur.

## 4.3 Sketsa UI

Rancangan tampilan utama terdiri atas halaman-halaman berikut.

1. **Login.** Kartu login di tengah layar dengan logo apotek, kolom username/email, kolom password, tombol masuk, dan pesan kesalahan yang tidak membocorkan detail kredensial.
2. **Dashboard Owner.** Enam kartu KPI (stok boleh dijual, stok minimum, batch mendekati kedaluwarsa, batch diblokir, laba kotor bulan ini, kerugian bulan ini), grafik penjualan dan laba kotor tujuh hari terakhir, komposisi stok, daftar peringatan, batch mendekati kedaluwarsa, aktivitas terbaru, dan opname terakhir.
3. **Kasir.** Panel pencarian obat di kiri dan keranjang di kanan. Tabel obat memuat kode, nama, satuan, harga, stok dapat dijual, jumlah, dan tombol tambah. Keranjang memuat item, satuan, qty, harga, subtotal, total tagihan, metode pembayaran, jumlah bayar, kembalian, dan tombol proses serta cetak struk.
4. **Penerimaan Barang.** Formulir header faktur (PBF, nomor faktur, tanggal faktur, tanggal terima), tabel baris obat (obat, satuan, batch, ED, qty, harga beli, subtotal), total faktur, dan riwayat penerimaan.
5. **Cek Stok & Batch.** Ringkasan jumlah batch per status, filter pencarian dan status, tabel batch, serta dialog detail berisi lapisan penerimaan dan status jual.
6. **Retur Konsumen.** Pencarian transaksi asal, ringkasan transaksi terverifikasi, tabel alokasi batch yang dapat diretur, input qty dalam satuan dasar, ringkasan refund, formulir jenis pengembalian, kondisi obat, dan alasan, serta riwayat retur dengan tombol kelayakan untuk Owner.
7. **Stock Opname.** Formulir tanggal, obat, batch, qty sistem, qty fisik, catatan, pratinjau selisih dan alokasi lapisan, serta riwayat opname dan dialog detail.
8. **Kedaluwarsa & Blokir.** Ringkasan batch mendekati ED, kedaluwarsa, dan diblokir; filter dan tabel batch bermasalah; dialog blokir; dialog tindak lanjut pemusnahan/retur PBF; serta riwayat tindak lanjut.
9. **Laporan.** Empat tab: Stok per Batch, Obat Mendekati Kedaluwarsa, Laba Kotor per Transaksi, dan Laporan Kerugian. Setiap tab memiliki filter, tabel, paginasi, dan tombol ekspor CSV.
10. **Data Master.** Tiga tab: Obat, Satuan & Harga, dan PBF, masing-masing dengan pencarian, tabel, dialog tambah/ubah, dan tombol aktif/nonaktif.
11. **Manajemen Pengguna.** Daftar akun, filter role, dialog tambah/ubah, reset password, dan tombol aktif/nonaktif.
12. **Profil.** Kartu identitas pengguna yang sedang login tanpa sidebar, berisi nama, username, email, role, dan status akun.
13. **Struk Penjualan.** Bukti transaksi yang dapat dicetak, memuat nomor transaksi, tanggal, kasir, metode pembayaran, rincian item, total, jumlah bayar, dan kembalian.

Gambar berikut merupakan tangkapan layar aplikasi pada 29 November 2026 menggunakan data demo.

![Gambar 4.1 Halaman Login](../public/01-login.png)

**Gambar 4.1 Halaman Login**

![Gambar 4.2 Dashboard Owner](../public/02-dashboard.png)

**Gambar 4.2 Dashboard Owner**

![Gambar 4.3 Halaman Kasir](../public/03-kasir.png)

**Gambar 4.3 Halaman Kasir**

![Gambar 4.4 Halaman Penerimaan Barang](../public/04-penerimaan.png)

**Gambar 4.4 Halaman Penerimaan Barang**

![Gambar 4.5 Halaman Cek Stok & Batch](../public/05-cek-stok.png)

**Gambar 4.5 Halaman Cek Stok & Batch**

![Gambar 4.6 Halaman Retur Konsumen](../public/06-retur.png)

**Gambar 4.6 Halaman Retur Konsumen**

![Gambar 4.7 Halaman Stock Opname](../public/07-stock-opname.png)

**Gambar 4.7 Halaman Stock Opname**

![Gambar 4.8 Halaman Kedaluwarsa & Blokir](../public/08-kedaluwarsa.png)

**Gambar 4.8 Halaman Kedaluwarsa & Blokir**

![Gambar 4.9 Laporan Stok per Batch](../public/09-laporan-stok.png)

**Gambar 4.9 Laporan Stok per Batch**

![Gambar 4.10 Laporan Obat Mendekati Kedaluwarsa](../public/10-laporan-kedaluwarsa.png)

**Gambar 4.10 Laporan Obat Mendekati Kedaluwarsa**

![Gambar 4.11 Laporan Laba Kotor per Transaksi](../public/11-laporan-laba.png)

**Gambar 4.11 Laporan Laba Kotor per Transaksi**

![Gambar 4.12 Laporan Kerugian](../public/12-laporan-kerugian.png)

**Gambar 4.12 Laporan Kerugian**

![Gambar 4.13 Halaman Data Master](../public/13-data-master.png)

**Gambar 4.13 Halaman Data Master**

![Gambar 4.14 Halaman Manajemen Pengguna](../public/14-manajemen-pengguna.png)

**Gambar 4.14 Halaman Manajemen Pengguna**

![Gambar 4.15 Halaman Profil](../public/15-profil.png)

**Gambar 4.15 Halaman Profil**

![Gambar 4.16 Halaman Struk Penjualan](../public/16-struk.png)

**Gambar 4.16 Halaman Struk Penjualan**

---

# BAB V RANCANGAN BASIS DATA

## 5.1 Daftar Tabel

Basis data terdiri atas **15 tabel** yang mendukung pengelolaan obat, penerimaan batch, penjualan, retur, stock opname, tindak lanjut stok, dan sesi login. Struktur tabel dirancang untuk memisahkan identitas batch fisik dari setiap penerimaan, serta memisahkan rincian barang yang dibeli konsumen dari alokasi stok yang benar-benar dikeluarkan. Nilai turunan seperti kembalian dan selisih stock opname dihitung melalui sistem, sedangkan snapshot harga dan riwayat perubahan yang diperlukan untuk penelusuran tetap disimpan.

Selain 15 tabel domain tersebut, aplikasi memiliki dua tabel teknis, yaitu `schema_migrations` untuk mencatat migration yang sudah dijalankan dan `seed_runs` untuk mencatat seed yang sudah dijalankan. Kedua tabel teknis tidak termasuk model data apotek dan tidak ditampilkan pada antarmuka.

### a. users

Tabel `users` menyimpan akun pengguna dan role yang menentukan hak aksesnya.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas pengguna |
| `nama` | Nama pengguna |
| `username` (unik) | Nama untuk login |
| `email` (unik) | Email untuk login dan kontak |
| `password_hash` | Password dalam bentuk hash bcrypt |
| `role` | `OWNER`, `KASIR`, atau `GUDANG` |
| `is_active` | Status aktif akun |
| `created_at` | Waktu akun dibuat |

Akun yang tidak lagi digunakan dinonaktifkan melalui `is_active` agar riwayat transaksi yang merujuk pada akun tersebut tetap utuh. Login dapat memakai `username` atau `email`. Perubahan password oleh Owner menghapus sesi lama pengguna tersebut.

### b. sessions

Tabel `sessions` menyimpan sesi login di sisi server.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas sesi |
| `user_id` (FK, unik) | Pengguna pemilik sesi |
| `token_hash` (unik) | Hash SHA-256 dari token sesi |
| `created_at` | Waktu sesi dibuat |
| `last_activity_at` | Waktu aktivitas terakhir |
| `expires_at` | Batas waktu sesi |

Token asli hanya dikirim ke browser melalui cookie `HttpOnly`; database menyimpan hash-nya. Satu akun hanya boleh memiliki satu sesi aktif. Satu sesi berarti satu token per akun, bukan satu tab: seluruh tab pada browser yang sama berbagi cookie yang sama. Sesi berakhir setelah 8 jam atau setelah 30 menit tanpa aktivitas. Tabel ini juga memastikan sesi lama langsung tidak berlaku setelah password direset atau akun dinonaktifkan.

### c. suppliers

Tabel `suppliers` menyimpan informasi PBF yang memasok obat ke apotek.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas PBF |
| `nama_pbf` | Nama PBF |
| `alamat` | Alamat PBF |
| `kontak` | Nomor telepon atau informasi kontak |

Satu PBF dapat memiliki banyak faktur penerimaan yang tercatat pada tabel `purchases`.

### d. medicines

Tabel `medicines` menyimpan data master obat. Stok tidak disimpan langsung pada tabel ini karena persediaan dicatat berdasarkan batch fisik dan lapisan penerimaan.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas obat |
| `kode` (unik) | Kode obat |
| `nama` | Nama obat |
| `kategori` | Kategori obat |
| `satuan_dasar` | Satuan dasar terkecil, misalnya tablet, kaplet, atau mililiter |
| `stok_minimum` | Batas stok untuk peringatan |
| `is_active` | Status obat aktif atau tidak |

Stok total suatu obat diperoleh dengan menjumlahkan sisa stok dari seluruh lapisan penerimaan terkait. Stok yang boleh dijual dihitung secara terpisah dengan mengecualikan batch yang diblokir, batch yang sudah memasuki batas tidak boleh dijual, dan saldo yang belum layak jual.

### e. medicine_units

Tabel `medicine_units` menyimpan satuan jual, nilai konversi ke satuan dasar, dan harga jual setiap satuan.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas satuan |
| `medicine_id` (FK) | Obat terkait |
| `nama_satuan` | Box, strip, tablet, botol, tube, atau satuan lain yang sesuai |
| `isi_per_satuan_dasar` | Jumlah satuan dasar dalam satu satuan jual |
| `harga_jual` | Harga jual untuk satu satuan |
| `is_active` | Status satuan aktif atau tidak |

Kombinasi `medicine_id` dan `nama_satuan` harus unik. Setiap jenis obat dapat mempunyai konversi yang berbeda. Contohnya, jika satu box paracetamol berisi 10 strip dan satu strip berisi 10 tablet, nilai konversi satu box adalah 100 tablet dan satu strip adalah 10 tablet.

Harga jual ditentukan secara terpisah untuk setiap satuan. Harga satu box tidak harus sama dengan jumlah harga sepuluh strip atau seratus tablet. Data harga yang sudah digunakan dalam transaksi disimpan sebagai snapshot agar perubahan harga pada tabel ini tidak mengubah penjualan lama.

### f. purchases

Tabel `purchases` menyimpan header penerimaan barang dari PBF berdasarkan faktur.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas penerimaan atau faktur |
| `supplier_id` (FK) | PBF pemasok |
| `user_id` (FK) | Petugas yang mencatat |
| `no_faktur` | Nomor faktur PBF |
| `tgl_faktur` | Tanggal faktur |
| `total` | Total nilai faktur sesuai dokumen PBF |

Kombinasi `supplier_id` dan `no_faktur` unik. Satu faktur dapat memuat beberapa jenis obat atau beberapa lapisan penerimaan. Rincian stok dan harga beli setiap penerimaan disimpan pada tabel `batch_receipts`, sedangkan `purchases` menyimpan informasi umum faktur.

### g. batches

Tabel `batches` menyimpan identitas batch fisik dari produsen. Satu baris mewakili satu identitas batch obat, bukan satu penerimaan barang.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas batch fisik |
| `medicine_id` (FK) | Obat terkait |
| `no_batch` | Nomor batch pada kemasan |
| `tgl_kadaluarsa` | Tanggal kedaluwarsa |
| `status_batch` | `AKTIF` atau `DIBLOKIR` |
| `alasan_blokir` | Alasan pemblokiran, dapat kosong jika tidak diblokir |
| `tanggal_blokir` | Waktu pemblokiran, dapat kosong jika tidak diblokir |
| `diblokir_oleh` (FK) | Pengguna yang memblokir, dapat kosong |

Kombinasi `medicine_id` dan `no_batch` dibuat unik. Jika obat dengan nomor batch yang sama diterima kembali, sistem menggunakan identitas batch fisik yang sudah tercatat, dengan syarat tanggal kedaluwarsanya konsisten.

Kolom `status_batch` digunakan untuk menandai batch yang tidak boleh dijual akibat penarikan atau masalah mutu. Status kedaluwarsa atau mendekati kedaluwarsa ditentukan berdasarkan tanggal dan aturan penjualan, sehingga tidak disimpan sebagai status permanen pada tabel ini.

Jika satu batch fisik diblokir, seluruh lapisan penerimaan yang merujuk pada batch tersebut tidak dapat digunakan dalam penjualan. Stok dan riwayatnya tetap disimpan untuk penelusuran dan tindak lanjut. Batch yang diblokir tidak boleh menerima lapisan penerimaan baru dan tidak boleh diopname.

### h. batch_receipts

Tabel `batch_receipts` menyimpan setiap lapisan penerimaan barang untuk suatu batch fisik. Satu batch fisik dapat mempunyai beberapa baris penerimaan karena barang diterima melalui faktur berbeda atau dengan harga beli berbeda.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas lapisan penerimaan |
| `batch_id` (FK) | Identitas batch fisik |
| `purchase_id` (FK) | Faktur penerimaan terkait |
| `qty_diterima` | Jumlah awal yang diterima dalam satuan dasar |
| `qty_sisa` | Sisa stok pada lapisan penerimaan dalam satuan dasar |
| `harga_beli_per_dasar` | Harga beli per satuan dasar pada penerimaan tersebut |
| `tanggal_terima` | Tanggal penerimaan fisik, digunakan untuk urutan kedua FEFO |

Kolom `qty_diterima` menyimpan jumlah awal yang diterima, sedangkan `qty_sisa` menunjukkan saldo stok pada lapisan penerimaan setelah memperhitungkan penjualan, retur layak jual, penyesuaian stock opname, dan tindak lanjut batch.

`qty_sisa` tidak boleh negatif. Nilainya dapat berbeda dari `qty_diterima` karena pergerakan stok yang terjadi setelah penerimaan. Setiap perubahan harus memiliki catatan transaksi yang terkait.

Jika nomor batch fisik yang sama diterima dengan harga beli berbeda, sistem tetap mencatatnya dalam baris `batch_receipts` yang berbeda. Dengan demikian, biaya perolehan setiap lapisan penerimaan tidak tercampur.

### i. sales

Tabel `sales` menyimpan header transaksi penjualan yang berhasil diproses.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas penjualan |
| `user_id` (FK) | Kasir yang melayani |
| `tanggal` | Waktu transaksi |
| `total` | Total transaksi setelah pembulatan |
| `metode_bayar` | `TUNAI` atau `NONTUNAI` |
| `jumlah_bayar` | Jumlah uang yang dibayarkan pembeli |

Kolom kembalian tidak diperlukan karena nilainya dihitung dari `jumlah_bayar - total`. Kolom pembatalan transaksi juga tidak disediakan karena fitur pembatalan tidak termasuk lingkup aplikasi.

Transaksi hanya disimpan setelah pemeriksaan stok dan pembayaran berhasil. Karena itu, keberadaan transaksi pada tabel `sales` menjadi rujukan untuk memproses retur konsumen.

### j. sale_items

Tabel `sale_items` menyimpan rincian barang yang dibeli konsumen. Tabel ini memisahkan jumlah pembelian dari alokasi stok agar jumlah penjualan tidak tergandakan ketika stok berasal dari beberapa lapisan penerimaan.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas rincian penjualan |
| `sale_id` (FK) | Header transaksi |
| `unit_id` (FK) | Satuan jual yang dipilih |
| `qty_input` | Jumlah yang diminta pembeli sesuai satuan pilihan |
| `qty_dasar` | Jumlah yang dikonversi ke satuan dasar |
| `harga_jual_snapshot` | Harga jual efektif per satuan dasar pada transaksi tersebut |

Contohnya, ketika pembeli membeli satu box berisi 100 tablet, sistem menyimpan `qty_input` sebesar 1 box dan `qty_dasar` sebesar 100 tablet. Jika stok diambil dari dua lapisan penerimaan, data pembelian tersebut tetap dicatat satu kali pada `sale_items`.

Harga jual efektif per satuan dasar disimpan sebagai snapshot agar perubahan harga pada data master tidak memengaruhi transaksi yang sudah terjadi.

### k. sale_item_batches

Tabel `sale_item_batches` menyimpan alokasi stok dari setiap lapisan penerimaan yang digunakan untuk memenuhi suatu rincian penjualan.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas alokasi |
| `sale_item_id` (FK) | Rincian penjualan terkait |
| `batch_receipt_id` (FK) | Lapisan penerimaan yang dikeluarkan |
| `qty_dasar` | Jumlah satuan dasar yang diambil dari lapisan penerimaan tersebut |
| `harga_beli_snapshot` | Harga beli per satuan dasar saat stok digunakan |

Jika suatu rincian penjualan mengambil stok dari dua lapisan penerimaan, tabel ini memiliki dua baris untuk satu `sale_item`. Jumlah seluruh alokasi harus sama dengan `qty_dasar` pada rincian penjualan terkait.

Tabel ini menjadi dasar penelusuran batch dan perhitungan laba kotor. Harga beli snapshot merekam biaya perolehan yang digunakan pada transaksi, sehingga perubahan harga beli master atau lapisan penerimaan tidak mengubah perhitungan transaksi lama.

### l. returns

Tabel `returns` mencatat pengembalian obat dari konsumen. Setiap retur merujuk pada alokasi batch dalam transaksi penjualan asal.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas retur |
| `sale_item_batch_id` (FK) | Alokasi batch pada penjualan asal |
| `user_id` (FK) | Pengguna yang mencatat retur |
| `jenis_pengembalian` | Jenis pengembalian dari konsumen |
| `qty_dasar` | Jumlah yang dikembalikan dalam satuan dasar |
| `alasan` | Keterangan pengembalian |
| `kondisi_obat` | Kondisi fisik saat diterima |
| `status_kelayakan` | `MENUNGGU_PEMERIKSAAN`, `LAYAK_JUAL`, atau `TIDAK_LAYAK_JUAL` |
| `nilai_refund` | Nilai pengembalian dana berdasarkan harga jual transaksi asal |
| `tanggal` | Waktu retur dicatat |

Jenis pengembalian dapat berupa salah membeli atau perubahan resep, obat rusak atau dugaan masalah mutu, kesalahan penyerahan, dan pengembalian akibat penarikan resmi.

Pemeriksaan kelayakan dilakukan terhadap obat yang dikembalikan. Retur baru selalu disimpan dengan status `MENUNGGU_PEMERIKSAAN`; status dari klien diabaikan. Obat dengan status menunggu pemeriksaan atau tidak layak jual tidak menambah stok yang boleh dijual. Jika obat dinyatakan layak jual, jumlahnya ditambahkan kembali ke lapisan penerimaan asal melalui proses yang tercatat.

Jumlah kumulatif retur pada suatu alokasi penjualan tidak boleh melebihi jumlah alokasi tersebut. Aturan ini mencegah konsumen mengembalikan barang melebihi jumlah yang tercatat pada transaksi asal. Status kelayakan hanya boleh ditetapkan satu kali.

### m. stock_opnames

Tabel `stock_opnames` menyimpan hasil hitung fisik dan pembanding stok sistem untuk setiap batch fisik.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas opname |
| `batch_id` (FK) | Batch fisik yang dihitung |
| `user_id` (FK) | Petugas yang melakukan opname |
| `qty_sistem` | Total stok menurut sistem saat opname |
| `qty_fisik` | Total hasil hitung fisik |
| `catatan` | Keterangan hasil opname, opsional |
| `tanggal` | Waktu opname |

Kolom selisih tidak wajib disimpan karena nilainya dapat dihitung menggunakan rumus:

```text
Selisih = qty_fisik - qty_sistem
```

Periode bulan juga dapat ditentukan dari kolom `tanggal`, sehingga tidak diperlukan kolom periode tersendiri apabila sistem hanya membutuhkan pengelompokan berdasarkan bulan.

### n. stock_opname_details

Tabel `stock_opname_details` mencatat alokasi penyesuaian stock opname pada setiap lapisan penerimaan yang terdampak.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas detail penyesuaian |
| `stock_opname_id` (FK) | Hasil opname yang menjadi dasar penyesuaian |
| `batch_receipt_id` (FK) | Lapisan penerimaan yang disesuaikan |
| `qty_penyesuaian` | Jumlah penambahan atau pengurangan stok |
| `qty_sisa_sebelum` | Sisa stok sebelum penyesuaian |
| `qty_sisa_sesudah` | Sisa stok setelah penyesuaian |

Satu hasil opname dapat memiliki beberapa baris detail penyesuaian jika selisih harus dialokasikan ke lebih dari satu lapisan penerimaan. Nilai `qty_penyesuaian` dapat positif atau negatif. Total seluruh penyesuaian harus sama dengan selisih hasil opname.

Pemisahan tersebut memungkinkan sistem menyimpan jumlah fisik yang benar-benar dihitung sekaligus mencatat bagaimana selisih dialokasikan ke lapisan penerimaan untuk kebutuhan pencatatan stok dan biaya.

### o. batch_disposals

Tabel `batch_disposals` mencatat tindak lanjut stok berupa pemusnahan atau pengembalian stok ke PBF.

| Atribut | Keterangan |
|---|---|
| `id` (PK) | Identitas tindak lanjut |
| `batch_receipt_id` (FK) | Lapisan penerimaan yang ditindaklanjuti |
| `user_id` (FK) | Petugas yang mencatat |
| `jenis` | `PEMUSNAHAN` atau `RETUR_PBF` |
| `sumber_tindak_lanjut` | `INTERNAL_APOTEK`, `BPOM`, atau `PRODUSEN_PBF` |
| `alasan` | `KEDALUWARSA`, `PENARIKAN`, `RUSAK`, atau alasan lain |
| `qty_dasar` | Jumlah yang dikeluarkan dalam satuan dasar |
| `nilai_kompensasi` | Nilai kompensasi dari PBF, jika ada |
| `catatan` | Keterangan tambahan |
| `tanggal` | Waktu tindak lanjut |

Setiap tindakan mengurangi stok pada lapisan penerimaan terkait. Jika satu batch fisik memiliki beberapa lapisan penerimaan, tindakan dapat dicatat dalam beberapa baris sesuai jumlah yang dikeluarkan dari setiap lapisan.

Tabel ini berbeda dari `returns` karena digunakan untuk tindak lanjut stok oleh apotek, bukan pengembalian obat dari konsumen. Nilai kerugian dihitung berdasarkan harga beli historis dikalikan jumlah yang ditindaklanjuti, kemudian dikurangi nilai kompensasi yang diterima jika ada.

## 5.2 Relasi Antar Tabel

Relasi antartabel menunjukkan keterkaitan antara data master, penerimaan, transaksi penjualan, retur, stock opname, tindak lanjut stok, dan sesi login.

| Relasi | Jenis | Penjelasan |
|---|---|---|
| `suppliers` → `purchases` | One-to-many | Setiap faktur penerimaan harus berasal dari tepat satu PBF. Satu PBF dapat memiliki nol atau banyak faktur penerimaan. |
| `purchases` → `batch_receipts` | One-to-many | Setiap lapisan penerimaan harus berasal dari tepat satu faktur. Satu faktur yang telah diselesaikan harus memiliki minimal satu atau banyak lapisan penerimaan. |
| `medicines` → `batches` | One-to-many | Setiap identitas batch fisik harus terkait dengan tepat satu jenis obat. Satu jenis obat dapat memiliki nol atau banyak identitas batch fisik. |
| `batches` → `batch_receipts` | One-to-many | Setiap lapisan penerimaan harus merujuk pada tepat satu identitas batch fisik. Satu identitas batch fisik harus memiliki minimal satu atau banyak lapisan penerimaan. |
| `medicines` → `medicine_units` | One-to-many | Setiap satuan jual harus terkait dengan tepat satu jenis obat. Satu jenis obat dapat memiliki nol atau banyak satuan jual. |
| `users` → `sessions` | One-to-one | Setiap sesi dimiliki oleh tepat satu pengguna. Satu pengguna hanya memiliki satu sesi aktif. |
| `users` → `purchases` | One-to-many | Setiap penerimaan harus dicatat oleh tepat satu pengguna. Satu pengguna dapat mencatat nol atau banyak penerimaan barang. |
| `users` → `sales` | One-to-many | Setiap transaksi penjualan harus dilayani oleh tepat satu pengguna. Satu pengguna dapat melayani nol atau banyak transaksi penjualan. |
| `users` → `returns` | One-to-many | Setiap retur konsumen harus dicatat oleh tepat satu pengguna. Satu pengguna dapat mencatat nol atau banyak retur konsumen. |
| `users` → `stock_opnames` | One-to-many | Setiap pencatatan stock opname harus dilakukan oleh tepat satu pengguna. Satu pengguna dapat melakukan nol atau banyak stock opname. |
| `users` → `batch_disposals` | One-to-many | Setiap tindak lanjut batch harus dicatat oleh tepat satu pengguna. Satu pengguna dapat mencatat nol atau banyak tindak lanjut batch. |
| `users` → `batches` | One-to-many | Setiap batch yang diblokir mencatat satu pengguna yang memblokir. Satu pengguna dapat memblokir nol atau banyak batch. |
| `sales` → `sale_items` | One-to-many | Setiap rincian penjualan harus menjadi bagian dari tepat satu transaksi penjualan. Satu transaksi penjualan yang berhasil harus memiliki minimal satu atau banyak rincian barang. |
| `medicine_units` → `sale_items` | One-to-many | Setiap rincian penjualan harus menggunakan tepat satu satuan jual. Satu jenis satuan jual dapat digunakan pada nol atau banyak rincian penjualan. |
| `sale_items` → `sale_item_batches` | One-to-many | Setiap alokasi stok harus terkait dengan tepat satu rincian penjualan. Satu rincian penjualan yang berhasil harus memiliki minimal satu atau banyak alokasi stok dari lapisan penerimaan. |
| `batch_receipts` → `sale_item_batches` | One-to-many | Setiap alokasi stok harus mengambil barang dari tepat satu lapisan penerimaan. Satu lapisan penerimaan dapat digunakan pada nol atau banyak alokasi penjualan. |
| `sale_item_batches` → `returns` | One-to-many | Setiap retur konsumen harus merujuk pada tepat satu alokasi stok dari transaksi asal. Satu alokasi penjualan dapat mengalami nol atau banyak retur sebagian selama jumlah kumulatifnya tidak melebihi jumlah yang dialokasikan. |
| `batches` → `stock_opnames` | One-to-many | Setiap pencatatan stock opname harus merujuk pada tepat satu identitas batch fisik. Satu batch fisik dapat dihitung dalam nol atau banyak periode stock opname. |
| `stock_opnames` → `stock_opname_details` | One-to-many | Setiap detail penyesuaian harus menjadi bagian dari tepat satu hasil stock opname. Satu hasil stock opname dapat memiliki nol atau banyak detail penyesuaian, bergantung pada jumlah lapisan penerimaan yang terdampak selisih. |
| `batch_receipts` → `stock_opname_details` | One-to-many | Setiap detail penyesuaian harus merujuk pada tepat satu lapisan penerimaan. Satu lapisan penerimaan dapat mengalami nol atau banyak penyesuaian stock opname. |
| `batch_receipts` → `batch_disposals` | One-to-many | Setiap tindak lanjut harus merujuk pada tepat satu lapisan penerimaan. Satu lapisan penerimaan dapat mengalami nol atau banyak tindak lanjut selama jumlah keseluruhannya tidak melebihi stok yang tersedia. |

Relasi antara `sales` dan `batches` tidak dibuat secara langsung. Penelusuran dilakukan melalui `sale_items`, `sale_item_batches`, dan `batch_receipts`. Dengan struktur ini, jumlah yang dibeli konsumen dapat dibedakan dari jumlah stok yang dikeluarkan dari masing-masing lapisan penerimaan.

Relasi antara `medicines` dan `suppliers` juga tidak perlu dibuat secara langsung karena hubungan pengadaan tercatat melalui `purchases` dan `batch_receipts`.

## 5.3 Entity Relationship Diagram

**Gambar 5.1 Entity Relationship Diagram Sistem Stok Apotek Berbasis Batch**

## 5.4 Penjelasan Perancangan

1. **Pemisahan identitas batch dan penerimaan.** Tabel `batches` menyimpan identitas batch fisik, nomor batch, tanggal kedaluwarsa, dan status blokir. Tabel `batch_receipts` menyimpan setiap penerimaan berdasarkan faktur, jumlah, harga beli, dan sisa stok. Pemisahan ini memungkinkan satu batch fisik diterima beberapa kali tanpa menggabungkan harga beli yang berbeda.
2. **Penyimpanan satuan dasar.** Jumlah stok dicatat dalam satuan dasar agar konversi box, strip, tablet, botol, atau tube dapat dihitung secara konsisten. Tabel `medicine_units` menentukan konversi dan harga jual untuk setiap satuan.
3. **Pemisahan rincian penjualan dan alokasi batch.** Tabel `sale_items` menyimpan jumlah yang dibeli konsumen, sedangkan `sale_item_batches` menyimpan pembagian stok yang benar-benar dikeluarkan dari setiap lapisan penerimaan. Pemisahan ini mencegah jumlah penjualan tergandakan dan mendukung perhitungan biaya yang tepat.
4. **Snapshot harga historis.** Harga jual snapshot disimpan pada rincian penjualan, sedangkan harga beli snapshot disimpan pada alokasi batch. Perubahan harga jual pada data master tidak mengubah transaksi dan laba historis.
5. **Ketertelusuran retur.** Tabel `returns` terhubung ke alokasi batch pada transaksi asal. Sistem memeriksa jumlah retur kumulatif agar tidak melebihi jumlah yang dialokasikan pada penjualan. Tidak ada batas jumlah hari pada retur, tetapi transaksi asal wajib valid dan kondisi obat tetap menentukan kelayakannya.
6. **Data turunan.** Kembalian dihitung dari `jumlah_bayar - total`. Selisih stock opname dihitung dari `qty_fisik - qty_sistem`. Nilai yang dapat dihitung tersebut tidak perlu disimpan sebagai kolom terpisah. Total transaksi dan nilai refund tetap disimpan sebagai nilai historis yang benar-benar dicatat.
7. **Stock opname dan penyesuaian stok.** Tabel `stock_opnames` menyimpan hasil hitung fisik per batch fisik. Tabel `stock_opname_details` mencatat penyesuaian pada setiap lapisan penerimaan yang terdampak. Jumlah fisik dicatat sebagai hasil penghitungan aktual, sedangkan alokasi selisih ke lapisan harga beli dilakukan secara terpisah dan dapat ditelusuri.
8. **Pemblokiran batch.** Status blokir berada pada tabel `batches`, sehingga seluruh penerimaan yang mengacu pada batch fisik yang sama tidak dapat digunakan untuk penjualan. Batch tetap tercatat untuk kepentingan penelusuran dan tindak lanjut. Status kedaluwarsa yang mendekati satu bulan dihitung berdasarkan tanggal, bukan disamakan dengan status blokir akibat penarikan atau masalah mutu.
9. **Penanganan konkurensi.** Pengurangan stok dilakukan dalam satu transaksi database dengan penguncian dan pemeriksaan ulang lapisan penerimaan yang dipakai. Apabila stok tidak lagi mencukupi atau pembayaran tidak valid, seluruh perubahan yang belum diselesaikan dibatalkan.
10. **Penelusuran kerugian.** Tabel `batch_disposals` mencatat pemusnahan atau pengembalian stok ke PBF, sedangkan tabel `returns` mencatat retur konsumen. Laba kotor dikurangi berdasarkan keuntungan yang berasal dari barang yang diretur, sementara biaya perolehan barang retur yang tidak layak jual dilaporkan secara terpisah sebagai kerugian.
11. **Pencatatan pergerakan stok.** Stok berubah melalui proses yang tercatat, yaitu penerimaan, penjualan, retur layak jual, penyesuaian stock opname, atau tindak lanjut batch. Kesalahan pencatatan tidak ditangani dengan mengubah riwayat penjualan lama atau mengganti angka stok secara langsung.
12. **Sesi login di database.** Tabel `sessions` memisahkan autentikasi dari data pengguna. Token sesi tidak disimpan dalam bentuk asli, sehingga kebocoran isi database tidak langsung memberikan akses login. Satu sesi per akun memudahkan pemutusan akses saat password direset atau akun dinonaktifkan.

---

# BAB VI PENUTUP

Rancangan Aplikasi Sistem Stok Apotek Berbasis Batch pada Apotek Sumber Waras mencakup enam lingkup utama, yaitu pengelolaan data obat dan satuan, penerimaan barang dari PBF, penjualan dengan FEFO, retur penjualan dan penelusuran batch, pengelolaan stok beserta stock opname dan tindak lanjut batch, serta penyajian laporan.

Pemisahan identitas batch fisik dari setiap penerimaan memungkinkan sistem menelusuri persediaan yang berasal dari batch yang sama tanpa kehilangan informasi mengenai jumlah dan harga beli setiap pengiriman. Pemisahan rincian penjualan dari alokasi stok juga mendukung perhitungan laba kotor berdasarkan biaya perolehan yang benar-benar digunakan. Selain itu, pencatatan retur, penyesuaian stok, dan tindak lanjut batch memungkinkan perubahan persediaan ditelusuri melalui riwayat transaksi yang terkait.

Dengan penerapan sistem ini, diharapkan pengelolaan stok Apotek Sumber Waras menjadi lebih terstruktur, pengeluaran obat mengikuti prinsip FEFO, selisih stock opname dapat didokumentasikan, dan informasi laba kotor serta kerugian dapat disajikan secara lebih akurat. Rancangan ini dibatasi pada kebutuhan utama yang ditetapkan dalam Topik 1 dan dapat dikembangkan lebih lanjut apabila terdapat kebutuhan tambahan pada tahap implementasi.

---

# BAB VII STRUKTUR PROYEK DAN PENJELASAN BERKAS

## 7.1 Struktur Folder

Aplikasi menggunakan bahasa Go dengan pola pemisahan lapisan `handler → service → repository`, serta antarmuka web server-rendered dan JavaScript untuk halaman yang membutuhkan interaksi dinamis. Struktur folder final adalah sebagai berikut.

```text
Apotek-Sumber-Waras/
├── cmd/
│   ├── migrate/main.go
│   ├── seed/main.go
│   └── server/main.go
├── internal/
│   ├── app/app.go
│   ├── auth/
│   │   ├── handler.go
│   │   ├── repository.go
│   │   └── service.go
│   ├── cashier/
│   │   ├── fefo.go
│   │   ├── handler.go
│   │   ├── hitung.go
│   │   ├── laba_repository.go
│   │   ├── laba_service.go
│   │   ├── repository.go
│   │   ├── retur_repository.go
│   │   ├── retur_service.go
│   │   ├── service.go
│   │   ├── stok_kasir.go
│   │   └── types.go
│   ├── config/config.go
│   ├── database/db.go
│   ├── middleware/
│   │   ├── auth.go
│   │   └── role.go
│   ├── model/user.go
│   ├── owner/
│   │   ├── dashboard.go
│   │   ├── dashboard_handler.go
│   │   ├── dashboard_repository.go
│   │   ├── dashboard_routes.go
│   │   ├── dashboard_service.go
│   │   ├── DataMaster_handler.go
│   │   ├── DataMaster_view.go
│   │   ├── Datamaster_routes.go
│   │   ├── Medicine.go
│   │   ├── Medicine_repository.go
│   │   ├── Medicine_service.go
│   │   ├── Supplier.go
│   │   ├── Supplier_repository.go
│   │   ├── Supplier_service.go
│   │   ├── Unit.go
│   │   ├── Unit_repository.go
│   │   ├── Unit_service.go
│   │   ├── Laporan_handler.go
│   │   ├── Laporan_Repository.go
│   │   ├── Laporan_Service.go
│   │   ├── Laporan_type.go
│   │   ├── Laporan_view.go
│   │   ├── user.go
│   │   ├── user_handler.go
│   │   ├── user_repository.go
│   │   ├── user_routes.go
│   │   ├── user_service.go
│   │   └── user_view.go
│   ├── router/
│   │   ├── page_renderer.go
│   │   └── router.go
│   ├── view/templates.go
│   └── warehouse/
│       ├── handler.go
│       ├── repository.go
│       ├── respons.go
│       ├── service.go
│       └── types.go
├── migrations/
│   ├── 001_init.sql
│   ├── 002_add_email_to_users.sql
│   ├── 003_add_sessions.sql
│   ├── 004_normalize_batch_codes.sql
│   ├── 005_batch_codes_by_expiry.sql
│   └── 006_add_batch_blocked_by.sql
├── seed/
│   ├── 001_users.sql
│   ├── 002_master_data.sql
│   ├── 003_purchases_and_batches.sql
│   ├── 004_sales.sql
│   ├── 005_returns.sql
│   ├── 006_stock_opname.sql
│   ├── 007_batch_disposals.sql
│   ├── 008_status_scenarios.sql
│   └── 009_clean_supplier_names.sql
├── tests/
│   ├── support/
│   │   └── support.go
│   ├── akses/
│   │   └── akses_test.go
│   ├── cashier/
│   │   ├── alur_test.go
│   │   ├── fefo_test.go
│   │   ├── hitung_test.go
│   │   └── integration_test.go
│   ├── owner/
│   │   └── owner_test.go
│   ├── gudang/
│   │   └── gudang_test.go
│   ├── halaman/
│   │   ├── datamaster_page_test.go
│   │   ├── header_test.go
│   │   ├── helpers_test.go
│   │   ├── main_test.go
│   │   ├── profile_test.go
│   │   └── router_test.go
│   └── README.md
├── docs/
│   ├── JOBDESK_TIM.md
│   └── RANCANGAN_FINAL.md
├── web/
│   ├── templates/
│   │   ├── auth/login.html
│   │   ├── cashier/struk_penjualan.html
│   │   ├── layouts/base.html
│   │   ├── partials/header.html
│   │   ├── partials/sidebar.html
│   │   ├── cek_stok.html
│   │   ├── dashboard.html
│   │   ├── data_master.html
│   │   ├── kasir.html
│   │   ├── kedaluwarsa.html
│   │   ├── laporan.html
│   │   ├── manajemen_pengguna.html
│   │   ├── penerimaan.html
│   │   ├── profil.html
│   │   ├── retur.html
│   │   └── stock_opname.html
│   └── static/
│       ├── css/
│       │   ├── base.css
│       │   ├── layout.css
│       │   ├── login.css
│       │   ├── dashboard.css
│       │   ├── kasir.css
│       │   ├── penerimaan.css
│       │   ├── cek_stok.css
│       │   ├── retur.css
│       │   ├── stock_opname.css
│       │   ├── kedaluwarsa.css
│       │   ├── laporan.css
│       │   ├── data_master.css
│       │   ├── manajemen_pengguna.css
│       │   ├── profil.css
│       │   └── struk_penjualan.css
│       ├── js/
│       │   ├── interactions.js
│       │   ├── layout.js
│       │   ├── login.js
│       │   ├── session-guard.js
│       │   ├── kasir.js
│       │   ├── gudang-common.js
│       │   ├── penerimaan.js
│       │   ├── cek_stok.js
│       │   ├── stock_opname.js
│       │   ├── kedaluwarsa.js
│       │   ├── retur.js
│       │   ├── laporan.js
│       │   ├── data_master.js
│       │   └── struk.js
│       └── img/
│           ├── logo.svg
│           ├── gmbr.png
│           └── icons/*.svg
├── .env
├── go.mod
├── go.sum
└── README.md
```

Berkas pengujian di dalam paket (`*_test.go`) tidak diulang pada pohon di atas agar struktur tetap terbaca. Daftar dan fungsi setiap berkas pengujian dijelaskan pada tabel 7.2.3 sampai 7.2.7.

## 7.2 Penjelasan Berkas

### 7.2.1 Titik Masuk Aplikasi (`cmd/`)

| Berkas | Isi dan fungsi |
|---|---|
| `cmd/server/main.go` | Titik masuk server. Membaca konfigurasi, membuka connection pool MySQL, memanggil `app.New`, lalu menjalankan HTTP server pada `APP_PORT`. |
| `cmd/migrate/main.go` | Menjalankan seluruh berkas `migrations/*.sql` secara berurutan, mencatat versi yang sudah diterapkan pada tabel teknis `schema_migrations`, dan melewati migration yang sudah pernah dijalankan. |
| `cmd/seed/main.go` | Menjalankan seluruh berkas `seed/*.sql` secara berurutan di dalam transaksi, mencatat seed yang sudah dijalankan pada tabel teknis `seed_runs`, dan menolak seed lama yang tidak kompatibel. |

### 7.2.2 Fondasi Aplikasi (`internal/app`, `config`, `database`, `model`, `middleware`, `view`, `router`)

| Berkas | Isi dan fungsi |
|---|---|
| `internal/config/config.go` | Membaca `.env` dan environment variable (`APP_PORT`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`) serta memvalidasi konfigurasi wajib. |
| `internal/database/db.go` | Membuka koneksi MySQL, mengatur connection pool, dan memastikan database dapat dihubungi saat aplikasi dimulai. |
| `internal/app/app.go` | Merakit seluruh dependensi: auth, middleware, router, dashboard Owner, manajemen pengguna, data master, gudang, kasir, dan laporan. |
| `internal/model/user.go` | Struct `User` yang dipakai bersama oleh autentikasi, middleware, dan tampilan. |
| `internal/middleware/auth.go` | Memeriksa cookie sesi, memvalidasi token ke database, mengisi user pada context, mengatur header `Cache-Control`, serta menangani logout dan sesi kedaluwarsa. |
| `internal/middleware/role.go` | Middleware `RequireRole` yang menolak pengguna dengan role tidak berhak menggunakan HTTP `403 Forbidden`. |
| `internal/view/templates.go` | Meng-embed seluruh template HTML, menyediakan renderer halaman dan login, serta helper label role dan inisial avatar. |
| `internal/router/router.go` | Mendaftarkan route halaman, daftar role per halaman (`pageRoles`), handler aset statis, health check, dan route login. |
| `internal/router/page_renderer.go` | Membungkus renderer agar halaman server-rendered (dashboard, laporan, data master, pengguna) dapat memakai layout yang sama. |

### 7.2.3 Autentikasi (`internal/auth/`)

| Berkas | Isi dan fungsi |
|---|---|
| `internal/auth/handler.go` | Menangani `GET /login`, `POST /login`, `POST /logout`, dan `GET /profil`; mengatur cookie sesi dan pesan kesalahan login. |
| `internal/auth/repository.go` | Query pengguna berdasarkan username atau email, pembuatan sesi dengan retry saat deadlock, validasi dan pembaruan aktivitas sesi, serta penghapusan sesi. Token disimpan sebagai hash SHA-256. |
| `internal/auth/service.go` | Memverifikasi password dengan bcrypt, membuat token acak, menolak akun nonaktif, dan menyamakan waktu respons untuk pengguna yang tidak ditemukan. |

### 7.2.4 Modul Owner (`internal/owner/`)

#### a. Dashboard

| Berkas | Isi dan fungsi |
|---|---|
| `dashboard.go` | Tipe data halaman dashboard: KPI, grafik, komposisi stok, alert, batch, aktivitas, dan opname terakhir. |
| `dashboard_repository.go` | Query agregat untuk stok boleh dijual, stok minimum, batch bermasalah, penjualan harian, laba, kerugian, aktivitas, dan opname terakhir. |
| `dashboard_service.go` | Menyusun data dashboard dari hasil query, menghitung status batch, tren tujuh hari, dan daftar peringatan. |
| `dashboard_handler.go` | Menangani `GET /dashboard` dan merender template dashboard. |
| `dashboard_routes.go` | Mendaftarkan route dashboard khusus Owner. |

#### b. Data Master

| Berkas | Isi dan fungsi |
|---|---|
| `DataMaster_handler.go` | Menangani halaman data master dan aksi tambah/ubah/nonaktif obat, satuan, harga jual, dan PBF; memetakan error validasi ke status HTTP. |
| `DataMaster_handler_test.go` | Unit test pemetaan error, normalisasi tab, pembentukan URL redirect, ID dialog, dan helper formulir. |
| `DataMaster_view.go` | Helper tampilan untuk ID dialog, format angka input, label stok minimum, dan teks pencarian. |
| `Datamaster_routes.go` | Mendaftarkan seluruh route data master khusus Owner. |
| `Medicine.go` | Tipe baris obat, input tambah/ubah, serta format label stok dan teks pencarian. |
| `Medicine_repository.go` | Query daftar obat, kategori, detail, pembuatan obat, dan pembuatan satuan dasar pertama. |
| `Medicine_service.go` | Validasi kode, nama, kategori, satuan dasar, stok minimum, dan harga jual; menjalankan operasi dalam transaksi. |
| `Medicine_service_test.go` | Unit test normalisasi desimal, kode obat, input obat, dan format label. |
| `Supplier.go` | Tipe baris PBF, input PBF, dan error nama PBF yang sudah dipakai. |
| `Supplier_repository.go` | Query daftar, detail, pengecekan nama, pembuatan, dan perubahan PBF. |
| `Supplier_service.go` | Normalisasi dan validasi nama, alamat, serta kontak PBF. |
| `Supplier_service_test.go` | Unit test normalisasi input PBF. |
| `Unit.go` | Tipe baris satuan, input satuan, serta format isi dan harga. |
| `Unit_repository.go` | Query daftar satuan per obat, detail, pembuatan, perubahan, dan status aktif satuan. |
| `Unit_service.go` | Validasi konversi dan harga jual, serta aturan satuan dasar tidak boleh dinonaktifkan. |
| `Unit_service_test.go` | Unit test format rupiah, desimal, validasi satuan, dan label. |

#### c. Laporan

| Berkas | Isi dan fungsi |
|---|---|
| `Laporan_handler.go` | Menangani `GET /laporan` dengan empat tab, filter tanggal/pencarian/status, dan paginasi. |
| `Laporan_Repository.go` | Query stok per batch, lapisan penerimaan per batch, dan daftar kerugian pada rentang tanggal. |
| `Laporan_Service.go` | Menyusun data tiap tab, menghitung status batch dan sisa waktu, memvalidasi rentang tanggal, serta memakai service kasir untuk laba. |
| `Laporan_type.go` | Tipe filter, baris stok, baris kedaluwarsa, ringkasan, baris laba, dan baris kerugian. |
| `Laporan_view.go` | Helper format rupiah, jumlah, tanggal, nomor transaksi, sisa waktu, dan label status. |
| `Laporan_test.go` | Unit test status batch, format angka, paginasi, dan validasi rentang tanggal. |

#### d. Manajemen Pengguna

| Berkas | Isi dan fungsi |
|---|---|
| `user.go` | Tipe baris pengguna, input pengguna baru, dan error validasi. |
| `user_handler.go` | Menangani daftar pengguna, tambah, ubah/reset password, dan aktif/nonaktif akun. |
| `user_repository.go` | Query daftar pengguna, detail, pembuatan, perubahan, perubahan password, status aktif, dan pengecekan Owner lain. |
| `user_routes.go` | Mendaftarkan route manajemen pengguna khusus Owner. |
| `user_service.go` | Normalisasi nama, username, email, role, dan password; mencegah username/email ganda serta memastikan minimal satu Owner aktif. |
| `user_view.go` | Helper inisial, label role, kelas badge role, dan format tanggal pembuatan akun. |
| `user_service_test.go` | Unit test normalisasi username/email/role/password dan aturan Owner terakhir. |
| `user_view_test.go` | Unit test inisial, label tanggal, dan badge role. |

### 7.2.5 Modul Gudang (`internal/warehouse/`)

| Berkas | Isi dan fungsi |
|---|---|
| `handler.go` | Menangani endpoint JSON dan form untuk penerimaan, persediaan, detail batch, blokir, tindak lanjut, stock opname, preview, dan opsi form. |
| `repository.go` | Query dan transaksi database untuk faktur, batch, lapisan penerimaan, opname, disposal, serta retry saat deadlock. |
| `service.go` | Aturan bisnis penerimaan, validasi batch, blokir, opname, tindak lanjut, status jual, dan ringkasan stok. |
| `respons.go` | Membedakan respons JSON dan form, menyusun redirect dengan pesan sukses/gagal, serta memetakan error ke status HTTP. |
| `types.go` | Seluruh tipe input/output modul gudang, konstanta status, dan error yang dikenali handler. |
| `service_test.go` | Unit test validasi penerimaan, pembulatan, dan filter daftar. |
| `respons_test.go` | Unit test mode respons, URL kembali, klasifikasi error, dan parsing form penerimaan. |

### 7.2.6 Modul Kasir (`internal/cashier/`)

| Berkas | Isi dan fungsi |
|---|---|
| `handler.go` | Menangani endpoint kasir: cari obat, transaksi, struk, retur, riwayat retur, penetapan kelayakan, dan laporan laba. |
| `service.go` | Aturan bisnis pencarian obat, penjualan, dan pengambilan struk; memaksa transaksi database dan validasi ulang stok. |
| `repository.go` | Query pencarian obat dan satuan, pembungkus transaksi, dan helper `DBTX`. |
| `stok_kasir.go` | Menghitung stok boleh dijual, mengambil lapisan FEFO, mengurangi stok saat penjualan, dan menambah stok saat retur layak jual. |
| `fefo.go` | Algoritma `Alokasikan` yang membagi qty ke lapisan penerimaan sesuai urutan FEFO. |
| `hitung.go` | Konversi satuan, perhitungan harga item, pembulatan, dan validasi pembayaran. |
| `types.go` | Tipe input/output penjualan, retur, struk, laba, dan konstanta metode pembayaran. |
| `retur_repository.go` | Query transaksi asal retur, penguncian alokasi, total retur sebelumnya, dan penyimpanan retur. |
| `retur_service.go` | Validasi retur kumulatif, perhitungan refund, penetapan kelayakan satu kali, dan penambahan stok hanya untuk `LAYAK_JUAL`. |
| `laba_repository.go` | Query laba per transaksi dan ringkasan laba berdasarkan snapshot harga. |
| `laba_service.go` | Perhitungan laba kotor, laba bersih setelah retur, margin, dan validasi rentang laporan. |
| `handler_test.go` | Unit test handler kasir: validasi input, status error, dan akses tanpa login. |
| `service_test.go` | Unit test validasi penjualan, pencarian obat, struk, dan nomor transaksi. |
| `retur_test.go` | Unit test sisa retur, refund, validasi input retur, dan penomoran retur. |
| `laba_test.go` | Unit test perhitungan laba, rentang laporan, dan paginasi. |

### 7.2.7 Pengujian

Tes unit yang mengakses fungsi internal tetap berada di paket masing-masing (`internal/**/*_test.go`). Folder `tests/` berisi tes black-box dan tes sistem: kontrak publik, lintas paket, render template, HTTP, dan database.

| Berkas | Isi dan fungsi |
|---|---|
| `tests/README.md` | Menjelaskan pembagian tes unit di `internal/` dan tes black-box/sistem per fitur di `tests/`. |
| `tests/support/support.go` | Helper bersama: koneksi database uji, `app.New`, HTTP server, login cookie, akun uji Owner/Kasir/Gudang, fixture obat/PBF/faktur/batch, dan pembersihan data. |
| `tests/akses/akses_test.go` | Login username/email, matriks 12 halaman × 3 role, dan akses API per role. |
| `tests/cashier/alur_test.go` | Alur HTTP kasir: cari obat, penjualan tunai, struk, retur, kelayakan Owner, transaksi gagal, dan obat tanpa stok boleh dijual. |
| `tests/cashier/fefo_test.go` | Tes black-box algoritma FEFO: satu lapisan, urutan ED, ED sama, stok kurang, desimal, dan input tidak berubah. |
| `tests/cashier/hitung_test.go` | Tes black-box konversi satuan, harga item, dan validasi pembayaran tunai/nontunai. |
| `tests/cashier/integration_test.go` | Tes integrasi database: penjualan multi-batch, dua kasir bersamaan, retur kumulatif, retur bersamaan, laba, batas kedaluwarsa, dan filter obat kasir. |
| `tests/owner/owner_test.go` | Halaman Owner, tambah obat/satuan/PBF, duplikat data, tambah pengguna, reset password, sesi lama berakhir, dan akun nonaktif. |
| `tests/gudang/gudang_test.go` | Alur HTTP gudang: penerimaan, faktur duplikat, batch diblokir, opname, blokir, dan tindak lanjut beserta aturan penolakannya. |
| `tests/halaman/main_test.go` | Menjalankan tes halaman dari akar proyek agar template dan aset web dapat dimuat. |
| `tests/halaman/helpers_test.go` | Helper tes halaman: stub session validator, mux dengan user tertentu, dan request terautentikasi. |
| `tests/halaman/router_test.go` | Tes kontrak URL halaman, penolakan method selain GET, dan URL lama. |
| `tests/halaman/profile_test.go` | Tes halaman profil, tampilan user login, dan redirect ke login tanpa sesi. |
| `tests/halaman/header_test.go` | Memastikan header memuat menu profil dan form logout. |
| `tests/halaman/datamaster_page_test.go` | Tes render template Data Master: data tampil, input di-escape, dialog terbuka kembali saat error, dan tab aktif. |

Tes `tests/akses`, `tests/cashier/alur_test.go`, `tests/owner`, `tests/gudang`, dan `tests/cashier/integration_test.go` hanya berjalan jika `ASW_INTEGRASI=1` dan `DB_NAME` berakhiran `_test`. **ASW** adalah singkatan dari **Apotek Sumber Waras**, sedangkan `ASW_INTEGRASI` adalah penanda khusus proyek yang berarti tes integrasi boleh memakai database uji. Setiap tes membuat akun dan fixture unik, lalu menghapusnya melalui `t.Cleanup`; database uji kembali ke kondisi seed setelah tes selesai. Tes di `tests/halaman` tidak membutuhkan database.

### 7.2.8 Migration (`migrations/`)

Nama berkas pada tabel berikut relatif terhadap folder `migrations/`.

| Berkas | Isi dan fungsi |
|---|---|
| `001_init.sql` | Membuat 14 tabel inti: users, suppliers, medicines, medicine_units, purchases, batches, batch_receipts, sales, sale_items, sale_item_batches, returns, stock_opnames, stock_opname_details, dan batch_disposals. |
| `002_add_email_to_users.sql` | Menambahkan kolom `email`, mengisi email akun lama, menjadikannya wajib dan unik. |
| `003_add_sessions.sql` | Membuat tabel `sessions` untuk sesi login server-side dengan token hash. |
| `004_normalize_batch_codes.sql` | Menyeragamkan nomor batch data seed ke format `KODE-BULAN-TAHUN-URUT`. |
| `005_batch_codes_by_expiry.sql` | Menyesuaikan nomor batch seed agar memakai bulan dan tahun kedaluwarsa. |
| `006_add_batch_blocked_by.sql` | Menambahkan kolom `diblokir_oleh` beserta foreign key untuk jejak audit pemblokiran. |

Selain tabel domain di atas, aplikasi membuat dua tabel teknis: `schema_migrations` (pencatat migration yang sudah dijalankan) dan `seed_runs` (pencatat seed yang sudah dijalankan). Keduanya tidak termasuk model data apotek dan tidak ditampilkan pada antarmuka.

### 7.2.9 Seed (`seed/`)

Nama berkas pada tabel berikut relatif terhadap folder `seed/`.

| Berkas | Isi dan fungsi |
|---|---|
| `001_users.sql` | Akun demo Owner, Kasir, dan Gudang dengan password awal yang sama. |
| `002_master_data.sql` | Data obat, satuan jual dan konversi, harga jual, serta PBF. |
| `003_purchases_and_batches.sql` | Faktur PBF, identitas batch, dan lapisan penerimaan beserta harga beli. |
| `004_sales.sql` | Transaksi penjualan contoh beserta rincian dan alokasi batch. |
| `005_returns.sql` | Retur konsumen contoh dengan status kelayakan. |
| `006_stock_opname.sql` | Riwayat stock opname dan detail penyesuaian. |
| `007_batch_disposals.sql` | Riwayat pemusnahan dan pengembalian ke PBF. |
| `008_status_scenarios.sql` | Skenario batch aktif, mendekati kedaluwarsa, kedaluwarsa, dan diblokir untuk pengujian tampilan. |
| `009_clean_supplier_names.sql` | Membersihkan penanda `(DUMMY)` dari nama PBF pada database yang sudah berisi data seed lama. |

### 7.2.10 Template Halaman (`web/templates/`)

Nama berkas pada tabel berikut relatif terhadap folder `web/templates/`.

| Berkas | Isi dan fungsi |
|---|---|
| `layouts/base.html` | Kerangka HTML: head, versi cache CSS/JS, sidebar, header, konten halaman, dialog global, dan script. |
| `partials/sidebar.html` | Menu navigasi yang dirender sesuai role pengguna. |
| `partials/header.html` | Judul halaman, tanggal, notifikasi, menu profil, dan tombol logout. |
| `auth/login.html` | Halaman login tanpa sidebar. |
| `dashboard.html` | Dashboard Owner: KPI, grafik, komposisi stok, alert, batch, aktivitas, dan opname terakhir. |
| `kasir.html` | Panel pencarian obat, tabel produk, keranjang, pembayaran, dan dialog struk. |
| `cashier/struk_penjualan.html` | Halaman struk penjualan yang dapat dicetak. |
| `penerimaan.html` | Formulir faktur, tabel baris obat, total, riwayat penerimaan, dan dialog detail. |
| `cek_stok.html` | Ringkasan batch, filter, tabel batch, dan dialog detail lapisan. |
| `retur.html` | Pencarian transaksi asal, tabel alokasi retur, formulir retur, dan riwayat retur. |
| `stock_opname.html` | Formulir opname, pratinjau selisih, riwayat, dan dialog detail. |
| `kedaluwarsa.html` | Ringkasan batch bermasalah, tabel, dialog blokir, dialog tindak lanjut, dan riwayat. |
| `laporan.html` | Empat tab laporan, filter, tabel, paginasi, dan tombol ekspor. |
| `data_master.html` | Tiga tab data master beserta dialog tambah/ubah. |
| `manajemen_pengguna.html` | Daftar akun, filter, dialog tambah/ubah, reset password, dan status aktif. |
| `profil.html` | Kartu identitas pengguna yang sedang login. |

### 7.2.11 JavaScript (`web/static/js/`)

Nama berkas pada tabel berikut relatif terhadap folder `web/static/js/`.

| Berkas | Isi dan fungsi |
|---|---|
| `interactions.js` | Perilaku umum: toast, konfirmasi, ekspor tabel ke CSV, cetak, dan pembukaan dialog. |
| `layout.js` | Membuka/menutup sidebar dan dialog navigasi pada layar kecil. |
| `login.js` | Validasi awal formulir login dan tampilan pesan. |
| `session-guard.js` | Memuat ulang halaman saat browser memulihkan halaman dari bfcache setelah logout. |
| `kasir.js` | Pencarian obat, keranjang, pemilihan satuan, validasi stok, pembayaran, transaksi, dan tampilan struk. |
| `gudang-common.js` | Helper bersama halaman gudang: pemanggilan API, format angka/tanggal, toast, dan dialog. |
| `penerimaan.js` | Mengisi opsi PBF/obat/batch, menambah baris, menghitung total, menyimpan penerimaan, dan membuka detail. |
| `cek_stok.js` | Memuat ringkasan dan daftar batch, filter, serta detail lapisan. |
| `stock_opname.js` | Memilih obat/batch, pratinjau selisih, menyimpan opname, dan membuka detail riwayat. |
| `kedaluwarsa.js` | Memuat batch bermasalah, memblokir batch, mencatat tindak lanjut, dan menampilkan riwayat. |
| `retur.js` | Mencari transaksi asal, menghitung refund, menyimpan retur, memuat riwayat, dan menetapkan kelayakan (khusus Owner). |
| `laporan.js` | Membuka/menutup detail lapisan penerimaan pada laporan stok. |
| `data_master.js` | Membuka dialog tambah/ubah, memilih tab, dan mengisi formulir satuan/PBF. |
| `struk.js` | Menyiapkan halaman struk untuk dicetak. |

### 7.2.12 CSS (`web/static/css/`)

Nama berkas pada tabel berikut relatif terhadap folder `web/static/css/`.

| Berkas | Isi dan fungsi |
|---|---|
| `base.css` | Variabel warna, tipografi, tombol, formulir, tabel, badge status, toast, dan komponen dasar. |
| `layout.css` | Sidebar, header, konten utama, dan perilaku responsif. |
| `login.css` | Tampilan halaman login. |
| `dashboard.css` | Kartu KPI, grafik, komposisi stok, alert, dan aktivitas dashboard. |
| `kasir.css` | Tabel produk, keranjang, pembayaran, dan dialog struk. |
| `penerimaan.css` | Formulir faktur, tabel baris obat, total, dan riwayat. |
| `cek_stok.css` | Ringkasan, filter, tabel batch, dan dialog detail. |
| `retur.css` | Panel transaksi asal, tabel retur, ringkasan refund, dan riwayat. |
| `stock_opname.css` | Formulir opname, pratinjau selisih, dan riwayat. |
| `kedaluwarsa.css` | Ringkasan, tabel batch bermasalah, dialog blokir, dan tindak lanjut. |
| `laporan.css` | Tab, filter, tabel, KPI, paginasi, dan detail lapisan dengan palet aplikasi. |
| `data_master.css` | Tab, tabel, dialog, dan badge data master. |
| `manajemen_pengguna.css` | Tabel pengguna, dialog, dan badge role. |
| `profil.css` | Kartu profil. |
| `struk_penjualan.css` | Tata letak struk dan aturan cetak. |

### 7.2.13 Aset Gambar (`web/static/img/`)

| Berkas | Isi dan fungsi |
|---|---|
| `logo.svg` | Logo Apotek Sumber Waras pada sidebar dan login. |
| `gmbr.png` | Gambar pendukung tampilan aplikasi. |
| `icons/brand.svg`, `brand-light.svg` | Ikon merek untuk latar terang dan gelap. |
| `icons/bell.svg`, `help.svg`, `calendar.svg` | Ikon header: notifikasi, bantuan, dan tanggal. |
| `icons/dashboard.svg`, `dash-*.svg` | Ikon menu dashboard, KPI, alert, aktivitas, dan grafik. |
| `icons/kasir.svg`, `fefo.svg` | Ikon menu kasir dan prinsip FEFO. |
| `icons/cek-*.svg` | Ikon halaman Cek Stok & Batch. |
| `icons/dm-*.svg` | Ikon halaman Data Master. |
| `icons/ked-*.svg` | Ikon halaman Kedaluwarsa & Blokir. |
| `icons/lap-*.svg` | Ikon halaman Laporan. |
| `icons/opname-*.svg` | Ikon halaman Stock Opname. |
| `icons/penerimaan-*.svg` | Ikon halaman Penerimaan Barang. |
| `icons/retur-*.svg` | Ikon halaman Retur Konsumen. |
| `icons/usr-*.svg` | Ikon halaman Manajemen Pengguna. |
| `icons/manajemen-pengguna.svg`, `data-master.svg`, `laporan.svg`, `kedaluwarsa.svg`, `stock-opname.svg`, `retur.svg` | Ikon menu sidebar. |

## 7.3 Alur Permintaan dan Lapisan Aplikasi

Aplikasi memakai satu proses HTTP server dan satu connection pool database. Alur permintaan berjalan sebagai berikut.

```text
Browser
  │  HTTP + cookie sesi
  ▼
http.ServeMux (internal/router)
  │  route halaman / endpoint
  ▼
middleware.RequireLogin → middleware.RequireRole
  │  user pada context, 401/403 bila tidak berhak
  ▼
Handler (internal/auth, owner, warehouse, cashier)
  │  parsing form/JSON, validasi awal
  ▼
Service (aturan bisnis, transaksi, validasi ulang)
  │
  ▼
Repository (query SQL, transaksi database)
  │
  ▼
MySQL (proyek_pemweb)
```

Halaman yang datanya berasal dari server (dashboard, laporan, data master, manajemen pengguna, profil) dirender langsung oleh Go template. Halaman kasir, penerimaan, cek stok, stock opname, kedaluwarsa, dan retur memakai template kerangka lalu mengambil data melalui endpoint JSON atau mengirim form. Template di-embed ke binary saat build, sedangkan aset statis dilayani dari `web/static` dengan header `Cache-Control: no-cache` dan query versi pada `base.html` agar perubahan CSS/JS tidak tertahan cache browser.

## 7.4 Status Implementasi dan Hasil Audit

Status audit: **29 November 2026**, diuji pada salinan database produksi agar data asli tidak berubah.

### 7.4.1 Hasil Uji Akses Halaman per Role

| Halaman | Owner | Kasir | Gudang |
|---|---|---|---|
| `/dashboard` | 200 | 403 | 403 |
| `/kasir` | 200 | 200 | 403 |
| `/penerimaan` | 200 | 403 | 200 |
| `/cek-stok` | 200 | 403 | 200 |
| `/retur` | 200 | 200 | 403 |
| `/stock-opname` | 200 | 403 | 200 |
| `/kedaluwarsa` | 200 | 403 | 200 |
| `/laporan` | 200 | 403 | 403 |
| `/data-master` | 200 | 403 | 403 |
| `/manajemen-pengguna` | 200 | 403 | 403 |
| `/profil` | 200 | 200 | 200 |
| `/struk-penjualan?id=5` | 200 | 200 | 403 |

Hasil ini sesuai dengan matriks pada 4.2.1. Penolakan dilakukan di server, bukan hanya dengan menyembunyikan menu.

### 7.4.2 Hasil Uji Alur Utama

| Skenario | Hasil |
|---|---|
| Login username dan email | Berhasil; password salah ditolak `401`; akun nonaktif ditolak. |
| Penjualan tunai dari halaman kasir | Berhasil; total Rp2.500, bayar Rp200.000, kembalian Rp197.500, struk `TRX-20261129-0006` tampil. |
| Penjualan melebihi stok | Ditolak sebelum transaksi disimpan. |
| Retur sebagian dan retur penuh | Diterima selama total tidak melebihi qty dibeli; retur melebihi sisa ditolak `400`. |
| Retur oleh Kasir | Tersimpan `MENUNGGU_PEMERIKSAAN`; stok belum bertambah. |
| Kasir menetapkan kelayakan | Ditolak `403`. |
| Owner menetapkan `LAYAK_JUAL` | Berhasil; stok lapisan penerimaan bertambah 1. |
| Menetapkan kelayakan dua kali | Ditolak `409`. |
| Penerimaan barang | Berhasil; stok batch bertambah 5 dan total faktur Rp6.250. |
| Faktur duplikat | Ditolak `409`. |
| Penerimaan ke batch diblokir | Ditolak `400`. |
| Stock opname selisih lebih | Berhasil; sistem 2, fisik 5, selisih +3, stok menjadi 5, detail penyesuaian tercatat. |
| Stock opname batch diblokir | Ditolak `409`. |
| Blokir batch | Berhasil; batch berubah `DIBLOKIR` dan obat hilang dari daftar kasir. |
| Tindak lanjut pemusnahan | Berhasil; stok lapisan menjadi 0 dan riwayat kerugian tercatat. |
| Tindak lanjut `RUSAK` tanpa blokir | Ditolak `409`. |
| Tambah obat, satuan, dan PBF | Berhasil dan tampil pada halaman Data Master. |
| Tambah pengguna dan login | Berhasil. |
| Reset password oleh Owner | Password lama `401`, password baru berhasil, sesi lama langsung berakhir. |
| Nonaktifkan pengguna | Login berikutnya ditolak `401` dan sesi dihapus. |
| Dashboard Owner | KPI, grafik, komposisi, alert, dan opname terakhir terisi dari database. |
| Laporan empat tab | Stok, kedaluwarsa, laba kotor, dan kerugian tampil; laba transaksi `TRX-20261129-0006` = Rp1.250 dan laba bersih Rp0 setelah retur. |

### 7.4.3 Perintah Verifikasi

`ASW` adalah singkatan dari **Apotek Sumber Waras**. `ASW_INTEGRASI` adalah flag khusus proyek: nilainya harus `1` agar tes integrasi dan tes sistem boleh memakai database uji. Tanpa flag tersebut, tes database otomatis dilewati supaya database demo tidak tersentuh.

```bash
go test ./...
go vet ./...

# ASW = Apotek Sumber Waras; tes integrasi memakai database uji tersendiri
ASW_INTEGRASI=1 DB_NAME=nama_database_test go test ./tests/... -count=1
```

Seluruh unit test, tes integrasi, dan tes sistem lulus. Tes integrasi mencakup penjualan multi-batch, dua kasir bersamaan, retur kumulatif, retur bersamaan, laba, batas kedaluwarsa, dan filter obat kasir. Tes sistem menjalankan aplikasi lengkap melalui HTTP: login Owner/Kasir/Gudang, matriks akses 12 halaman, penolakan API lintas role, alur penjualan–retur–kelayakan, penerimaan–opname–blokir–tindak lanjut, serta pengelolaan data master dan akun.

### 7.4.4 Temuan Audit dan Perbaikan 29 November 2026

1. **Halaman Kasir menampilkan obat yang tidak dapat dijual.** Obat dengan seluruh batch mendekati kedaluwarsa atau diblokir muncul dengan label “Stok tidak cukup”. Perbaikan: query `/kasir/obat` hanya mengambil obat yang memiliki minimal satu lapisan boleh dijual, service menyaring ulang stok 0, dan pesan kosong diubah menjadi “Tidak ada obat yang bisa dijual untuk kata kunci itu.”
2. **Label status batch memakai titik tebal.** Titik pada kolom Status di laporan dihapus agar konsisten dengan tab kedaluwarsa yang hanya menampilkan teks.
3. **Palet halaman Laporan tidak sesuai.** CSS laporan masih memakai abu-abu/navy dan font Plus Jakarta Sans. Palet diganti mengikuti variabel aplikasi (krem, coral, coklat) dan font Poppins; ikon glyph diganti SVG garis.
4. **Dua berkas tes tidak pernah dijalankan.** `DataMaster_handlertest.go` dan `datamaster_pagetest.go` tidak berakhiran `_test.go`, sehingga Go tidak menjalankannya. Berkas diganti nama menjadi `DataMaster_handler_test.go` dan `datamaster_page_test.go`.
5. **Pesan error data master menghilangkan pesan asli.** Setelah tes di atas aktif, terungkap bahwa error terbungkus menampilkan prefix internal. Pemetaan error diperbaiki agar selalu memakai pesan sentinel yang ramah pengguna.
6. **Penerimaan dan opname memakai aturan yang sama dengan kasir.** Batch diblokir ditolak untuk penerimaan baru dan opname; tindak lanjut alasan `RUSAK`/`PENARIKAN` wajib setelah blokir.
7. **Sesi lama tidak berlaku setelah reset password.** Reset password menghapus baris `sessions` pengguna; pengujian menunjukkan cookie lama langsung diarahkan ke halaman login.
8. **Deadlock saat beberapa pengguna login bersamaan.** Tes paralel menemukan `Error 1213` pada pembuatan session. `CreateSession` sekarang mengulang transaksi maksimal tiga kali dengan jeda singkat sebelum menyerah, sehingga login bersamaan tidak menghasilkan `500`.

### 7.4.5 Penyesuaian terhadap Draft BAB I–VI

| Hal | Draft awal | Implementasi final |
|---|---|---|
| Pembuatan batch pada penerimaan | Sistem membuat identitas batch baru jika belum ada | Layanan penerimaan tetap membuat batch baru bila nomor batch belum tercatat; **formulir** hanya menampilkan dropdown batch yang sudah ada agar ED dan nomor batch konsisten |
| Jumlah tabel | 14 tabel | 15 tabel domain (tambahan `sessions`) ditambah dua tabel teknis `schema_migrations` dan `seed_runs` |
| Login | Username dan password | Username **atau email** dan password |
| Reset password | Tidak disebut | Owner dapat mereset password melalui Manajemen Pengguna; sesi lama dihapus |
| Akses Owner | Seluruh fitur | Sesuai; Owner dapat membuka halaman operasional Kasir dan Gudang |
| Dashboard | Ringkasan untuk pengguna | Dashboard hanya untuk Owner; Kasir langsung ke `/kasir`, Gudang ke `/penerimaan` |
| Stock opname | Petugas Gudang | Owner dan Gudang |
| Ekspor laporan | Tidak disebut | Tombol ekspor CSV pada setiap tab laporan |

### 7.4.6 Di Luar Lingkup atau Belum Tersedia

1. Perubahan profil sendiri oleh Kasir/Gudang (sesuai batasan, hanya Owner).
2. Membuka kembali batch yang sudah diblokir.
3. Integrasi pembayaran, mesin EDC, atau QRIS langsung.
4. Notifikasi email/WhatsApp dan pengingat kedaluwarsa otomatis.
5. Manajemen pelanggan, resep elektronik, dan pembukuan akuntansi lengkap.
6. Ekspor laporan selain CSV.
7. Multi-cabang atau multi-gudang.

### 7.4.7 Catatan Data Pengembangan

Pada 29 November 2026, data uji manual pada database pengembangan dibersihkan. Lima faktur uji, dua penjualan, dua retur, satu stock opname, tiga tindak lanjut batch, dan satu akun uji dihapus; stok pada lapisan penerimaan dikembalikan ke kondisi seed. Database sekarang berisi tiga akun demo, tiga faktur seed, tiga penjualan, dua retur, dua stock opname, dan dua tindak lanjut batch. Backup database dibuat sebelum pembersihan. Aplikasi menolak harga beli 0 pada alur penerimaan, sehingga data baru tidak akan mengulang kondisi faktur bernilai nol.

## 7.5 Prinsip yang Tidak Boleh Dilanggar

1. Tiga role: **OWNER, KASIR, GUDANG**. Jangan menambah role baru.
2. Retur konsumen: **Kasir mencatat → Owner menilai kelayakan → stok hanya kembali jika `LAYAK_JUAL`**.
3. Gudang tidak menangani retur konsumen; Gudang menangani batch, stock opname, blokir, dan disposal.
4. Halaman role lain tidak boleh diakses hanya karena tahu URL; server harus menolak.
5. Perubahan stok harus selalu memiliki catatan transaksi.
6. Jangan mengubah harga historis pada transaksi lama.
7. Jangan menjual batch diblokir atau batch yang kedaluwarsanya ≤ 1 bulan dari tanggal transaksi.
8. Batch yang diblokir tidak boleh menerima stok baru dan tidak boleh diopname.
9. Jumlah retur kumulatif tidak boleh melebihi jumlah yang dibeli pada alokasi yang sama.
10. Jumlah tindak lanjut tidak boleh melebihi sisa stok lapisan penerimaan.
11. Stok tidak boleh negatif.
12. Halaman Kasir hanya menampilkan obat yang memiliki stok boleh dijual.
