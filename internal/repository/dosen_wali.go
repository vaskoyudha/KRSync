// Pemilik: Fariz — Task 12: repo dosen wali.
// Berkas ini berisi repository data dosen wali.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// DosenWaliRepo mengelola tabel dosen_wali.
type DosenWaliRepo struct {
	DB *sql.DB
}

// CariByUserID mengambil profil dosen wali berdasarkan id user pemilik akun.
func (r *DosenWaliRepo) CariByUserID(ctx context.Context, userID int64) (model.DosenWali, error) {
	var d model.DosenWali
	err := r.DB.QueryRowContext(ctx,
		"SELECT id, user_id, nidn, nama FROM dosen_wali WHERE user_id = ?", userID,
	).Scan(&d.ID, &d.UserID, &d.NIDN, &d.Nama)
	if errors.Is(err, sql.ErrNoRows) {
		return d, model.ErrNotFound
	}
	if err != nil {
		return d, fmt.Errorf("cari dosen wali user %d: %w", userID, err)
	}
	return d, nil
}

// Semua mengembalikan seluruh dosen wali (untuk pilihan form).
func (r *DosenWaliRepo) Semua(ctx context.Context) ([]model.DosenWali, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT id, user_id, nidn, nama FROM dosen_wali ORDER BY nama")
	if err != nil {
		return nil, fmt.Errorf("daftar dosen wali: %w", err)
	}
	defer rows.Close()

	var hasil []model.DosenWali
	for rows.Next() {
		var d model.DosenWali
		if err := rows.Scan(&d.ID, &d.UserID, &d.NIDN, &d.Nama); err != nil {
			return nil, fmt.Errorf("scan dosen wali: %w", err)
		}
		hasil = append(hasil, d)
	}
	return hasil, rows.Err()
}
