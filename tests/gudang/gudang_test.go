package gudang_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/tests/support"
)

type itemPenerimaan struct {
	ReceiptID int64   `json:"receipt_id"`
	BatchID   int64   `json:"batch_id"`
	QtyDasar  float64 `json:"qty_dasar"`
}

type penerimaanData struct {
	PurchaseID int64            `json:"purchase_id"`
	Total      float64          `json:"total"`
	Items      []itemPenerimaan `json:"items"`
}

type penerimaanResponse struct {
	Data penerimaanData `json:"data"`
}

func TestAlurGudang_PenerimaanOpnameBlokirDanTindakLanjut(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	f := support.NewFixture(t, s.DB)

	expiry := support.TglKadaluarsa(6, 0)
	batchID, receiptID := f.TambahBatch(t, "UTAMA", expiry, "AKTIF", 10, 500)

	gudang := support.Masuk(t, s, aktor.Gudang.Username, aktor.Gudang.Password)
	noFaktur := "FKT-MASUK-" + f.Suffix

	penerimaan := map[string]any{
		"supplier_id": f.SupplierID,
		"no_faktur":   noFaktur,
		"tgl_faktur":  time.Now().Format(support.LayoutTanggal),
		"tgl_terima":  time.Now().Format(support.LayoutTanggal),
		"items": []map[string]any{
			{
				"medicine_id":    f.MedicineID,
				"unit_id":        0,
				"no_batch":       "B-UTAMA-" + f.Suffix,
				"tgl_kadaluarsa": expiry,
				"qty":            5,
				"harga_beli":     600,
			},
		},
	}

	// Sukses: penerimaan menambah lapisan baru pada batch yang sama.
	resp := gudang.PostJSON("/gudang/penerimaan", penerimaan)
	support.HarusStatus(t, resp, http.StatusCreated)
	var masuk penerimaanResponse
	support.BacaJSON(t, resp, &masuk)
	if masuk.Data.Total != 3000 {
		t.Fatalf("total penerimaan = %v, seharusnya 3000", masuk.Data.Total)
	}
	if got := f.QtyReceipt(t, masuk.Data.Items[0].ReceiptID); got != 5 {
		t.Fatalf("qty lapisan baru = %v, seharusnya 5", got)
	}
	if got := f.QtyBatch(t, batchID); got != 15 {
		t.Fatalf("total stok batch = %v, seharusnya 15", got)
	}

	// Gagal: faktur yang sama tidak boleh dicatat dua kali.
	resp = gudang.PostJSON("/gudang/penerimaan", penerimaan)
	support.HarusStatus(t, resp, http.StatusConflict)

	// Gagal: batch diblokir tidak boleh menerima stok baru.
	blockedExpiry := support.TglKadaluarsa(6, 0)
	f.TambahBatch(t, "BLOK", blockedExpiry, "DIBLOKIR", 10, 500)
	resp = gudang.PostJSON("/gudang/penerimaan", map[string]any{
		"supplier_id": f.SupplierID,
		"no_faktur":   "FKT-BLOK-" + f.Suffix,
		"tgl_faktur":  time.Now().Format(support.LayoutTanggal),
		"items": []map[string]any{
			{
				"medicine_id":    f.MedicineID,
				"unit_id":        0,
				"no_batch":       "B-BLOK-" + f.Suffix,
				"tgl_kadaluarsa": blockedExpiry,
				"qty":            1,
				"harga_beli":     500,
			},
		},
	})
	support.HarusStatus(t, resp, http.StatusBadRequest)

	// Sukses: opname selisih kurang 3 (sistem 15, fisik 12).
	resp = gudang.PostForm("/stock-opname", url.Values{
		"batch_id":   {fmt.Sprintf("%d", batchID)},
		"qty_fisik":  {"12"},
		"catatan":    {"Uji sistem: kurang 3"},
		"tgl_opname": {time.Now().Format(support.LayoutTanggal)},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)
	if got := f.QtyBatch(t, batchID); got != 12 {
		t.Fatalf("stok setelah opname = %v, seharusnya 12", got)
	}
	if n := support.Hitung(t, s.DB,
		`SELECT COUNT(*) FROM stock_opname_details sod
		   JOIN stock_opnames so ON so.id = sod.stock_opname_id
		  WHERE so.batch_id = ?`, batchID,
	); n != 1 {
		t.Fatalf("detail penyesuaian opname = %d, seharusnya 1", n)
	}

	// Gagal: tindak lanjut alasan RUSAK wajib setelah batch diblokir.
	resp = gudang.PostForm("/kedaluwarsa/tindak-lanjut", url.Values{
		"batch_receipt_id":     {fmt.Sprintf("%d", receiptID)},
		"jenis":                {"PEMUSNAHAN"},
		"sumber_tindak_lanjut": {"INTERNAL_APOTEK"},
		"alasan":               {"RUSAK"},
		"qty_dasar":            {"1"},
		"nilai_kompensasi":     {"0"},
	})
	support.HarusStatus(t, resp, http.StatusConflict)

	// Sukses: blokir batch.
	resp = gudang.PostForm(fmt.Sprintf("/kedaluwarsa/%d/blokir", batchID), url.Values{
		"alasan":  {"Uji sistem penarikan"},
		"kembali": {"/cek-stok"},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)

	var status string
	if err := s.DB.QueryRow(`SELECT status_batch FROM batches WHERE id = ?`, batchID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "DIBLOKIR" {
		t.Fatalf("status batch = %q, seharusnya DIBLOKIR", status)
	}

	// Gagal: batch diblokir tidak boleh diopname.
	resp = gudang.PostForm("/stock-opname", url.Values{
		"batch_id":  {fmt.Sprintf("%d", batchID)},
		"qty_fisik": {"12"},
	})
	support.HarusStatus(t, resp, http.StatusConflict)

	// Gagal: jumlah tindak lanjut melebihi sisa lapisan.
	resp = gudang.PostForm("/kedaluwarsa/tindak-lanjut", url.Values{
		"batch_receipt_id":     {fmt.Sprintf("%d", receiptID)},
		"jenis":                {"PEMUSNAHAN"},
		"sumber_tindak_lanjut": {"INTERNAL_APOTEK"},
		"alasan":               {"PENARIKAN"},
		"qty_dasar":            {"100"},
		"nilai_kompensasi":     {"0"},
	})
	support.HarusStatus(t, resp, http.StatusConflict)

	// Sukses: pemusnahan 2 unit setelah blokir.
	resp = gudang.PostForm("/kedaluwarsa/tindak-lanjut", url.Values{
		"batch_receipt_id":     {fmt.Sprintf("%d", receiptID)},
		"jenis":                {"PEMUSNAHAN"},
		"sumber_tindak_lanjut": {"INTERNAL_APOTEK"},
		"alasan":               {"PENARIKAN"},
		"qty_dasar":            {"2"},
		"nilai_kompensasi":     {"0"},
		"catatan":              {"Uji sistem"},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)
	if got := f.QtyBatch(t, batchID); got != 10 {
		t.Fatalf("stok setelah pemusnahan = %v, seharusnya 10", got)
	}
	if n := support.Hitung(t, s.DB,
		`SELECT COUNT(*) FROM batch_disposals WHERE batch_receipt_id = ?`, receiptID,
	); n != 1 {
		t.Fatalf("riwayat tindak lanjut = %d, seharusnya 1", n)
	}
}
