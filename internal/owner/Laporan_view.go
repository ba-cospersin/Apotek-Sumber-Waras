package owner

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Method di file ini hanya memformat tampilan untuk template. Tidak ada aturan bisnis.

var bulanLaporan = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Rupiah memformat angka menjadi "Rp1.234.567" (dibulatkan ke rupiah penuh).
func LapRupiah(v float64) string {
	neg := v < 0
	n := int64(math.Round(math.Abs(v)))
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg && n != 0 {
		return "−Rp" + b.String()
	}
	return "Rp" + b.String()
}

// Jumlah memformat kuantitas: bilangan bulat tanpa desimal, selain itu maksimal 3 desimal.
func LapJumlah(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	s := strconv.FormatFloat(v, 'f', 3, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(strings.Replace(s, ".", ",", 1), ",")
}

// Tanggal memformat "15 Des 2027".
func LapTanggal(t time.Time) string {
	return fmt.Sprintf("%02d %s %d", t.Day(), bulanLaporan[t.Month()-1], t.Year())
}

// TanggalJam memformat "07 Nov 2026, 14:20".
func LapTanggalJam(t time.Time) string {
	return LapTanggal(t) + t.Format(", 15:04")
}

// NoTransaksi memakai format yang sama dengan struk: TRX-YYYYMMDD-NNNN.
func LapNoTransaksi(t time.Time, id int64) string {
	return fmt.Sprintf("TRX-%s-%04d", t.Format("20060102"), id)
}

// SisaWaktu menjelaskan jarak ke tanggal kedaluwarsa.
func LapSisaWaktu(hari int) string {
	switch {
	case hari < 0:
		return fmt.Sprintf("Kedaluwarsa %d hari lalu", -hari)
	case hari == 0:
		return "Kedaluwarsa hari ini"
	case hari < 60:
		return fmt.Sprintf("%d hari lagi", hari)
	case hari < 365:
		return fmt.Sprintf("%d bulan lagi", hari/30)
	default:
		return fmt.Sprintf("%d tahun %d bulan lagi", hari/365, (hari%365)/30)
	}
}

// Label status batch untuk UI.
func LapLabelStatus(s string) string {
	switch s {
	case StatusDiblokir:
		return "Diblokir"
	case StatusKedaluwarsa:
		return "Kedaluwarsa"
	case StatusMendekatiED:
		return "Mendekati ED"
	default:
		return "Aktif"
	}
}

// ClassStatus mengembalikan class CSS yang sudah ada di laporan.css.
func LapClassStatus(s string) string {
	switch s {
	case StatusDiblokir:
		return "blocked"
	case StatusKedaluwarsa:
		return "expired"
	case StatusMendekatiED:
		return "warning"
	default:
		return "active"
	}
}

func LapLabelSumber(s string) string {
	switch s {
	case "PEMUSNAHAN":
		return "Pemusnahan"
	case "RETUR_PBF":
		return "Retur PBF"
	default:
		return "Retur Tidak Layak"
	}
}

func LapClassSumber(s string) string {
	if s == "PEMUSNAHAN" {
		return "danger"
	}
	return "warning"
}

// --- BarisStok ---

func (b BarisStok) Inisial() string {
	for _, r := range b.NamaObat {
		return strings.ToUpper(string(r))
	}
	return "?"
}
func (b BarisStok) TglED() string       { return LapTanggal(b.TglKedaluwarsa) }
func (b BarisStok) Sisa() string        { return LapSisaWaktu(b.SisaHari) }
func (b BarisStok) LabelStatus() string { return LapLabelStatus(b.Status) }
func (b BarisStok) ClassStatus() string { return LapClassStatus(b.Status) }
func (b BarisStok) Total() string       { return LapJumlah(b.TotalStok) + " " + b.SatuanDasar }
func (b BarisStok) BisaDijual() string  { return LapJumlah(b.StokBisaDijual) + " " + b.SatuanDasar }
func (b BarisStok) Nilai() string       { return LapRupiah(b.NilaiStok) }

func (l LapisanStok) Tgl() string   { return LapTanggal(l.TanggalTerima) }
func (l LapisanStok) Harga() string { return LapRupiah(l.HargaBeli) }

// QtyDengan memformat sisa lapisan bersama satuan dasar batch.
func (l LapisanStok) QtyDengan(satuan string) string { return LapJumlah(l.QtySisa) + " " + satuan }

// --- BarisKedaluwarsa ---

func (b BarisKedaluwarsa) TglED() string       { return LapTanggal(b.TglKedaluwarsa) }
func (b BarisKedaluwarsa) Sisa() string        { return LapSisaWaktu(b.SisaHari) }
func (b BarisKedaluwarsa) LabelStatus() string { return LapLabelStatus(b.Status) }
func (b BarisKedaluwarsa) ClassStatus() string { return LapClassStatus(b.Status) }
func (b BarisKedaluwarsa) StokLabel() string   { return LapJumlah(b.Stok) + " " + b.SatuanDasar }
func (b BarisKedaluwarsa) prioritas() (string, string) {
	if b.Status == StatusKedaluwarsa {
		return "Kritis", "danger"
	}
	return "Tinggi", "warning"
}
func (b BarisKedaluwarsa) PrioritasLabel() string { l, _ := b.prioritas(); return l }
func (b BarisKedaluwarsa) PrioritasClass() string { _, c := b.prioritas(); return c }

func (r RingkasanKedaluwarsa) Nilai() string { return LapRupiah(r.NilaiTerkait) }

// --- Laba ---

func (b BarisLaba) NoTrx() string       { return LapNoTransaksi(b.Tanggal, b.SaleID) }
func (b BarisLaba) Waktu() string       { return LapTanggalJam(b.Tanggal) }
func (b BarisLaba) PenjualanRp() string { return LapRupiah(b.Penjualan) }
func (b BarisLaba) HPPRp() string       { return LapRupiah(b.HPP) }
func (b BarisLaba) KotorRp() string     { return LapRupiah(b.LabaKotor) }
func (b BarisLaba) BersihRp() string    { return LapRupiah(b.LabaBersih) }

// ReturRp menampilkan pengurang laba retur, atau "–" bila tidak ada.
func (b BarisLaba) ReturRp() string {
	if b.LabaRetur == 0 {
		return "–"
	}
	return "−" + LapRupiah(math.Abs(b.LabaRetur))
}

func (r RingkasanLaba) PenjualanRp() string { return LapRupiah(r.Penjualan) }
func (r RingkasanLaba) HPPRp() string       { return LapRupiah(r.HPP) }
func (r RingkasanLaba) KotorRp() string     { return LapRupiah(r.LabaKotor) }
func (r RingkasanLaba) BersihRp() string    { return LapRupiah(r.LabaBersih) }
func (r RingkasanLaba) ReturRp() string     { return LapRupiah(math.Abs(r.LabaRetur)) }
func (r RingkasanLaba) Margin() string {
	return strings.Replace(strconv.FormatFloat(r.MarginPersen, 'f', 1, 64), ".", ",", 1) + "%"
}

// --- Kerugian ---

func (k BarisKerugian) Tgl() string          { return LapTanggal(k.Tanggal) }
func (k BarisKerugian) QtyLabel() string     { return LapJumlah(k.Qty) + " " + k.SatuanDasar }
func (k BarisKerugian) HargaRp() string      { return LapRupiah(k.HargaBeli) }
func (k BarisKerugian) KompensasiRp() string { return LapRupiah(k.Kompensasi) }
func (k BarisKerugian) NilaiRp() string      { return LapRupiah(k.NilaiKerugian) }
func (k BarisKerugian) SumberLabel() string  { return LapLabelSumber(k.Sumber) }
func (k BarisKerugian) SumberClass() string  { return LapClassSumber(k.Sumber) }

func (r RingkasanKerugian) TotalRp() string { return LapRupiah(r.TotalKerugian) }

// --- Navigasi ---

// TabURL membuat link ke tab lain dengan mempertahankan rentang tanggal.
func (p LaporanPage) TabURL(tab string) string {
	v := url.Values{}
	v.Set("tab", tab)
	if p.Filter.Dari != "" {
		v.Set("dari", p.Filter.Dari)
	}
	if p.Filter.Sampai != "" {
		v.Set("sampai", p.Filter.Sampai)
	}
	return laporanPath + "?" + v.Encode()
}

// PageURL membuat link ke halaman tertentu dengan mempertahankan semua filter.
func (p LaporanPage) PageURL(page int) string {
	v := url.Values{}
	v.Set("tab", p.Filter.Tab)
	if p.Filter.Q != "" {
		v.Set("q", p.Filter.Q)
	}
	if p.Filter.Status != "" {
		v.Set("status", p.Filter.Status)
	}
	if p.Filter.Sumber != "" {
		v.Set("sumber", p.Filter.Sumber)
	}
	if p.Filter.Dari != "" {
		v.Set("dari", p.Filter.Dari)
	}
	if p.Filter.Sampai != "" {
		v.Set("sampai", p.Filter.Sampai)
	}
	v.Set("page", strconv.Itoa(page))
	return laporanPath + "?" + v.Encode()
}

// LaporanHalaman aktif untuk tab saat ini.
func (p LaporanPage) Pager() LaporanHalaman {
	switch p.Filter.Tab {
	case TabExpiry:
		return p.HalamanKedaluwarsa
	case TabLaba:
		return p.HalamanLaba
	case TabKerugian:
		return p.HalamanKerugian
	default:
		return p.HalamanStok
	}
}

func (h LaporanHalaman) Ada() bool     { return h.Total > 0 }
func (h LaporanHalaman) Prev() int     { return h.Nomor - 1 }
func (h LaporanHalaman) Next() int     { return h.Nomor + 1 }
func (h LaporanHalaman) AdaPrev() bool { return h.Nomor > 1 }
func (h LaporanHalaman) AdaNext() bool { return h.Nomor < h.JumlahHalaman }

// Nomor halaman yang ditampilkan (maksimal 5 di sekitar halaman aktif).
func (h LaporanHalaman) Daftar() []int {
	awal, akhir := h.Nomor-2, h.Nomor+2
	if awal < 1 {
		awal = 1
	}
	if akhir > h.JumlahHalaman {
		akhir = h.JumlahHalaman
	}
	out := make([]int, 0, 5)
	for i := awal; i <= akhir; i++ {
		out = append(out, i)
	}
	return out
}
