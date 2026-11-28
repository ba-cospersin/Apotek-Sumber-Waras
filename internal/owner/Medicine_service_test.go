package owner

import (
	"strings"
	"testing"
)

func TestNormalizeDecimal(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
	}{
		{"0", false},
		{"100", false},
		{" 9000 ", false},
		{"12.5", false},
		{"12.500", false},
		{"", true},
		{"-5", true},
		{"1,000", true},     // koma ditolak agar tidak salah baca
		{"9.000.000", true}, // pemisah ribuan ditolak
		{"abc", true},
		{"12.", true},
		{".5", true},
		{"12.5555", true},       // lebih dari 3 desimal
		{"1234567890123", true}, // lebih dari 12 digit
	}
	for _, tt := range tests {
		_, err := normalizeDecimal("Angka", tt.in, 12, 3)
		if (err != nil) != tt.wantErr {
			t.Errorf("normalizeDecimal(%q) err = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err != nil && !isValidasi(err) {
			t.Errorf("normalizeDecimal(%q) harus ValidasiError", tt.in)
		}
	}

	// Harga: maksimal 2 desimal.
	if _, err := normalizeDecimal("Harga", "100.50", 13, 2); err != nil {
		t.Errorf("harga 100.50 harus diterima: %v", err)
	}
	if _, err := normalizeDecimal("Harga", "100.505", 13, 2); err == nil {
		t.Error("harga dengan 3 desimal harus ditolak")
	}
}

func TestNormalizeKode(t *testing.T) {
	got, err := normalizeKode("  par001 ")
	if err != nil || got != "PAR001" {
		t.Errorf("normalizeKode = %q, %v; want PAR001", got, err)
	}
	for _, in := range []string{"", "A", "PAR 001", "PAR/001", strings.Repeat("A", 51)} {
		if _, err := normalizeKode(in); err == nil {
			t.Errorf("normalizeKode(%q) harus error", in)
		}
	}
}

func TestCreateMedicineInputNormalize(t *testing.T) {
	in := CreateMedicineInput{
		Kode: "par001", Nama: "  Paracetamol 500 mg ", Kategori: " Analgesik ",
		SatuanDasar: " tablet ", StokMinimum: "100", HargaJual: "1000",
	}
	got, err := in.normalize()
	if err != nil {
		t.Fatalf("normalize() error = %v", err)
	}
	if got.Kode != "PAR001" || got.Nama != "Paracetamol 500 mg" || got.Kategori != "Analgesik" || got.SatuanDasar != "tablet" {
		t.Errorf("hasil normalize tidak sesuai: %+v", got)
	}

	// Kategori boleh kosong.
	in.Kategori = ""
	if _, err := in.normalize(); err != nil {
		t.Errorf("kategori kosong harus diterima: %v", err)
	}

	// Nama, satuan dasar, stok minimum, dan harga wajib.
	for name, mutate := range map[string]func(*CreateMedicineInput){
		"nama kosong":   func(c *CreateMedicineInput) { c.Nama = "" },
		"satuan kosong": func(c *CreateMedicineInput) { c.SatuanDasar = " " },
		"stok kosong":   func(c *CreateMedicineInput) { c.StokMinimum = "" },
		"harga negatif": func(c *CreateMedicineInput) { c.HargaJual = "-1" },
	} {
		c := in
		c.Kategori = "Analgesik"
		mutate(&c)
		if _, err := c.normalize(); !isValidasi(err) {
			t.Errorf("%s: harus ValidasiError, dapat %v", name, err)
		}
	}
}

func TestTrimDecimalDanLabel(t *testing.T) {
	tests := map[string]string{"100.000": "100", "2.500": "2.5", "0.000": "0", "50": "50", "0.125": "0.125"}
	for in, want := range tests {
		if got := trimDecimal(in); got != want {
			t.Errorf("trimDecimal(%q) = %q, want %q", in, got, want)
		}
	}

	m := MedicineRow{StokMinimum: "100.000", SatuanDasar: "tablet"}
	if got := m.StokMinimumLabel(); got != "100 tablet" {
		t.Errorf("StokMinimumLabel() = %q", got)
	}
}
