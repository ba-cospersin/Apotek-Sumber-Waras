package owner

import "testing"

func TestFormatRupiah(t *testing.T) {
	tests := map[string]string{
		"45000.00":   "Rp45.000",
		"250.00":     "Rp250",
		"0.00":       "Rp0",
		"1250.50":    "Rp1.250,50",
		"85000.00":   "Rp85.000",
		"1000000.00": "Rp1.000.000",
		"999.00":     "Rp999",
		"45000":      "Rp45.000",
	}
	for in, want := range tests {
		if got := formatRupiah(in); got != want {
			t.Errorf("formatRupiah(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCanonicalDecimal(t *testing.T) {
	tests := map[string]string{
		"1":       "1",
		"01":      "1",
		"1.000":   "1",
		"01.000":  "1",
		"10":      "10",
		"0":       "0",
		"0.500":   "0.5",
		"100.250": "100.25",
	}
	for in, want := range tests {
		if got := canonicalDecimal(in); got != want {
			t.Errorf("canonicalDecimal(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsPositiveDecimal(t *testing.T) {
	for _, in := range []string{"1", "0.001", "10", "100.5"} {
		if !isPositiveDecimal(in) {
			t.Errorf("isPositiveDecimal(%q) harus true", in)
		}
	}
	for _, in := range []string{"0", "0.000", "00", "0.0"} {
		if isPositiveDecimal(in) {
			t.Errorf("isPositiveDecimal(%q) harus false", in)
		}
	}
}

func TestCreateUnitInputNormalize(t *testing.T) {
	got, err := CreateUnitInput{NamaSatuan: " Strip ", IsiPerSatuanDasar: "10", HargaJual: "9000"}.normalize()
	if err != nil {
		t.Fatalf("normalize() error = %v", err)
	}
	if got.NamaSatuan != "Strip" {
		t.Errorf("NamaSatuan = %q, want Strip", got.NamaSatuan)
	}

	tests := map[string]CreateUnitInput{
		"nama kosong":  {NamaSatuan: "", IsiPerSatuanDasar: "10", HargaJual: "9000"},
		"isi nol":      {NamaSatuan: "Strip", IsiPerSatuanDasar: "0", HargaJual: "9000"},
		"isi negatif":  {NamaSatuan: "Strip", IsiPerSatuanDasar: "-1", HargaJual: "9000"},
		"harga kosong": {NamaSatuan: "Strip", IsiPerSatuanDasar: "10", HargaJual: ""},
		"harga ribuan": {NamaSatuan: "Strip", IsiPerSatuanDasar: "10", HargaJual: "9.000.000"},
	}
	for name, in := range tests {
		if _, err := in.normalize(); !isValidasi(err) {
			t.Errorf("%s: harus ValidasiError, dapat %v", name, err)
		}
	}
}

func TestUpdateUnitInputNormalize(t *testing.T) {
	if _, err := (UpdateUnitInput{IsiPerSatuanDasar: "10", HargaJual: "9000"}).normalize(); err != nil {
		t.Errorf("input valid ditolak: %v", err)
	}
	if _, err := (UpdateUnitInput{IsiPerSatuanDasar: "0", HargaJual: "9000"}).normalize(); !isValidasi(err) {
		t.Errorf("isi 0 harus ValidasiError, dapat %v", err)
	}
}

func TestUnitLabels(t *testing.T) {
	u := UnitRow{IsiPerSatuanDasar: "100.000", HargaJual: "45000.00", SatuanDasar: "tablet"}
	if got := u.IsiLabel(); got != "100 tablet" {
		t.Errorf("IsiLabel() = %q", got)
	}
	if got := u.HargaLabel(); got != "Rp45.000" {
		t.Errorf("HargaLabel() = %q", got)
	}
}
