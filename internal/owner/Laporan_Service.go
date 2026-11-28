package owner

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/cashier"
)

const (
	layoutTanggal = "2006-01-02"
	ukuranHalaman = 20
	maxRentang    = 366 // hari, sama dengan batas laporan laba kasir
)

// ErrLaporanValidasi dipakai untuk input filter yang tidak valid.
var ErrLaporanValidasi = errors.New("input tidak valid")

// LabaProvider adalah bagian modul kasir yang dipakai laporan laba.
// Perhitungan laba tetap satu sumber (cashier) agar angka dashboard,
// laporan, dan modul kasir tidak berbeda.
type LabaProvider interface {
	LaporanLaba(ctx context.Context, dari, sampai string, limit, offset int) (*cashier.LaporanLaba, error)
}

// LaporanService berisi aturan bisnis laporan. Tidak bergantung pada net/http.
type LaporanService struct {
	Repo *LaporanRepo
	Laba LabaProvider
	Now  func() time.Time
}

func (s *LaporanService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *LaporanService) hariIni() time.Time {
	n := s.now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
}

// StatusBatch menentukan status tampilan batch.
// Urutan prioritas: diblokir, kedaluwarsa, mendekati ED (satu bulan atau kurang), aktif.
// Batas satu bulan sama dengan aturan pembatasan penjualan.
func StatusBatch(statusDB string, tglED, hariIni time.Time) string {
	if statusDB == "DIBLOKIR" {
		return StatusDiblokir
	}
	ed := tanggalSaja(tglED, hariIni.Location())
	if ed.Before(hariIni) {
		return StatusKedaluwarsa
	}
	if !ed.After(hariIni.AddDate(0, 1, 0)) {
		return StatusMendekatiED
	}
	return StatusAktif
}

func tanggalSaja(t time.Time, loc *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func selisihHari(ed, hariIni time.Time) int {
	e := time.Date(ed.Year(), ed.Month(), ed.Day(), 0, 0, 0, 0, time.UTC)
	h := time.Date(hariIni.Year(), hariIni.Month(), hariIni.Day(), 0, 0, 0, 0, time.UTC)
	return int(e.Sub(h).Hours() / 24)
}

// rentang menerjemahkan dari/sampai (inklusif) menjadi [awal, akhir).
// Kosong berarti awal bulan ini sampai hari ini.
func (s *LaporanService) rentang(dari, sampai string) (time.Time, time.Time, error) {
	hari := s.hariIni()
	loc := hari.Location()

	awal := time.Date(hari.Year(), hari.Month(), 1, 0, 0, 0, 0, loc)
	if d := strings.TrimSpace(dari); d != "" {
		t, err := time.ParseInLocation(layoutTanggal, d, loc)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: tanggal awal harus berformat YYYY-MM-DD", ErrLaporanValidasi)
		}
		awal = t
	}
	akhir := hari
	if d := strings.TrimSpace(sampai); d != "" {
		t, err := time.ParseInLocation(layoutTanggal, d, loc)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: tanggal akhir harus berformat YYYY-MM-DD", ErrLaporanValidasi)
		}
		akhir = t
	}
	if akhir.Before(awal) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: tanggal akhir tidak boleh sebelum tanggal awal", ErrLaporanValidasi)
	}
	if akhir.After(awal.AddDate(0, 0, maxRentang-1)) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: rentang tanggal maksimal %d hari", ErrLaporanValidasi, maxRentang)
	}
	return awal, akhir.AddDate(0, 0, 1), nil
}

func halaman(nomor, total int) LaporanHalaman {
	jumlah := (total + ukuranHalaman - 1) / ukuranHalaman
	if jumlah == 0 {
		jumlah = 1
	}
	if nomor < 1 {
		nomor = 1
	}
	if nomor > jumlah {
		nomor = jumlah
	}
	h := LaporanHalaman{Nomor: nomor, Ukuran: ukuranHalaman, Total: total, JumlahHalaman: jumlah}
	if total > 0 {
		h.Dari = (nomor-1)*ukuranHalaman + 1
		h.Sampai = h.Dari + ukuranHalaman - 1
		if h.Sampai > total {
			h.Sampai = total
		}
	}
	return h
}

// Batas mengembalikan indeks potong [a, b) untuk halaman ini.
func (h LaporanHalaman) Batas() (int, int) {
	if h.Total == 0 {
		return 0, 0
	}
	return h.Dari - 1, h.Sampai
}

// Susun menyiapkan seluruh data halaman laporan. Hanya tab aktif yang dimuat.
func (s *LaporanService) Susun(ctx context.Context, f LaporanFilter) (*LaporanPage, error) {
	f.Q = strings.TrimSpace(f.Q)
	switch f.Tab {
	case TabStok, TabExpiry, TabLaba, TabKerugian:
	default:
		f.Tab = TabStok
	}
	if f.Page < 1 {
		f.Page = 1
	}

	awal, akhir, err := s.rentang(f.Dari, f.Sampai)
	data := &LaporanPage{Filter: f}
	if err != nil {
		// Tampilkan pesan, tetapi tetap pakai rentang bawaan agar halaman terbuka.
		data.Error = strings.TrimPrefix(err.Error(), ErrLaporanValidasi.Error()+": ")
		f.Dari, f.Sampai = "", ""
		data.Filter = f
		awal, akhir, _ = s.rentang("", "")
	}
	data.Dari = awal.Format(layoutTanggal)
	data.Sampai = akhir.AddDate(0, 0, -1).Format(layoutTanggal)

	switch f.Tab {
	case TabStok:
		err = s.isiStok(ctx, data)
	case TabExpiry:
		err = s.isiKedaluwarsa(ctx, data)
	case TabLaba:
		err = s.isiLaba(ctx, data)
	case TabKerugian:
		err = s.isiKerugian(ctx, data, awal, akhir)
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *LaporanService) isiStok(ctx context.Context, d *LaporanPage) error {
	semua, err := s.Repo.StokPerBatch(ctx, d.Filter.Q)
	if err != nil {
		return err
	}
	hari := s.hariIni()

	disaring := make([]BarisStok, 0, len(semua))
	for _, b := range semua {
		b.Status = StatusBatch(b.StatusBatch, b.TglKedaluwarsa, hari)
		b.SisaHari = selisihHari(b.TglKedaluwarsa, hari)
		if b.Status == StatusAktif {
			b.StokBisaDijual = b.TotalStok
		}
		if d.Filter.Status != "" && d.Filter.Status != b.Status {
			continue
		}
		disaring = append(disaring, b)
	}

	d.HalamanStok = halaman(d.Filter.Page, len(disaring))
	a, z := d.HalamanStok.Batas()
	d.Stok = disaring[a:z]

	if len(d.Stok) > 0 {
		lapisan, err := s.Repo.LapisanPerBatch(ctx)
		if err != nil {
			return err
		}
		for i := range d.Stok {
			d.Stok[i].Lapisan = lapisan[d.Stok[i].BatchID]
		}
	}
	return nil
}

func (s *LaporanService) isiKedaluwarsa(ctx context.Context, d *LaporanPage) error {
	semua, err := s.Repo.StokPerBatch(ctx, d.Filter.Q)
	if err != nil {
		return err
	}
	hari := s.hariIni()
	batas := hari.AddDate(0, 1, 0)

	daftar := make([]BarisKedaluwarsa, 0)
	var ring RingkasanKedaluwarsa
	for _, b := range semua {
		ed := tanggalSaja(b.TglKedaluwarsa, hari.Location())
		if ed.After(batas) {
			continue
		}
		status := StatusMendekatiED
		if ed.Before(hari) {
			status = StatusKedaluwarsa
		}
		if d.Filter.Status != "" && d.Filter.Status != status {
			continue
		}
		if status == StatusKedaluwarsa {
			ring.JumlahKedaluwarsa++
		} else {
			ring.JumlahMendekati++
		}
		ring.NilaiTerkait += b.NilaiStok
		daftar = append(daftar, BarisKedaluwarsa{
			NamaObat: b.NamaObat, SatuanDasar: b.SatuanDasar, NoBatch: b.NoBatch,
			TglKedaluwarsa: b.TglKedaluwarsa, SisaHari: selisihHari(b.TglKedaluwarsa, hari),
			Stok: b.TotalStok, NilaiStok: b.NilaiStok, Status: status,
		})
	}
	d.RingkasanKedaluwarsa = ring
	d.HalamanKedaluwarsa = halaman(d.Filter.Page, len(daftar))
	a, z := d.HalamanKedaluwarsa.Batas()
	d.Kedaluwarsa = daftar[a:z]
	return nil
}

func (s *LaporanService) isiLaba(ctx context.Context, d *LaporanPage) error {
	offset := (d.Filter.Page - 1) * ukuranHalaman

	lap, err := s.Laba.LaporanLaba(ctx, d.Dari, d.Sampai, ukuranHalaman, offset)
	if err != nil {
		return err
	}
	r := lap.Ringkasan
	d.RingkasanLaba = RingkasanLaba{
		JumlahTransaksi: r.JumlahTransaksi,
		Penjualan:       r.Pendapatan,
		HPP:             r.HPP,
		LabaKotor:       r.LabaKotor,
		LabaRetur:       r.LabaRetur,
		LabaBersih:      r.LabaBersih,
	}
	if r.Pendapatan > 0 {
		d.RingkasanLaba.MarginPersen = r.LabaKotor / r.Pendapatan * 100
	}

	for _, t := range lap.Transaksi {
		d.Laba = append(d.Laba, BarisLaba{
			SaleID: t.SaleID, Tanggal: t.Tanggal, Kasir: t.Kasir,
			Penjualan: t.Pendapatan, HPP: t.HPP, LabaKotor: t.LabaKotor,
			LabaRetur: t.LabaRetur, LabaBersih: t.LabaBersih,
		})
	}

	h := halaman(d.Filter.Page, r.JumlahTransaksi)
	if len(d.Laba) > 0 {
		h.Dari = offset + 1
		h.Sampai = offset + len(d.Laba)
	}
	d.HalamanLaba = h
	return nil
}

func (s *LaporanService) isiKerugian(ctx context.Context, d *LaporanPage, awal, akhir time.Time) error {
	semua, err := s.Repo.Kerugian(ctx, awal, akhir, d.Filter.Q)
	if err != nil {
		return err
	}
	disaring := make([]BarisKerugian, 0, len(semua))
	var ring RingkasanKerugian
	for _, k := range semua {
		if d.Filter.Sumber != "" && d.Filter.Sumber != k.Sumber {
			continue
		}
		ring.JumlahKejadian++
		ring.TotalKerugian += k.NilaiKerugian
		disaring = append(disaring, k)
	}
	d.RingkasanKerugian = ring
	d.HalamanKerugian = halaman(d.Filter.Page, len(disaring))
	a, z := d.HalamanKerugian.Batas()
	d.Kerugian = disaring[a:z]
	return nil
}
