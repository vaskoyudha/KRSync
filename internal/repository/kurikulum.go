// Pemilik: Fariz — Task 11: repo kurikulum.
// Berkas ini berisi repository kurikulum.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// KurikulumRepo mengelola tabel kurikulum.
type KurikulumRepo struct {
	DB *sql.DB
}

// kolomKurikulum adalah daftar kolom standar untuk SELECT kurikulum.
const kolomKurikulum = "id, kode, nama, tahun_mulai, is_active"

// scanKurikulum memindai satu baris hasil query ke model.Kurikulum.
func scanKurikulum(row interface{ Scan(...any) error }) (model.Kurikulum, error) {
	var k model.Kurikulum
	err := row.Scan(&k.ID, &k.Kode, &k.Nama, &k.TahunMulai, &k.IsActive)
	return k, err
}

// Semua mengembalikan seluruh kurikulum yang belum dihapus.
func (r *KurikulumRepo) Semua(ctx context.Context) ([]model.Kurikulum, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomKurikulum+" FROM kurikulum WHERE deleted_at IS NULL ORDER BY tahun_mulai DESC, kode")
	if err != nil {
		return nil, fmt.Errorf("daftar kurikulum: %w", err)
	}
	defer rows.Close()

	var hasil []model.Kurikulum
	for rows.Next() {
		k, err := scanKurikulum(rows)
		if err != nil {
			return nil, fmt.Errorf("scan kurikulum: %w", err)
		}
		hasil = append(hasil, k)
	}
	return hasil, rows.Err()
}

// CariByID mengambil satu kurikulum berdasarkan id (bila belum dihapus).
func (r *KurikulumRepo) CariByID(ctx context.Context, id int64) (model.Kurikulum, error) {
	k, err := scanKurikulum(r.DB.QueryRowContext(ctx,
		"SELECT "+kolomKurikulum+" FROM kurikulum WHERE id = ? AND deleted_at IS NULL", id))
	if errors.Is(err, sql.ErrNoRows) {
		return k, model.ErrNotFound
	}
	if err != nil {
		return k, fmt.Errorf("cari kurikulum %d: %w", id, err)
	}
	return k, nil
}

// Tambah menyimpan kurikulum baru dan mengembalikan id-nya.
func (r *KurikulumRepo) Tambah(ctx context.Context, k model.Kurikulum) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO kurikulum (kode, nama, tahun_mulai, is_active) VALUES (?, ?, ?, ?)",
		k.Kode, k.Nama, k.TahunMulai, k.IsActive)
	if err != nil {
		return 0, fmt.Errorf("tambah kurikulum: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui data kurikulum yang sudah ada.
func (r *KurikulumRepo) Ubah(ctx context.Context, k model.Kurikulum) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE kurikulum SET kode=?, nama=?, tahun_mulai=?, is_active=?, updated_at=NOW()
		WHERE id=? AND deleted_at IS NULL`,
		k.Kode, k.Nama, k.TahunMulai, k.IsActive, k.ID)
	if err != nil {
		return fmt.Errorf("ubah kurikulum %d: %w", k.ID, err)
	}
	return pastikanAdaBaris(res)
}

// Hapus adalah soft delete.
func (r *KurikulumRepo) Hapus(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE kurikulum SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus kurikulum %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
