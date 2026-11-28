package owner

import (
	"errors"
	"testing"
	"time"
)

var hariUji = time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)

func TestLaporanStatusBatch(t *testing.T) {
	tests := []struct {
		nama, db string
		ed       time.Time
		want     string
	}{
		{"aktif", "AKTIF", hariUji.AddDate(0, 0, 90), StatusAktif},
		{"tepat satu bulan", "AKTIF", hariUji.AddDate(0, 1, 0), StatusMendekatiED},
		{"lewat satu bulan", "AKTIF", hariUji.AddDate(0, 1, 1), StatusAktif},
		{"hariUji ini", "AKTIF", hariUji, StatusMendekatiED},
		{"kemarin", "AKTIF", hariUji.AddDate(0, 0, -1), StatusKedaluwarsa},
		{"diblokir menang", "DIBLOKIR", hariUji.AddDate(0, 0, -10), StatusDiblokir},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			if got := StatusBatch(tc.db, tc.ed, hariUji); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestLapRupiah(t *testing.T) {
	cases := map[float64]string{0: "Rp0", 500: "Rp500", 1234567: "Rp1.234.567", -35000: "−Rp35.000", 99999.6: "Rp100.000"}
	for in, want := range cases {
		if got := LapRupiah(in); got != want {
			t.Errorf("LapRupiah(%v) = %s, want %s", in, got, want)
		}
	}
}

func TestLapJumlah(t *testing.T) {
	if LapJumlah(450) != "450" || LapJumlah(2.5) != "2,5" || LapJumlah(0.125) != "0,125" {
		t.Fatalf("format jumlah salah: %s %s %s", LapJumlah(450), LapJumlah(2.5), LapJumlah(0.125))
	}
}

func TestLaporanHalaman(t *testing.T) {
	h := halaman(1, 45)
	if h.JumlahHalaman != 3 || h.Dari != 1 || h.Sampai != 20 {
		t.Fatalf("halaman 1 salah: %+v", h)
	}
	h = halaman(9, 45) // melewati batas, dijepit ke halaman terakhir
	if h.Nomor != 3 || h.Dari != 41 || h.Sampai != 45 {
		t.Fatalf("halaman terakhir salah: %+v", h)
	}
	if a, z := halaman(1, 0).Batas(); a != 0 || z != 0 {
		t.Fatalf("batas data kosong salah: %d %d", a, z)
	}
}

func TestLaporanRentang(t *testing.T) {
	s := &LaporanService{Now: func() time.Time { return hariUji }}

	awal, akhir, err := s.rentang("", "")
	if err != nil || !awal.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) ||
		!akhir.Equal(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("rentang bawaan salah: %v %v %v", awal, akhir, err)
	}
	for _, c := range [][2]string{{"x", ""}, {"2026-11-10", "2026-11-01"}, {"2025-01-01", "2026-11-01"}} {
		if _, _, err := s.rentang(c[0], c[1]); !errors.Is(err, ErrLaporanValidasi) {
			t.Errorf("rentang %v seharusnya ErrLaporanValidasi, dapat %v", c, err)
		}
	}
}
