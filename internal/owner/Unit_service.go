package owner

import (
	"context"
	"strings"
)

type UnitService struct {
	Repo      *UnitRepo
	Medicines *MedicineRepo
}

func (in CreateUnitInput) normalize() (CreateUnitInput, error) {
	var err error
	if in.NamaSatuan, err = normalizeText("Nama satuan", in.NamaSatuan, 50, true); err != nil {
		return in, err
	}
	if in.IsiPerSatuanDasar, err = normalizeDecimal("Isi per satuan dasar", in.IsiPerSatuanDasar, 12, 3); err != nil {
		return in, err
	}
	if !isPositiveDecimal(in.IsiPerSatuanDasar) {
		return in, &ValidasiError{"Isi per satuan dasar harus lebih dari 0"}
	}
	if in.HargaJual, err = normalizeDecimal("Harga jual", in.HargaJual, 13, 2); err != nil {
		return in, err
	}
	return in, nil
}

func (in UpdateUnitInput) normalize() (UpdateUnitInput, error) {
	var err error
	if in.IsiPerSatuanDasar, err = normalizeDecimal("Isi per satuan dasar", in.IsiPerSatuanDasar, 12, 3); err != nil {
		return in, err
	}
	if !isPositiveDecimal(in.IsiPerSatuanDasar) {
		return in, &ValidasiError{"Isi per satuan dasar harus lebih dari 0"}
	}
	if in.HargaJual, err = normalizeDecimal("Harga jual", in.HargaJual, 13, 2); err != nil {
		return in, err
	}
	return in, nil
}

// ListByMedicine mengembalikan satuan sebuah obat. Obat harus ada.
func (s *UnitService) ListByMedicine(ctx context.Context, medicineID int64) ([]UnitRow, error) {
	if _, err := s.Medicines.GetByID(ctx, s.Medicines.DB, medicineID); err != nil {
		return nil, err
	}
	return s.Repo.ListByMedicine(ctx, medicineID)
}

// Create menambahkan satuan jual baru pada sebuah obat.
func (s *UnitService) Create(ctx context.Context, medicineID int64, in CreateUnitInput) (int64, error) {
	in, err := in.normalize()
	if err != nil {
		return 0, err
	}

	med, err := s.Medicines.GetByID(ctx, s.Medicines.DB, medicineID)
	if err != nil {
		return 0, err
	}

	// Satuan dasar dibuat otomatis saat obat ditambahkan.
	if strings.EqualFold(in.NamaSatuan, med.SatuanDasar) {
		return 0, &ValidasiError{"Satuan dasar sudah ada. Ubah harganya dari daftar satuan."}
	}

	return s.Repo.Insert(ctx, s.Repo.DB, medicineID, in)
}

// Update mengubah isi dan harga satuan. Satuan dasar harus tetap berisi 1.
// Riwayat penjualan aman karena sale_items menyimpan qty_dasar dan
// harga_jual_snapshot saat transaksi.
func (s *UnitService) Update(ctx context.Context, id int64, in UpdateUnitInput) error {
	in, err := in.normalize()
	if err != nil {
		return err
	}

	unit, err := s.Repo.GetByID(ctx, s.Repo.DB, id)
	if err != nil {
		return err
	}
	if unit.IsBase && canonicalDecimal(in.IsiPerSatuanDasar) != "1" {
		return &ValidasiError{"Satuan dasar harus berisi 1"}
	}

	return s.Repo.Update(ctx, s.Repo.DB, id, in)
}

// SetActive mengaktifkan atau menonaktifkan satuan. Satuan dasar tidak boleh
// dinonaktifkan karena obat tidak akan bisa dijual dalam satuan dasarnya.
func (s *UnitService) SetActive(ctx context.Context, id int64, active bool) error {
	unit, err := s.Repo.GetByID(ctx, s.Repo.DB, id)
	if err != nil {
		return err
	}
	if unit.IsActive == active {
		return nil
	}
	if !active && unit.IsBase {
		return ErrSatuanDasarTetapAktif
	}
	return s.Repo.SetActive(ctx, s.Repo.DB, id, active)
}
