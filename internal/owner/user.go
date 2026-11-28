package owner

import (
	"errors"
	"time"
)

var (
	ErrUserTidakDitemukan     = errors.New("Pengguna Tidak Ditemukan")
	ErrUsernameTerpakai       = errors.New("Username Sudah Terdaftar")
	ErrEmailTerpakai          = errors.New("Email Sudah Terdaftar")
	ErrOwnerTerakhir          = errors.New("Sistem Harus Memiliki Minimal Satu Owner Yang Aktif")
	ErrNonaktifkanDiriSendiri = errors.New("Anda Tidak Bisa Nonaktifkan Akun Anda Sendiri")
)

type ValidasiError struct {
	Pesan string
}

func (e *ValidasiError) Error() string { return e.Pesan }

type UserRow struct {
	ID        int64
	Nama      string
	Email     string
	Username  string
	Role      string
	IsActive  bool
	CreatedAt time.Time
}

type NewUser struct {
	Nama         string
	Email        string
	Username     string
	Role         string
	PasswordHash string
}
