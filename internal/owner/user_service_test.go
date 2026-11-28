package owner

import (
	"errors"
	"strings"
	"testing"
)

func isValidasi(err error) bool {
	var ve *ValidasiError
	return errors.As(err, &ve)
}

func TestNormalizeUsername(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"owner", "owner", false},
		{"  Budi.Santoso ", "budi.santoso", false},
		{"siti_kasir-2", "siti_kasir-2", false},
		{"ab", "", true},                    // terlalu pendek
		{"budi@toko", "", true},             // mengandung @
		{"budi santoso", "", true},          // mengandung spasi
		{strings.Repeat("a", 51), "", true}, // terlalu panjang
		{"", "", true},
	}
	for _, tt := range tests {
		got, err := normalizeUsername(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("normalizeUsername(%q) err = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if err != nil && !isValidasi(err) {
			t.Errorf("normalizeUsername(%q) harus ValidasiError, dapat %T", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("normalizeUsername(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"owner@example.test", "owner@example.test", false},
		{"  Budi@Example.COM ", "budi@example.com", false},
		{"", "", true},
		{"tanpa-at", "", true},
		{"Budi <budi@example.com>", "", true}, // format nama + alamat ditolak
	}
	for _, tt := range tests {
		got, err := normalizeEmail(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("normalizeEmail(%q) err = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("normalizeEmail(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNormalizeRole(t *testing.T) {
	for _, in := range []string{"owner", " Kasir ", "GUDANG"} {
		if _, err := normalizeRole(in); err != nil {
			t.Errorf("normalizeRole(%q) tidak boleh error: %v", in, err)
		}
	}
	for _, in := range []string{"", "ADMIN", "superadmin"} {
		if _, err := normalizeRole(in); err == nil {
			t.Errorf("normalizeRole(%q) harus error", in)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
	}{
		{"1234567", true},                // 7 byte
		{"12345678", false},              // 8 byte
		{strings.Repeat("a", 72), false}, // batas bcrypt
		{strings.Repeat("a", 73), true},  // melebihi 72 byte
	}
	for _, tt := range tests {
		if err := validatePassword(tt.in); (err != nil) != tt.wantErr {
			t.Errorf("validatePassword(len=%d) err = %v, wantErr %v", len(tt.in), err, tt.wantErr)
		}
	}
}

func TestCreateUserInputNormalize(t *testing.T) {
	in := CreateUserInput{
		Nama: "  Budi  ", Username: "Budi.K", Email: "BUDI@Example.com",
		Role: "kasir", Password: "rahasia123",
	}
	got, err := in.normalize()
	if err != nil {
		t.Fatalf("normalize() error = %v", err)
	}
	if got.Nama != "Budi" || got.Username != "budi.k" || got.Email != "budi@example.com" || got.Role != "KASIR" {
		t.Errorf("hasil normalize tidak sesuai: %+v", got)
	}

	in.Password = "pendek"
	if _, err := in.normalize(); !isValidasi(err) {
		t.Errorf("password pendek harus ValidasiError, dapat %v", err)
	}
}

func TestHasOtherOwner(t *testing.T) {
	if hasOtherOwner([]int64{1}, 1) {
		t.Error("hanya satu owner (id 1): tidak ada owner lain")
	}
	if !hasOtherOwner([]int64{1, 2}, 1) {
		t.Error("ada owner id 2 selain id 1")
	}
	if hasOtherOwner(nil, 1) {
		t.Error("daftar kosong: tidak ada owner lain")
	}
}
