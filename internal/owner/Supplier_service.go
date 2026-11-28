package owner

import (
	"context"
	"strings"
	"unicode/utf8"
)

type SupplierService struct {
	Repo *SupplierRepo
}

func (in SupplierInput) normalize() (SupplierInput, error) {
	in.NamaPBF = strings.TrimSpace(in.NamaPBF)
	in.Alamat = strings.TrimSpace(in.Alamat)
	in.Kontak = strings.TrimSpace(in.Kontak)

	switch {
	case in.NamaPBF == "":
		return in, &ValidasiError{"Nama PBF wajib diisi"}
	case utf8.RuneCountInString(in.NamaPBF) > 150:
		return in, &ValidasiError{"Nama PBF maksimal 150 karakter"}
	case in.Alamat == "":
		return in, &ValidasiError{"Alamat wajib diisi"}
	case utf8.RuneCountInString(in.Alamat) > 500:
		return in, &ValidasiError{"Alamat maksimal 500 karakter"}
	case utf8.RuneCountInString(in.Kontak) > 50:
		return in, &ValidasiError{"Kontak maksimal 50 karakter"}
	}
	return in, nil
}

// List mengembalikan semua PBF.
func (s *SupplierService) List(ctx context.Context) ([]SupplierRow, error) {
	return s.Repo.List(ctx)
}

// Create menambahkan PBF baru.
func (s *SupplierService) Create(ctx context.Context, in SupplierInput) (int64, error) {
	in, err := in.normalize()
	if err != nil {
		return 0, err
	}

	exists, err := s.Repo.NameExists(ctx, in.NamaPBF, 0)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, ErrNamaPBFTerpakai
	}

	return s.Repo.Create(ctx, in)
}

// Update mengubah data PBF.
func (s *SupplierService) Update(ctx context.Context, id int64, in SupplierInput) error {
	in, err := in.normalize()
	if err != nil {
		return err
	}

	if _, err := s.Repo.GetByID(ctx, id); err != nil {
		return err
	}

	exists, err := s.Repo.NameExists(ctx, in.NamaPBF, id)
	if err != nil {
		return err
	}
	if exists {
		return ErrNamaPBFTerpakai
	}

	return s.Repo.Update(ctx, id, in)
}
