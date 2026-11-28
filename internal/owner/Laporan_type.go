package owner

import "time"

// Nama tab pada halaman laporan.
const (
	TabStok     = "stock"
	TabExpiry   = "expiry"
	TabLaba     = "profit"
	TabKerugian = "loss"
)

// Status batch yang dihitung saat laporan dibuat.
const (
	StatusAktif       = "AKTIF"
	StatusMendekatiED = "MENDEKATI_ED"
	StatusDiblokir    = "DIBLOKIR"
	StatusKedaluwarsa = "KEDALUWARSA"
)

// Filter adalah parameter query halaman laporan.
type LaporanFilter struct {
	Tab    string
	Q      string // cari obat / no. batch / no. transaksi
	Status string // filter status (tab stok dan kedaluwarsa)
	Sumber string // filter sumber (tab kerugian)
	Dari   string // YYYY-MM-DD, inklusif
	Sampai string // YYYY-MM-DD, inklusif
	Page   int    // mulai dari 1
}

// LapisanStok adalah satu lapisan penerimaan pada sebuah batch.
type LapisanStok struct {
	NoFaktur      string
	TanggalTerima time.Time
	QtySisa       float64
	HargaBeli     float64
}

// BarisStok adalah satu batch pada laporan stok per batch.
type BarisStok struct {
	BatchID        int64
	KodeObat       string
	NamaObat       string
	SatuanDasar    string
	NoBatch        string
	TglKedaluwarsa time.Time
	StatusBatch    string // AKTIF / DIBLOKIR (dari database)
	AlasanBlokir   string
	Status         string // status hasil perhitungan (lihat konstanta Status*)
	SisaHari       int    // negatif bila sudah kedaluwarsa
	TotalStok      float64
	StokBisaDijual float64
	NilaiStok      float64
	Lapisan        []LapisanStok
}

// BarisKedaluwarsa adalah satu batch pada laporan mendekati kedaluwarsa.
type BarisKedaluwarsa struct {
	NamaObat       string
	SatuanDasar    string
	NoBatch        string
	TglKedaluwarsa time.Time
	SisaHari       int
	Stok           float64
	NilaiStok      float64
	Status         string
}

// RingkasanKedaluwarsa adalah kartu ringkasan tab kedaluwarsa.
type RingkasanKedaluwarsa struct {
	JumlahMendekati   int
	JumlahKedaluwarsa int
	NilaiTerkait      float64
}

// BarisLaba adalah satu transaksi pada laporan laba kotor.
type BarisLaba struct {
	SaleID     int64
	Tanggal    time.Time
	Kasir      string
	Penjualan  float64
	HPP        float64
	LabaKotor  float64
	LabaRetur  float64 // pengurang laba akibat retur
	LabaBersih float64
}

// RingkasanLaba adalah kartu ringkasan tab laba.
type RingkasanLaba struct {
	JumlahTransaksi int
	Penjualan       float64
	HPP             float64
	LabaKotor       float64
	LabaRetur       float64
	LabaBersih      float64
	MarginPersen    float64
}

// BarisKerugian adalah satu kejadian kerugian persediaan.
type BarisKerugian struct {
	Tanggal       time.Time
	NamaObat      string
	SatuanDasar   string
	NoBatch       string
	Sumber        string // PEMUSNAHAN / RETUR_PBF / RETUR_TIDAK_LAYAK
	Qty           float64
	HargaBeli     float64
	Kompensasi    float64
	NilaiKerugian float64
}

// RingkasanKerugian adalah kartu ringkasan tab kerugian.
type RingkasanKerugian struct {
	JumlahKejadian int
	TotalKerugian  float64
}

// LaporanHalaman menyimpan info pagination.
type LaporanHalaman struct {
	Nomor         int
	Ukuran        int
	Total         int
	Dari          int // nomor baris pertama pada halaman (1-based), 0 bila kosong
	Sampai        int
	JumlahHalaman int
}

// LaporanPage adalah data yang dikirim ke template sebagai .Data.
type LaporanPage struct {
	Filter LaporanFilter
	Dari   string
	Sampai string

	Stok        []BarisStok
	HalamanStok LaporanHalaman

	Kedaluwarsa          []BarisKedaluwarsa
	RingkasanKedaluwarsa RingkasanKedaluwarsa
	HalamanKedaluwarsa   LaporanHalaman

	Laba          []BarisLaba
	RingkasanLaba RingkasanLaba
	HalamanLaba   LaporanHalaman

	Kerugian          []BarisKerugian
	RingkasanKerugian RingkasanKerugian
	HalamanKerugian   LaporanHalaman

	Error string
}
