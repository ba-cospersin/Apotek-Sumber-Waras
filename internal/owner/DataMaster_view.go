package owner

import (
	"strconv"
	"strings"
)

// Method di bawah dipakai langsung oleh template data master.
// Isinya hanya pemformatan tampilan, bukan aturan bisnis.

// DialogID adalah id dialog yang perlu dibuka lagi setelah aksi gagal.
func (p DataMasterPage) DialogID() string {
	id := strconv.FormatInt(p.EditID, 10)
	switch p.FormMode {
	case modeObatTambah:
		return "medicine-dialog"
	case modeObatUbah:
		return "medicine-edit-" + id
	case modeSatuanTambah:
		return "unit-dialog"
	case modeSatuanUbah:
		return "unit-edit-" + id
	case modePBFTambah:
		return "supplier-dialog"
	case modePBFUbah:
		return "supplier-edit-" + id
	default:
		return ""
	}
}

// StokMinimumInput adalah stok minimum untuk isian form: "100.000" menjadi "100".
func (m MedicineRow) StokMinimumInput() string { return trimDecimal(m.StokMinimum) }

// IsiInput adalah isi per satuan dasar untuk isian form.
func (u UnitRow) IsiInput() string { return trimDecimal(u.IsiPerSatuanDasar) }

// HargaInput adalah harga jual untuk isian form: "45000.00" menjadi "45000".
func (u UnitRow) HargaInput() string { return trimDecimal(u.HargaJual) }

// SearchText adalah teks huruf kecil untuk pencarian di sisi klien.
func (s SupplierRow) SearchText() string {
	return strings.ToLower(s.NamaPBF + " " + s.Alamat + " " + s.Kontak)
}
