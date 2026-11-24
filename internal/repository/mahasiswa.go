package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

type MahasiswaRepo struct {
	DB *sql.DB
}

const kolomMahasiswa = `id, user_id, nim, nama, angkatan, kurikulum_id, COALESCE(dosen_wali_id,0), ips_terakhir`

func scanMahasiswa(row interface{ Scan(...any) error }) (model.Mahasiswa, error) {
	var m model.Mahasiswa
	err := row.Scan(&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Angkatan, &m.KurikulumID, &m.DosenWaliID, &m.IPSTerakhir)
	return m, err
}

func (r *MahasiswaRepo) cariSatu(ctx context.Context, where string, arg int64) (model.Mahasiswa, error) {
	m, err := scanMahasiswa(r.DB.QueryRowContext(ctx,
		"SELECT "+kolomMahasiswa+" FROM mahasiswa WHERE "+where+" = ?", arg))
	if errors.Is(err, sql.ErrNoRows) {
		return m, model.ErrNotFound
	}
	if err != nil {
		return m, fmt.Errorf("cari mahasiswa (%s=%d): %w", where, arg, err)
	}
	return m, nil
}

func (r *MahasiswaRepo) CariByUserID(ctx context.Context, userID int64) (model.Mahasiswa, error) {
	return r.cariSatu(ctx, "user_id", userID)
}

func (r *MahasiswaRepo) CariByID(ctx context.Context, id int64) (model.Mahasiswa, error) {
	return r.cariSatu(ctx, "id", id)
}

func (r *MahasiswaRepo) daftar(ctx context.Context, where string, args ...any) ([]model.Mahasiswa, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomMahasiswa+" FROM mahasiswa "+where+" ORDER BY nim", args...)
	if err != nil {
		return nil, fmt.Errorf("daftar mahasiswa: %w", err)
	}
	defer rows.Close()

	var hasil []model.Mahasiswa
	for rows.Next() {
		m, err := scanMahasiswa(rows)
		if err != nil {
			return nil, fmt.Errorf("scan mahasiswa: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, rows.Err()
}

func (r *MahasiswaRepo) Semua(ctx context.Context) ([]model.Mahasiswa, error) {
	return r.daftar(ctx, "")
}

// Bimbingan mengembalikan mahasiswa yang dibimbing satu dosen wali.
func (r *MahasiswaRepo) Bimbingan(ctx context.Context, dosenID int64) ([]model.Mahasiswa, error) {
	return r.daftar(ctx, "WHERE dosen_wali_id = ?", dosenID)
}

func (r *MahasiswaRepo) UbahIPS(ctx context.Context, id int64, ips float64) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE mahasiswa SET ips_terakhir = ? WHERE id = ?", ips, id)
	if err != nil {
		return fmt.Errorf("ubah ips mahasiswa %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
