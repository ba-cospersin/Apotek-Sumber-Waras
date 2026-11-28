package owner

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type SupplierRepo struct {
	DB *sql.DB
}

func scanSupplier(s scanner) (SupplierRow, error) {
	var row SupplierRow
	var alamat, kontak sql.NullString
	if err := s.Scan(&row.ID, &row.NamaPBF, &alamat, &kontak, &row.JumlahFaktur); err != nil {
		return SupplierRow{}, err
	}
	row.Alamat = alamat.String
	row.Kontak = kontak.String
	return row, nil
}

// nullIfEmpty menyimpan teks kosong sebagai NULL di database.
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// List mengambil semua PBF beserta jumlah fakturnya, diurutkan berdasarkan nama.
func (r *SupplierRepo) List(ctx context.Context) ([]SupplierRow, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.id, s.nama_pbf, s.alamat, s.kontak, COUNT(p.id)
		FROM suppliers s
		LEFT JOIN purchases p ON p.supplier_id = s.id
		GROUP BY s.id, s.nama_pbf, s.alamat, s.kontak
		ORDER BY s.nama_pbf`)
	if err != nil {
		return nil, fmt.Errorf("daftar PBF: %w", err)
	}
	defer rows.Close()

	var list []SupplierRow
	for rows.Next() {
		row, err := scanSupplier(rows)
		if err != nil {
			return nil, fmt.Errorf("baca PBF: %w", err)
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar PBF: %w", err)
	}
	return list, nil
}

// GetByID mengambil satu PBF.
func (r *SupplierRepo) GetByID(ctx context.Context, id int64) (SupplierRow, error) {
	row, err := scanSupplier(r.DB.QueryRowContext(ctx, `
		SELECT s.id, s.nama_pbf, s.alamat, s.kontak, COUNT(p.id)
		FROM suppliers s
		LEFT JOIN purchases p ON p.supplier_id = s.id
		WHERE s.id = ?
		GROUP BY s.id, s.nama_pbf, s.alamat, s.kontak`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return SupplierRow{}, ErrPBFTidakDitemukan
	}
	if err != nil {
		return SupplierRow{}, fmt.Errorf("ambil PBF: %w", err)
	}
	return row, nil
}

// NameExists memeriksa apakah nama PBF sudah dipakai PBF lain.
// excludeID adalah id PBF yang sedang diubah (0 saat membuat baru).
// Perbandingan tidak peka huruf besar/kecil mengikuti collation tabel.
func (r *SupplierRepo) NameExists(ctx context.Context, nama string, excludeID int64) (bool, error) {
	var count int
	err := r.DB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM suppliers WHERE nama_pbf = ? AND id <> ?",
		nama, excludeID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("cek nama PBF: %w", err)
	}
	return count > 0, nil
}

// Create menyimpan PBF baru dan mengembalikan ID-nya.
func (r *SupplierRepo) Create(ctx context.Context, in SupplierInput) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO suppliers (nama_pbf, alamat, kontak) VALUES (?, ?, ?)",
		in.NamaPBF, nullIfEmpty(in.Alamat), nullIfEmpty(in.Kontak))
	if err != nil {
		return 0, fmt.Errorf("tambah PBF: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id PBF baru: %w", err)
	}
	return id, nil
}

// Update mengubah data PBF. Jangan mengandalkan RowsAffected untuk menentukan
// PBF ada atau tidak (MySQL menghitung baris yang berubah); gunakan GetByID.
func (r *SupplierRepo) Update(ctx context.Context, id int64, in SupplierInput) error {
	_, err := r.DB.ExecContext(ctx,
		"UPDATE suppliers SET nama_pbf = ?, alamat = ?, kontak = ? WHERE id = ?",
		in.NamaPBF, nullIfEmpty(in.Alamat), nullIfEmpty(in.Kontak), id)
	if err != nil {
		return fmt.Errorf("ubah PBF: %w", err)
	}
	return nil
}
