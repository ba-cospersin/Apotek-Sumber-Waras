package owner

import (
	"errors"
	"strings"
)

// Error untuk satuan jual dan harga.
var (
	ErrSatuanTidakDitemukan  = errors.New("satuan tidak ditemukan")
	ErrSatuanTerpakai        = errors.New("nama satuan sudah ada pada obat ini")
	ErrSatuanDasarTetapAktif = errors.New("satuan dasar tidak dapat dinonaktifkan")
)

// UnitRow adalah satu baris satuan jual milik sebuah obat.
// IsiPerSatuanDasar dan HargaJual disimpan sebagai teks desimal (tanpa float).
type UnitRow struct {
	ID                int64
	MedicineID        int64
	NamaSatuan        string
	IsiPerSatuanDasar string // contoh: "100.000"
	HargaJual         string // contoh: "45000.00"
	IsActive          bool
	IsBase            bool   // true bila ini satuan dasar obat
	SatuanDasar       string // nama satuan dasar obat, untuk label
}

// CreateUnitInput adalah data mentah dari form tambah satuan.
type CreateUnitInput struct {
	NamaSatuan        string
	IsiPerSatuanDasar string
	HargaJual         string
}

// UpdateUnitInput adalah data mentah dari form ubah satuan.
// Nama satuan tidak dapat diubah.
type UpdateUnitInput struct {
	IsiPerSatuanDasar string
	HargaJual         string
}

// IsiLabel menampilkan isi per satuan dasar, contoh: "100 tablet".
func (u UnitRow) IsiLabel() string {
	return trimDecimal(u.IsiPerSatuanDasar) + " " + u.SatuanDasar
}

// HargaLabel menampilkan harga dalam rupiah, contoh: "Rp45.000".
func (u UnitRow) HargaLabel() string {
	return formatRupiah(u.HargaJual)
}

// formatRupiah mengubah "45000.00" menjadi "Rp45.000" dan "1250.50" menjadi "Rp1.250,50".
func formatRupiah(s string) string {
	intPart, frac, _ := strings.Cut(s, ".")
	if intPart == "" {
		intPart = "0"
	}

	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}

	out := "Rp" + b.String()
	if strings.Trim(frac, "0") != "" {
		out += "," + frac
	}
	return out
}

// canonicalDecimal membuang nol di depan dan nol desimal di belakang
// sehingga "01.000" dan "1" sama-sama menjadi "1".
func canonicalDecimal(s string) string {
	intPart, frac, _ := strings.Cut(s, ".")
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}
	frac = strings.TrimRight(frac, "0")
	if frac == "" {
		return intPart
	}
	return intPart + "." + frac
}

// isPositiveDecimal melaporkan apakah angka desimal bernilai lebih dari nol.
func isPositiveDecimal(s string) bool {
	return strings.Trim(s, "0.") != ""
}
