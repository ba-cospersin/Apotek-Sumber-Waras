package owner

import (
	"testing"
	"time"
)

func TestInisial(t *testing.T) {
	tests := map[string]string{
		"Budi Santoso, S.Farm": "BS",
		"Ahmad Fauzi":          "AF",
		"owner":                "O",
		"  siti  rahmawati ":   "SR",
		"":                     "?",
	}
	for nama, want := range tests {
		if got := (UserRow{Nama: nama}).Inisial(); got != want {
			t.Errorf("Inisial(%q) = %q, want %q", nama, got, want)
		}
	}
}

func TestDibuatLabel(t *testing.T) {
	u := UserRow{CreatedAt: time.Date(2025, time.August, 5, 10, 0, 0, 0, time.UTC)}
	if got := u.DibuatLabel(); got != "05 Agu 2025" {
		t.Errorf("DibuatLabel() = %q, want %q", got, "05 Agu 2025")
	}
}

func TestLabelDanClassRole(t *testing.T) {
	tests := []struct{ role, label, class string }{
		{"OWNER", "Owner", "owner"},
		{"KASIR", "Kasir", "cashier"},
		{"GUDANG", "Gudang", "warehouse"},
	}
	for _, tt := range tests {
		u := UserRow{Role: tt.role}
		if u.LabelRole() != tt.label || u.ClassRole() != tt.class {
			t.Errorf("role %s: label=%q class=%q", tt.role, u.LabelRole(), u.ClassRole())
		}
	}
}
