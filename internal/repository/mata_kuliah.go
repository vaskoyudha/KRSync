// Pemilik: Fariz — Task 11: repo mata kuliah.
// Berkas ini berisi repository mata kuliah.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// MataKuliahRepo mengelola tabel mata_kuliah.
type MataKuliahRepo struct {
	DB *sql.DB
}

// kolomMK adalah daftar kolom standar untuk SELECT mata kuliah.
const kolomMK = "id, kurikulum_id, kode, nama, sks, semester_ke"

// scanMK memindai satu baris hasil query ke model.MataKuliah.
func scanMK(row interface{ Scan(...any) error }) (model.MataKuliah, error) {
	var m model.MataKuliah
	err := row.Scan(&m.ID, &m.KurikulumID, &m.Kode, &m.Nama, &m.SKS, &m.SemesterKe)
	return m, err
}

// Semua mengembalikan MK yang belum dihapus. kurikulumID = 0 berarti semua kurikulum.
func (r *MataKuliahRepo) Semua(ctx context.Context, kurikulumID int64) ([]model.MataKuliah, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+kolomMK+` FROM mata_kuliah
		WHERE deleted_at IS NULL AND (? = 0 OR kurikulum_id = ?)
		ORDER BY kurikulum_id, semester_ke, kode`, kurikulumID, kurikulumID)
	if err != nil {
		return nil, fmt.Errorf("daftar mata kuliah: %w", err)
	}
	defer rows.Close()

	var hasil []model.MataKuliah
	for rows.Next() {
		m, err := scanMK(rows)
		if err != nil {
			return nil, fmt.Errorf("scan mata kuliah: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, rows.Err()
}

// CariByID mengambil satu mata kuliah berdasarkan id (bila belum dihapus).
func (r *MataKuliahRepo) CariByID(ctx context.Context, id int64) (model.MataKuliah, error) {
	m, err := scanMK(r.DB.QueryRowContext(ctx,
		"SELECT "+kolomMK+" FROM mata_kuliah WHERE id = ? AND deleted_at IS NULL", id))
	if errors.Is(err, sql.ErrNoRows) {
		return m, model.ErrNotFound
	}
	if err != nil {
		return m, fmt.Errorf("cari mata kuliah %d: %w", id, err)
	}
	return m, nil
}

// Tambah menyimpan mata kuliah baru dan mengembalikan id-nya.
func (r *MataKuliahRepo) Tambah(ctx context.Context, m model.MataKuliah) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO mata_kuliah (kurikulum_id, kode, nama, sks, semester_ke)
		VALUES (?, ?, ?, ?, ?)`,
		m.KurikulumID, m.Kode, m.Nama, m.SKS, m.SemesterKe)
	if err != nil {
		return 0, fmt.Errorf("tambah mata kuliah: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui data mata kuliah yang sudah ada.
func (r *MataKuliahRepo) Ubah(ctx context.Context, m model.MataKuliah) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE mata_kuliah SET kurikulum_id=?, kode=?, nama=?, sks=?, semester_ke=?, updated_at=NOW()
		WHERE id=? AND deleted_at IS NULL`,
		m.KurikulumID, m.Kode, m.Nama, m.SKS, m.SemesterKe, m.ID)
	if err != nil {
		return fmt.Errorf("ubah mata kuliah %d: %w", m.ID, err)
	}
	return pastikanAdaBaris(res)
}

// Hapus adalah soft delete.
func (r *MataKuliahRepo) Hapus(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE mata_kuliah SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus mata kuliah %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
