package owner

import (
	"context"
	"database/sql"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"

	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,50}$`)

type UserService struct {
	Repo *UserRepo
}

type CreateUserInput struct {
	Nama     string
	Username string
	Email    string
	Role     string
	Password string
}

type UpdateUserInput struct {
	Nama     string
	Email    string
	Role     string
	Password string // kosong = password tidak diubah
}

func validRole(role string) bool {
	switch role {
	case model.RoleOwner, model.RoleCashier, model.RoleWarehouse:
		return true
	}
	return false
}

func normalizeNama(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &ValidasiError{"Nama wajib diisi"}
	}
	if utf8.RuneCountInString(s) > 100 {
		return "", &ValidasiError{"Nama maksimal 100 karakter"}
	}
	return s, nil
}

func normalizeUsername(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if !usernamePattern.MatchString(s) {
		return "", &ValidasiError{"Username 3 sampai 50 karakter, hanya huruf kecil, angka, titik, garis bawah, atau strip"}
	}
	return s, nil
}

func normalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", &ValidasiError{"Email wajib diisi"}
	}
	if utf8.RuneCountInString(s) > 255 {
		return "", &ValidasiError{"Email maksimal 255 karakter"}
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return "", &ValidasiError{"Format email tidak valid"}
	}
	return s, nil
}

func normalizeRole(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !validRole(s) {
		return "", &ValidasiError{"Role harus OWNER, KASIR, atau GUDANG"}
	}
	return s, nil
}

func validatePassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return &ValidasiError{"Password 8 sampai 72 karakter"}
	}
	return nil
}

func (in CreateUserInput) normalize() (CreateUserInput, error) {
	var err error
	if in.Nama, err = normalizeNama(in.Nama); err != nil {
		return in, err
	}
	if in.Username, err = normalizeUsername(in.Username); err != nil {
		return in, err
	}
	if in.Email, err = normalizeEmail(in.Email); err != nil {
		return in, err
	}
	if in.Role, err = normalizeRole(in.Role); err != nil {
		return in, err
	}
	if err = validatePassword(in.Password); err != nil {
		return in, err
	}
	return in, nil
}

func (in UpdateUserInput) normalize() (UpdateUserInput, error) {
	var err error
	if in.Nama, err = normalizeNama(in.Nama); err != nil {
		return in, err
	}
	if in.Email, err = normalizeEmail(in.Email); err != nil {
		return in, err
	}
	if in.Role, err = normalizeRole(in.Role); err != nil {
		return in, err
	}
	if in.Password != "" {
		if strings.TrimSpace(in.Password) == "" {
			return in, &ValidasiError{"Password baru tidak boleh hanya berisi spasi"}
		}
		if err = validatePassword(in.Password); err != nil {
			return in, err
		}
	}
	return in, nil
}

func hasOtherOwner(ownerIDs []int64, userID int64) bool {
	for _, id := range ownerIDs {
		if id != userID {
			return true
		}
	}
	return false
}

func (s *UserService) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.Repo.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *UserService) List(ctx context.Context, search, role string) ([]UserRow, error) {
	search = strings.TrimSpace(search)
	role = strings.ToUpper(strings.TrimSpace(role))
	if role != "" && !validRole(role) {
		return nil, &ValidasiError{"Filter role tidak valid"}
	}
	return s.Repo.List(ctx, search, role)
}

func (s *UserService) Create(ctx context.Context, in CreateUserInput) (int64, error) {
	in, err := in.normalize()
	if err != nil {
		return 0, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	return s.Repo.Create(ctx, NewUser{
		Nama:         in.Nama,
		Username:     in.Username,
		Email:        in.Email,
		PasswordHash: string(hash),
		Role:         in.Role,
	})
}

func (s *UserService) Update(ctx context.Context, id int64, in UpdateUserInput) error {
	in, err := in.normalize()
	if err != nil {
		return err
	}

	var passwordHash string
	if in.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		passwordHash = string(hash)
	}

	return s.inTx(ctx, func(tx *sql.Tx) error {
		owners, err := s.Repo.LockActiveOwnerIDs(ctx, tx)
		if err != nil {
			return err
		}

		target, err := s.Repo.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}

		turunRole := target.IsActive && target.Role == model.RoleOwner && in.Role != model.RoleOwner
		if turunRole && !hasOtherOwner(owners, id) {
			return ErrOwnerTerakhir
		}

		if err := s.Repo.UpdateProfile(ctx, tx, id, in.Nama, in.Email, in.Role); err != nil {
			return err
		}
		if passwordHash == "" {
			return nil
		}
		if err := s.Repo.UpdatePassword(ctx, tx, id, passwordHash); err != nil {
			return err
		}
		// Password berubah: sesi lama tidak boleh tetap aktif.
		return s.Repo.DeleteSessions(ctx, tx, id)
	})
}

func (s *UserService) SetActive(ctx context.Context, actorID, id int64, active bool) error {
	if !active && actorID == id {
		return ErrNonaktifkanDiriSendiri
	}

	return s.inTx(ctx, func(tx *sql.Tx) error {
		owners, err := s.Repo.LockActiveOwnerIDs(ctx, tx)
		if err != nil {
			return err
		}

		target, err := s.Repo.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if target.IsActive == active {
			return nil
		}

		if !active && target.Role == model.RoleOwner && !hasOtherOwner(owners, id) {
			return ErrOwnerTerakhir
		}

		if err := s.Repo.SetActive(ctx, tx, id, active); err != nil {
			return err
		}
		if !active {
			return s.Repo.DeleteSessions(ctx, tx, id)
		}
		return nil
	})
}
