package owner

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type UserRepo struct {
	DB *sql.DB
}

const userColumns = "id, nama, username, email, role, is_active, created_at"

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(s scanner) (UserRow, error) {
	var u UserRow
	err := s.Scan(&u.ID, &u.Nama, &u.Username, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt)
	return u, err
}

func (r *UserRepo) Begin(ctx context.Context) (*sql.Tx, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi: %w", err)
	}
	return tx, nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (r *UserRepo) List(ctx context.Context, search, role string) ([]UserRow, error) {
	query := "SELECT " + userColumns + " FROM users WHERE 1=1"
	var args []any

	if search != "" {
		like := "%" + escapeLike(search) + "%"
		query += " AND (nama LIKE ? OR username LIKE ?"
		args = append(args, like, like)
	}
	if role != "" {
		query += " AND role =?"
		args = append(args, role)
	}
	query += " ORDER BY created_at DESC, id DESC"

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Daftar Pengguna: %w", err)
	}
	defer rows.Close()

	var users []UserRow
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("Baca Pengguna: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Baca Daftar Pengguna: %w", err)
	}
	return users, nil
}

func (r *UserRepo) GetByID(ctx context.Context, q dbtx, id int64) (UserRow, error) {
	row := q.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE id = ?", id)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return UserRow{}, ErrUserTidakDitemukan
	}
	if err != nil {
		return UserRow{}, fmt.Errorf("ambil pengguna: %w", err)
	}
	return u, nil
}

func (r *UserRepo) Create(ctx context.Context, u NewUser) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO users (nama, username, email, password_hash, role)
		VALUES (?, ?, ?, ?, ?)`,
		u.Nama, u.Username, u.Email, u.PasswordHash, u.Role)
	if err != nil {
		return 0, mapDuplicate(err, "tambah pengguna")
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id pengguna baru: %w", err)
	}
	return id, nil
}

func (r *UserRepo) UpdateProfile(ctx context.Context, q dbtx, id int64, nama, email, role string) error {
	_, err := q.ExecContext(ctx,
		"UPDATE users SET nama = ?, email = ?, role = ? WHERE id = ?",
		nama, email, role, id)
	if err != nil {
		return mapDuplicate(err, "ubah pengguna")
	}
	return nil
}

func (r *UserRepo) UpdatePassword(ctx context.Context, q dbtx, id int64, passwordHash string) error {
	if _, err := q.ExecContext(ctx,
		"UPDATE users SET password_hash = ? WHERE id = ?", passwordHash, id); err != nil {
		return fmt.Errorf("ubah password pengguna: %w", err)
	}
	return nil
}

func (r *UserRepo) SetActive(ctx context.Context, q dbtx, id int64, active bool) error {
	if _, err := q.ExecContext(ctx,
		"UPDATE users SET is_active = ? WHERE id = ?", active, id); err != nil {
		return fmt.Errorf("ubah status pengguna: %w", err)
	}
	return nil
}

func (r *UserRepo) DeleteSessions(ctx context.Context, q dbtx, userID int64) error {
	if _, err := q.ExecContext(ctx,
		"DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return fmt.Errorf("hapus session pengguna: %w", err)
	}
	return nil
}

func (r *UserRepo) LockActiveOwnerIDs(ctx context.Context, q dbtx) ([]int64, error) {
	rows, err := q.QueryContext(ctx,
		"SELECT id FROM users WHERE role = 'OWNER' AND is_active = 1 FOR UPDATE")
	if err != nil {
		return nil, fmt.Errorf("kunci owner aktif: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("baca owner aktif: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca owner aktif: %w", err)
	}
	return ids, nil
}

func mapDuplicate(err error, aksi string) error {
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		switch {
		case strings.Contains(me.Message, "uq_users_email"):
			return ErrEmailTerpakai
		case strings.Contains(me.Message, "uq_users_username"):
			return ErrUsernameTerpakai
		}
	}
	return fmt.Errorf("%s: %w", aksi, err)
}
