package owner

import (
	"strings"
	"testing"
)

func TestSupplierInputNormalize(t *testing.T) {
	valid := SupplierInput{NamaPBF: "  PT Sehat Farma ", Alamat: " Jl. Industri No. 10 ", Kontak: " 024-555-0101 "}
	got, err := valid.normalize()
	if err != nil {
		t.Fatalf("normalize() error = %v", err)
	}
	if got.NamaPBF != "PT Sehat Farma" || got.Alamat != "Jl. Industri No. 10" || got.Kontak != "024-555-0101" {
		t.Errorf("spasi belum dirapikan: %+v", got)
	}

	tests := []struct {
		name string
		in   SupplierInput
	}{
		{"nama kosong", SupplierInput{NamaPBF: "  ", Alamat: "Jl. A"}},
		{"nama terlalu panjang", SupplierInput{NamaPBF: strings.Repeat("a", 151), Alamat: "Jl. A"}},
		{"alamat kosong", SupplierInput{NamaPBF: "PT A", Alamat: ""}},
		{"alamat terlalu panjang", SupplierInput{NamaPBF: "PT A", Alamat: strings.Repeat("a", 501)}},
		{"kontak terlalu panjang", SupplierInput{NamaPBF: "PT A", Alamat: "Jl. A", Kontak: strings.Repeat("1", 51)}},
	}
	for _, tt := range tests {
		if _, err := tt.in.normalize(); !isValidasi(err) {
			t.Errorf("%s: harus ValidasiError, dapat %v", tt.name, err)
		}
	}

	// Kontak boleh kosong.
	if _, err := (SupplierInput{NamaPBF: "PT A", Alamat: "Jl. A"}).normalize(); err != nil {
		t.Errorf("kontak kosong harus diterima: %v", err)
	}
}
