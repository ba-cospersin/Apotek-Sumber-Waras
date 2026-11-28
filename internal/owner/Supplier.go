package owner

import "errors"

// Error untuk data PBF (pemasok).
var (
	ErrPBFTidakDitemukan = errors.New("PBF tidak ditemukan")
	ErrNamaPBFTerpakai   = errors.New("nama PBF sudah terdaftar")
)

// SupplierRow adalah satu baris daftar PBF.
type SupplierRow struct {
	ID           int64
	NamaPBF      string
	Alamat       string
	Kontak       string
	JumlahFaktur int // jumlah faktur penerimaan dari PBF ini
}

// SupplierInput adalah data mentah dari form tambah atau ubah PBF.
type SupplierInput struct {
	NamaPBF string
	Alamat  string
	Kontak  string
}
