package owner

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

type UnitRepo struct {
	DB *sql.DB
}

// unitSelect mengambil satuan beserta penanda satuan dasar. Perbandingan nama
// memakai collation tabel, sama dengan aturan unik (medicine_id, nama_satuan).
const unitSelect = `
	SELECT u.id, u.medicine_id, u.nama_satuan, u.isi_per_satuan_dasar, u.harga_jual,
	       u.is_active, (u.nama_satuan = m.satuan_dasar), m.satuan_dasar
	FROM medicine_units u
	JOIN medicines m ON m.id = u.medicine_id`

func scanUnit(s scanner) (UnitRow, error) {
	var u UnitRow
	err := s.Scan(&u.ID, &u.MedicineID, &u.NamaSatuan, &u.IsiPerSatuanDasar, &u.HargaJual,
		&u.IsActive, &u.IsBase, &u.SatuanDasar)
	return u, err
}

// ListByMedicine mengambil semua satuan sebuah obat, dari isi terbesar.
func (r *UnitRepo) ListByMedicine(ctx context.Context, medicineID int64) ([]UnitRow, error) {
	rows, err := r.DB.QueryContext(ctx,
		unitSelect+" WHERE u.medicine_id = ? ORDER BY u.isi_per_satuan_dasar DESC, u.nama_satuan",
		medicineID)
	if err != nil {
		return nil, fmt.Errorf("daftar satuan: %w", err)
	}
	defer rows.Close()

	var list []UnitRow
	for rows.Next() {
		u, err := scanUnit(rows)
		if err != nil {
			return nil, fmt.Errorf("baca satuan: %w", err)
		}
		list = append(list, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar satuan: %w", err)
	}
	return list, nil
}

// GetByID mengambil satu satuan.
func (r *UnitRepo) GetByID(ctx context.Context, q dbtx, id int64) (UnitRow, error) {
	u, err := scanUnit(q.QueryRowContext(ctx, unitSelect+" WHERE u.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return UnitRow{}, ErrSatuanTidakDitemukan
	}
	if err != nil {
		return UnitRow{}, fmt.Errorf("ambil satuan: %w", err)
	}
	return u, nil
}

// Insert menyimpan satuan baru (aktif) dan mengembalikan ID-nya.
func (r *UnitRepo) Insert(ctx context.Context, q dbtx, medicineID int64, in CreateUnitInput) (int64, error) {
	res, err := q.ExecContext(ctx, `
		INSERT INTO medicine_units (medicine_id, nama_satuan, isi_per_satuan_dasar, harga_jual)
		VALUES (?, ?, ?, ?)`,
		medicineID, in.NamaSatuan, in.IsiPerSatuanDasar, in.HargaJual)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 && strings.Contains(me.Message, "uq_medicine_units_medicine_name") {
			return 0, ErrSatuanTerpakai
		}
		return 0, fmt.Errorf("tambah satuan: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id satuan baru: %w", err)
	}
	return id, nil
}

// Update mengubah isi per satuan dasar dan harga jual.
func (r *UnitRepo) Update(ctx context.Context, q dbtx, id int64, in UpdateUnitInput) error {
	_, err := q.ExecContext(ctx,
		"UPDATE medicine_units SET isi_per_satuan_dasar = ?, harga_jual = ? WHERE id = ?",
		in.IsiPerSatuanDasar, in.HargaJual, id)
	if err != nil {
		return fmt.Errorf("ubah satuan: %w", err)
	}
	return nil
}

// SetActive mengaktifkan atau menonaktifkan satuan.
func (r *UnitRepo) SetActive(ctx context.Context, q dbtx, id int64, active bool) error {
	if _, err := q.ExecContext(ctx,
		"UPDATE medicine_units SET is_active = ? WHERE id = ?", active, id); err != nil {
		return fmt.Errorf("ubah status satuan: %w", err)
	}
	return nil
}
