# Konvensi Folder `tests/`

Tes dipisahkan berdasarkan tingkat pengujian dan fitur/role.

## 1. Tes unit di `internal/**`

Berkas `*_test.go` di dalam `internal/` adalah **white-box unit test**:

- berada pada paket yang sama dengan kode yang diuji;
- boleh mengakses fungsi, tipe, atau helper yang tidak diekspor;
- tidak membuka koneksi database dan tidak menjalankan HTTP server.

Contoh: `internal/cashier/hitung_test.go`, `internal/owner/Medicine_service_test.go`, `internal/warehouse/service_test.go`.

## 2. Tes black-box dan sistem di `tests/**`

| Folder | Cakupan | Kondisi gagal yang diuji |
|---|---|---|
| `tests/support/` | Helper bersama: database uji, aplikasi + HTTP server, login cookie, fixture obat/PBF/faktur/batch, akun uji per role. Bukan berkas tes. | — |
| `tests/akses/` | Login username/email, matriks 12 halaman × 3 role, akses API per role. | Password salah, akun tidak ada, role tidak berhak (`403`). |
| `tests/cashier/` | FEFO, hitung/konversi, integrasi database, dan alur HTTP kasir. | Pembayaran kurang, stok tidak cukup, retur melebihi sisa, kasir menilai kelayakan, kelayakan dua kali. |
| `tests/owner/` | Dashboard, empat tab laporan, data master, manajemen pengguna, reset password. | Kode obat duplikat, nama PBF duplikat, username duplikat, password lama, akun nonaktif. |
| `tests/gudang/` | Penerimaan, cek stok, opname, blokir, tindak lanjut. | Faktur duplikat, penerimaan ke batch diblokir, opname batch diblokir, tindak lanjut tanpa blokir, qty melebihi sisa. |
| `tests/halaman/` | Kontrak route, header, profil, render template Data Master. | Route non-GET, URL lama, halaman tanpa sesi. |

Setiap skenario sukses dan gagal berada dalam satu berkas fitur agar mudah dibaca. Tes yang membutuhkan database memakai akun dan fixture unik per tes, sehingga beberapa paket tes dapat berjalan paralel tanpa saling menghapus session.

## Menjalankan

### Arti `ASW` dan `ASW_INTEGRASI`

**ASW** adalah singkatan dari **Apotek Sumber Waras**, nama apotek yang menjadi studi kasus proyek ini. Awalan `ASW_` dipakai agar nama environment variable tidak bentrok dengan proyek lain.

`ASW_INTEGRASI=1` adalah sakelar (flag) yang menandakan bahwa tes integrasi dan tes sistem boleh dijalankan. Tes tersebut membuat dan menghapus data di database, sehingga:

- tanpa `ASW_INTEGRASI=1`, tes database otomatis **dilewati** agar database demo aman;
- dengan `ASW_INTEGRASI=1`, `DB_NAME` **wajib** berakhiran `_test`, misalnya `proyek_pemweb_test`;
- tes tidak akan pernah memakai database `proyek_pemweb` yang dipakai aplikasi sehari-hari.

Tes unit dan tes halaman:

```bash
go test ./...
go vet ./...
```

Tes integrasi dan tes sistem **hanya berjalan** jika `ASW_INTEGRASI=1` dan `DB_NAME` berakhiran `_test`:

```bash
ASW_INTEGRASI=1 DB_NAME=proyek_pemweb_test go test ./tests/... -v -count=1
```

Di PowerShell:

```powershell
$env:ASW_INTEGRASI='1'
$env:DB_NAME='proyek_pemweb_test'
go test ./tests/... -v -count=1
```

Gunakan database uji terpisah (clone dari database demo), bukan `proyek_pemweb` yang dipakai aplikasi. Setiap fixture menghapus datanya kembali melalui `t.Cleanup`.
