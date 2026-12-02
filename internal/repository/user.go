// Pemilik: Vasco — Task 4: repo user.
// Berkas ini berisi repository akun user.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"

	"github.com/vaskoyudha/krsync/internal/model"
)

// UserRepo mengelola tabel users (akun login).
type UserRepo struct {
	DB *sql.DB
}

// Tambah membuat akun user baru; email duplikat dikembalikan sebagai ErrEmailTerpakai.
func (r *UserRepo) Tambah(ctx context.Context, nama, email, hash, role string) error {
	_, err := r.DB.ExecContext(ctx,
		"INSERT INTO users (nama, email, password_hash, role) VALUES (?, ?, ?, ?)",
		nama, email, hash, role)

	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		return model.ErrEmailTerpakai
	}
	if err != nil {
		return fmt.Errorf("tambah user: %w", err)
	}
	return nil
}

// HashByEmail hanya dipakai saat login.
func (r *UserRepo) HashByEmail(ctx context.Context, email string) (int64, string, bool, error) {
	var (
		id     int64
		hash   string
		active bool
	)
	err := r.DB.QueryRowContext(ctx,
		"SELECT id, password_hash, is_active FROM users WHERE email = ?", email,
	).Scan(&id, &hash, &active)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, model.ErrNotFound
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("cari user %s: %w", email, err)
	}
	return id, hash, active, nil
}

// CariByID mengambil user aktif berdasarkan id.
func (r *UserRepo) CariByID(ctx context.Context, id int64) (model.User, error) {
	var u model.User
	err := r.DB.QueryRowContext(ctx,
		"SELECT id, nama, email, role FROM users WHERE id = ? AND is_active = 1", id,
	).Scan(&u.ID, &u.Nama, &u.Email, &u.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("cari user %d: %w", id, err)
	}
	return u, nil
}
