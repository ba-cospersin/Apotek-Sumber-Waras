package cashier_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/tests/support"
)

type satuanHTTP struct {
	ID                int64   `json:"id"`
	Nama              string  `json:"nama"`
	IsiPerSatuanDasar float64 `json:"isi_per_satuan_dasar"`
	HargaJual         float64 `json:"harga_jual"`
}

type obatHTTP struct {
	ID           int64        `json:"id"`
	Kode         string       `json:"kode"`
	StokTersedia float64      `json:"stok_tersedia"`
	Satuan       []satuanHTTP `json:"satuan"`
}

type daftarObatHTTP struct {
	Data []obatHTTP `json:"data"`
}

type transaksiHTTP struct {
	SaleID      int64   `json:"sale_id"`
	Total       float64 `json:"total"`
	JumlahBayar float64 `json:"jumlah_bayar"`
	Kembalian   float64 `json:"kembalian"`
}

type transaksiResponseHTTP struct {
	Data transaksiHTTP `json:"data"`
}

type returHTTP struct {
	ReturID         int64   `json:"retur_id"`
	QtyDasar        float64 `json:"qty_dasar"`
	NilaiRefund     float64 `json:"nilai_refund"`
	StatusKelayakan string  `json:"status_kelayakan"`
	StokDitambah    bool    `json:"stok_ditambah"`
}

type returResponseHTTP struct {
	Data returHTTP `json:"data"`
}

func TestAlurKasir_JualReturDanKelayakan(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	f := support.NewFixture(t, s.DB)

	_, receiptID := f.TambahBatch(t, "UTAMA", support.TglKadaluarsa(6, 0), "AKTIF", 20, 500)

	kasir := support.Masuk(t, s, aktor.Kasir.Username, aktor.Kasir.Password)

	// Sukses: pencarian hanya mengembalikan obat yang punya stok boleh dijual.
	resp := kasir.Get("/kasir/obat?q=" + url.QueryEscape(f.Kode))
	support.HarusStatus(t, resp, http.StatusOK)
	var daftar daftarObatHTTP
	support.BacaJSON(t, resp, &daftar)
	if len(daftar.Data) != 1 || daftar.Data[0].StokTersedia != 20 {
		t.Fatalf("hasil pencarian = %+v, seharusnya 1 obat dengan stok 20", daftar.Data)
	}

	// Sukses: penjualan tunai 2 tablet.
	resp = kasir.PostJSON("/kasir/transaksi", map[string]any{
		"metode_bayar": "TUNAI",
		"jumlah_bayar": 10000,
		"items":        []map[string]any{{"unit_id": f.UnitTablet, "qty": 2}},
	})
	support.HarusStatus(t, resp, http.StatusCreated)
	var trx transaksiResponseHTTP
	support.BacaJSON(t, resp, &trx)
	if trx.Data.Total != 2000 || trx.Data.Kembalian != 8000 {
		t.Fatalf("total/kembalian = %v/%v, seharusnya 2000/8000", trx.Data.Total, trx.Data.Kembalian)
	}
	if got := f.QtyReceipt(t, receiptID); got != 18 {
		t.Fatalf("stok setelah penjualan = %v, seharusnya 18", got)
	}

	if resp := kasir.Get(fmt.Sprintf("/kasir/struk/%d", trx.Data.SaleID)); resp.StatusCode != http.StatusOK {
		t.Fatalf("struk penjualan status %d, seharusnya 200", resp.StatusCode)
	}

	// Gagal: pembayaran tunai kurang dari total.
	resp = kasir.PostJSON("/kasir/transaksi", map[string]any{
		"metode_bayar": "TUNAI",
		"jumlah_bayar": 500,
		"items":        []map[string]any{{"unit_id": f.UnitTablet, "qty": 1}},
	})
	support.HarusStatus(t, resp, http.StatusBadRequest)

	// Gagal: qty melebihi stok yang boleh dijual.
	resp = kasir.PostJSON("/kasir/transaksi", map[string]any{
		"metode_bayar": "TUNAI",
		"jumlah_bayar": 999000,
		"items":        []map[string]any{{"unit_id": f.UnitTablet, "qty": 999}},
	})
	support.HarusStatus(t, resp, http.StatusConflict)
	if got := f.QtyReceipt(t, receiptID); got != 18 {
		t.Fatalf("stok setelah transaksi gagal = %v, seharusnya tetap 18", got)
	}

	var sibID int64
	if err := s.DB.QueryRow(
		`SELECT sib.id
		   FROM sale_item_batches sib
		   JOIN sale_items si ON si.id = sib.sale_item_id
		  WHERE si.sale_id = ?`, trx.Data.SaleID,
	).Scan(&sibID); err != nil {
		t.Fatalf("cari alokasi batch penjualan: %v", err)
	}

	// Sukses: retur 1 tablet tersimpan menunggu pemeriksaan.
	resp = kasir.PostJSON("/retur", map[string]any{
		"sale_item_batch_id": sibID,
		"qty_dasar":          1,
		"jenis_pengembalian": "SALAH_MEMBELI",
		"alasan":             "Uji sistem",
		"kondisi_obat":       "Utuh",
	})
	support.HarusStatus(t, resp, http.StatusCreated)
	var retur returResponseHTTP
	support.BacaJSON(t, resp, &retur)
	if retur.Data.StatusKelayakan != "MENUNGGU_PEMERIKSAAN" || retur.Data.StokDitambah {
		t.Fatalf("retur baru = %+v, seharusnya menunggu dan stok belum ditambah", retur.Data)
	}
	if got := f.QtyReceipt(t, receiptID); got != 18 {
		t.Fatalf("stok setelah retur menunggu = %v, seharusnya tetap 18", got)
	}

	// Gagal: retur melebihi sisa (sisa 1).
	resp = kasir.PostJSON("/retur", map[string]any{
		"sale_item_batch_id": sibID,
		"qty_dasar":          2,
		"jenis_pengembalian": "SALAH_MEMBELI",
		"alasan":             "Melebihi sisa",
		"kondisi_obat":       "Utuh",
	})
	support.HarusStatus(t, resp, http.StatusBadRequest)

	// Gagal: kasir tidak berhak menilai kelayakan.
	resp = kasir.PostJSON(fmt.Sprintf("/retur/%d/kelayakan", retur.Data.ReturID), map[string]string{
		"status_kelayakan": "LAYAK_JUAL",
	})
	support.HarusStatus(t, resp, http.StatusForbidden)

	// Sukses: Owner menetapkan layak jual, stok kembali 1.
	owner := support.Masuk(t, s, aktor.Owner.Username, aktor.Owner.Password)
	resp = owner.PostJSON(fmt.Sprintf("/retur/%d/kelayakan", retur.Data.ReturID), map[string]string{
		"status_kelayakan": "LAYAK_JUAL",
	})
	support.HarusStatus(t, resp, http.StatusOK)
	var hasil returResponseHTTP
	support.BacaJSON(t, resp, &hasil)
	if hasil.Data.StatusKelayakan != "LAYAK_JUAL" || !hasil.Data.StokDitambah {
		t.Fatalf("hasil kelayakan = %+v, seharusnya layak jual dan stok ditambah", hasil.Data)
	}
	if got := f.QtyReceipt(t, receiptID); got != 19 {
		t.Fatalf("stok setelah layak jual = %v, seharusnya 19", got)
	}

	// Gagal: keputusan kelayakan hanya boleh sekali.
	resp = owner.PostJSON(fmt.Sprintf("/retur/%d/kelayakan", retur.Data.ReturID), map[string]string{
		"status_kelayakan": "TIDAK_LAYAK_JUAL",
	})
	support.HarusStatus(t, resp, http.StatusConflict)
}

func TestAlurKasir_MenyembunyikanObatTanpaStokBolehDijual(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	f := support.NewFixture(t, s.DB)

	f.TambahBatch(t, "DEKAT", support.TglKadaluarsa(0, 20), "AKTIF", 10, 500)
	f.TambahBatch(t, "BLOK", support.TglKadaluarsa(6, 0), "DIBLOKIR", 5, 500)

	kasir := support.Masuk(t, s, aktor.Kasir.Username, aktor.Kasir.Password)
	resp := kasir.Get("/kasir/obat?q=" + url.QueryEscape(f.Kode))
	support.HarusStatus(t, resp, http.StatusOK)
	var daftar daftarObatHTTP
	support.BacaJSON(t, resp, &daftar)
	if len(daftar.Data) != 0 {
		t.Fatalf("obat tanpa stok boleh dijual seharusnya tidak tampil, dapat %d", len(daftar.Data))
	}

	f.TambahBatch(t, "AMAN", support.TglKadaluarsa(6, 0), "AKTIF", 5, 500)

	resp = kasir.Get("/kasir/obat?q=" + url.QueryEscape(f.Kode))
	support.HarusStatus(t, resp, http.StatusOK)
	support.BacaJSON(t, resp, &daftar)
	if len(daftar.Data) != 1 || daftar.Data[0].StokTersedia != 5 {
		t.Fatalf("obat dengan stok aman = %+v, seharusnya 1 obat dengan stok 5", daftar.Data)
	}
}
