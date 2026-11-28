package owner

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// Method di bawah dipakai langsung oleh template (misalnya {{.Inisial}}).
// Isinya hanya pemformatan tampilan, bukan aturan bisnis.

var bulanSingkat = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Inisial mengambil huruf pertama dari dua kata pertama nama (untuk avatar).
func (u UserRow) Inisial() string {
	words := strings.Fields(u.Nama)
	if len(words) == 0 {
		return "?"
	}
	first, _ := utf8.DecodeRuneInString(words[0])
	out := string(first)
	if len(words) > 1 {
		second, _ := utf8.DecodeRuneInString(words[1])
		out += string(second)
	}
	return strings.ToUpper(out)
}

// LabelRole adalah label role di tabel: Owner, Kasir, atau Gudang.
func (u UserRow) LabelRole() string {
	switch u.Role {
	case model.RoleCashier:
		return "Kasir"
	case model.RoleWarehouse:
		return "Gudang"
	default:
		return "Owner"
	}
}

// ClassRole adalah nama class CSS untuk badge role.
func (u UserRow) ClassRole() string {
	switch u.Role {
	case model.RoleCashier:
		return "cashier"
	case model.RoleWarehouse:
		return "warehouse"
	default:
		return "owner"
	}
}

// DibuatLabel menampilkan tanggal pembuatan, contoh: "12 Agu 2025".
func (u UserRow) DibuatLabel() string {
	t := u.CreatedAt
	return fmt.Sprintf("%02d %s %d", t.Day(), bulanSingkat[int(t.Month())-1], t.Year())
}

// SearchText adalah teks huruf kecil untuk pencarian di sisi klien.
func (u UserRow) SearchText() string {
	status := "aktif"
	if !u.IsActive {
		status = "nonaktif"
	}
	return strings.ToLower(u.Nama + " " + u.Username + " " + u.Email + " " + u.LabelRole() + " " + status)
}
