package owner

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"unicode/utf8"
)

type MedicineService struct {
	Repo *MedicineRepo
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// normalizeDecimal memvalidasi angka desimal tak negatif. Hanya digit dan satu
// titik desimal yang diterima. Koma dan pemisah ribuan sengaja ditolak agar
// "1,000" tidak terbaca sebagai 1 tanpa disadari (ini menyangkut uang).
func normalizeDecimal(label, s string, maxInt, maxFrac int) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &ValidasiError{label + " wajib diisi"}
	}

	intPart, frac, hasDot := strings.Cut(s, ".")
	valid := allDigits(intPart) && len(intPart) <= maxInt
	if hasDot {
		valid = valid && allDigits(frac) && len(frac) <= maxFrac
	}
	if !valid {
		return "", &ValidasiError{label + " harus berupa angka tanpa pemisah ribuan (desimal dengan titik)"}
	}
	return s, nil
}

func normalizeKode(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return "", &ValidasiError{"Kode obat wajib diisi"}
	}
	if utf8.RuneCountInString(s) < 2 || utf8.RuneCountInString(s) > 50 {
		return "", &ValidasiError{"Kode obat 2 sampai 50 karakter"}
	}
	for _, r := range s {
		ok := (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-'
		if !ok {
			return "", &ValidasiError{"Kode obat hanya boleh huruf, angka, titik, garis bawah, atau strip"}
		}
	}
	return s, nil
}

func normalizeText(label, s string, max int, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" && required {
		return "", &ValidasiError{label + " wajib diisi"}
	}
	if utf8.RuneCountInString(s) > max {
		return "", &ValidasiError{label + " maksimal " + strconv.Itoa(max) + " karakter"}
	}
	return s, nil
}

func (in CreateMedicineInput) normalize() (CreateMedicineInput, error) {
	var err error
	if in.Kode, err = normalizeKode(in.Kode); err != nil {
		return in, err
	}
	if in.Nama, err = normalizeText("Nama obat", in.Nama, 150, true); err != nil {
		return in, err
	}
	if in.Kategori, err = normalizeText("Kategori", in.Kategori, 100, false); err != nil {
		return in, err
	}
	if in.SatuanDasar, err = normalizeText("Satuan dasar", in.SatuanDasar, 50, true); err != nil {
		return in, err
	}
	if in.StokMinimum, err = normalizeDecimal("Stok minimum", in.StokMinimum, 12, 3); err != nil {
		return in, err
	}
	if in.HargaJual, err = normalizeDecimal("Harga jual", in.HargaJual, 13, 2); err != nil {
		return in, err
	}
	return in, nil
}

func (in UpdateMedicineInput) normalize() (UpdateMedicineInput, error) {
	var err error
	if in.Nama, err = normalizeText("Nama obat", in.Nama, 150, true); err != nil {
		return in, err
	}
	if in.Kategori, err = normalizeText("Kategori", in.Kategori, 100, false); err != nil {
		return in, err
	}
	if in.StokMinimum, err = normalizeDecimal("Stok minimum", in.StokMinimum, 12, 3); err != nil {
		return in, err
	}
	return in, nil
}

// runInTx menjalankan fn di dalam satu transaksi dan membatalkannya bila gagal.
func runInTx(ctx context.Context, repo *MedicineRepo, fn func(tx *sql.Tx) error) error {
	tx, err := repo.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// List mengembalikan semua obat.
func (s *MedicineService) List(ctx context.Context) ([]MedicineRow, error) {
	return s.Repo.List(ctx)
}

// Categories mengembalikan kategori yang sudah dipakai.
func (s *MedicineService) Categories(ctx context.Context) ([]string, error) {
	return s.Repo.Categories(ctx)
}

// Create menambahkan obat beserta satuan dasarnya dalam satu transaksi.
// Satuan dasar bernama sama dengan satuan dasar obat dan berisi 1.
func (s *MedicineService) Create(ctx context.Context, in CreateMedicineInput) (int64, error) {
	in, err := in.normalize()
	if err != nil {
		return 0, err
	}

	var id int64
	err = runInTx(ctx, s.Repo, func(tx *sql.Tx) error {
		var err error
		id, err = s.Repo.Create(ctx, tx, in)
		if err != nil {
			return err
		}
		return s.Repo.InsertBaseUnit(ctx, tx, id, in.SatuanDasar, in.HargaJual)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Update mengubah nama, kategori, dan stok minimum.
func (s *MedicineService) Update(ctx context.Context, id int64, in UpdateMedicineInput) error {
	in, err := in.normalize()
	if err != nil {
		return err
	}
	if _, err := s.Repo.GetByID(ctx, s.Repo.DB, id); err != nil {
		return err
	}
	return s.Repo.Update(ctx, s.Repo.DB, id, in)
}

// SetActive mengaktifkan atau menonaktifkan obat. Obat nonaktif tidak boleh
// dijual atau diterima; riwayat transaksinya tetap utuh.
func (s *MedicineService) SetActive(ctx context.Context, id int64, active bool) error {
	m, err := s.Repo.GetByID(ctx, s.Repo.DB, id)
	if err != nil {
		return err
	}
	if m.IsActive == active {
		return nil
	}
	return s.Repo.SetActive(ctx, s.Repo.DB, id, active)
}
