package owner

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

type MedicineRepo struct {
	DB *sql.DB
}

const medicineColumns = "id, kode, nama, kategori, satuan_dasar, stok_minimum, is_active"

func scanMedicine(s scanner) (MedicineRow, error) {
	var m MedicineRow
	var kategori sql.NullString
	err := s.Scan(&m.ID, &m.Kode, &m.Nama, &kategori, &m.SatuanDasar, &m.StokMinimum, &m.IsActive)
	if err != nil {
		return MedicineRow{}, err
	}
	m.Kategori = kategori.String
	return m, nil
}

// Begin memulai transaksi (dipakai saat obat dan satuan dasar dibuat bersamaan).
func (r *MedicineRepo) Begin(ctx context.Context) (*sql.Tx, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi: %w", err)
	}
	return tx, nil
}

// List mengambil semua obat (aktif dan nonaktif), diurutkan berdasarkan nama.
func (r *MedicineRepo) List(ctx context.Context) ([]MedicineRow, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+medicineColumns+" FROM medicines ORDER BY nama")
	if err != nil {
		return nil, fmt.Errorf("daftar obat: %w", err)
	}
	defer rows.Close()

	var list []MedicineRow
	for rows.Next() {
		m, err := scanMedicine(rows)
		if err != nil {
			return nil, fmt.Errorf("baca obat: %w", err)
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar obat: %w", err)
	}
	return list, nil
}

// Categories mengambil kategori yang sudah dipakai (untuk saran dan filter).
func (r *MedicineRepo) Categories(ctx context.Context) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT DISTINCT kategori FROM medicines
		WHERE kategori IS NOT NULL AND kategori <> ''
		ORDER BY kategori`)
	if err != nil {
		return nil, fmt.Errorf("daftar kategori: %w", err)
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, fmt.Errorf("baca kategori: %w", err)
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar kategori: %w", err)
	}
	return list, nil
}

// GetByID mengambil satu obat.
func (r *MedicineRepo) GetByID(ctx context.Context, q dbtx, id int64) (MedicineRow, error) {
	m, err := scanMedicine(q.QueryRowContext(ctx,
		"SELECT "+medicineColumns+" FROM medicines WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return MedicineRow{}, ErrObatTidakDitemukan
	}
	if err != nil {
		return MedicineRow{}, fmt.Errorf("ambil obat: %w", err)
	}
	return m, nil
}

// Create menyimpan obat baru (aktif) dan mengembalikan ID-nya.
func (r *MedicineRepo) Create(ctx context.Context, q dbtx, in CreateMedicineInput) (int64, error) {
	res, err := q.ExecContext(ctx, `
		INSERT INTO medicines (kode, nama, kategori, satuan_dasar, stok_minimum)
		VALUES (?, ?, ?, ?, ?)`,
		in.Kode, in.Nama, nullIfEmpty(in.Kategori), in.SatuanDasar, in.StokMinimum)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 && strings.Contains(me.Message, "uq_medicines_kode") {
			return 0, ErrKodeObatTerpakai
		}
		return 0, fmt.Errorf("tambah obat: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id obat baru: %w", err)
	}
	return id, nil
}

// InsertBaseUnit membuat satuan dasar obat: namanya sama dengan satuan dasar
// dan isi per satuan dasar selalu 1.
func (r *MedicineRepo) InsertBaseUnit(ctx context.Context, q dbtx, medicineID int64, nama, harga string) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO medicine_units (medicine_id, nama_satuan, isi_per_satuan_dasar, harga_jual)
		VALUES (?, ?, 1, ?)`,
		medicineID, nama, harga)
	if err != nil {
		return fmt.Errorf("tambah satuan dasar: %w", err)
	}
	return nil
}

// Update mengubah nama, kategori, dan stok minimum.
func (r *MedicineRepo) Update(ctx context.Context, q dbtx, id int64, in UpdateMedicineInput) error {
	_, err := q.ExecContext(ctx,
		"UPDATE medicines SET nama = ?, kategori = ?, stok_minimum = ? WHERE id = ?",
		in.Nama, nullIfEmpty(in.Kategori), in.StokMinimum, id)
	if err != nil {
		return fmt.Errorf("ubah obat: %w", err)
	}
	return nil
}

// SetActive mengaktifkan atau menonaktifkan obat.
func (r *MedicineRepo) SetActive(ctx context.Context, q dbtx, id int64, active bool) error {
	if _, err := q.ExecContext(ctx,
		"UPDATE medicines SET is_active = ? WHERE id = ?", active, id); err != nil {
		return fmt.Errorf("ubah status obat: %w", err)
	}
	return nil
}
