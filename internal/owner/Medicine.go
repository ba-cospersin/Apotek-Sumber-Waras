package owner

import (
	"errors"
	"strings"
)

// Error untuk data obat.
var (
	ErrObatTidakDitemukan = errors.New("obat tidak ditemukan")
	ErrKodeObatTerpakai   = errors.New("kode obat sudah terdaftar")
)

// MedicineRow adalah satu baris daftar obat.
// StokMinimum disimpan sebagai teks desimal agar tidak ada pembulatan float.
type MedicineRow struct {
	ID          int64
	Kode        string
	Nama        string
	Kategori    string
	SatuanDasar string
	StokMinimum string // contoh: "100.000"
	IsActive    bool
}

// CreateMedicineInput adalah data mentah dari form tambah obat.
// HargaJual adalah harga satuan dasar; satuan dasar dibuat otomatis (isi = 1).
type CreateMedicineInput struct {
	Kode        string
	Nama        string
	Kategori    string
	SatuanDasar string
	StokMinimum string
	HargaJual   string
}

// UpdateMedicineInput adalah data mentah dari form ubah obat.
// Kode dan satuan dasar tidak dapat diubah setelah obat dibuat.
type UpdateMedicineInput struct {
	Nama        string
	Kategori    string
	StokMinimum string
}

// trimDecimal merapikan angka desimal untuk tampilan: "100.000" menjadi "100".
func trimDecimal(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

// StokMinimumLabel menampilkan stok minimum beserta satuan dasarnya.
func (m MedicineRow) StokMinimumLabel() string {
	return trimDecimal(m.StokMinimum) + " " + m.SatuanDasar
}

// SearchText adalah teks huruf kecil untuk pencarian di sisi klien.
func (m MedicineRow) SearchText() string {
	status := "aktif"
	if !m.IsActive {
		status = "nonaktif"
	}
	return strings.ToLower(m.Kode + " " + m.Nama + " " + m.Kategori + " " + m.SatuanDasar + " " + status)
}
