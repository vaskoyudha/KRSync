// Pemilik: Fariz — Task 11: repo semester.
// Berkas ini berisi repository semester (periode akademik).
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// SemesterRepo mengelola tabel semester.
type SemesterRepo struct {
	DB *sql.DB
}

// kolomSemester adalah daftar kolom standar untuk SELECT semester.
// Tanggal diformat ke YYYY-MM-DD agar mudah ditampilkan/diparsing.
const kolomSemester = `id, tahun_ajaran, periode, status_periode,
	DATE_FORMAT(tanggal_mulai,'%Y-%m-%d'), DATE_FORMAT(tanggal_selesai,'%Y-%m-%d')`

// scanSemester memindai satu baris hasil query ke model.Semester.
func scanSemester(row interface{ Scan(...any) error }) (model.Semester, error) {
	var s model.Semester
	err := row.Scan(&s.ID, &s.TahunAjaran, &s.Periode, &s.StatusPeriode, &s.TanggalMulai, &s.TanggalSelesai)
	return s, err
}

// Semua mengembalikan seluruh semester.
func (r *SemesterRepo) Semua(ctx context.Context) ([]model.Semester, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomSemester+" FROM semester WHERE deleted_at IS NULL ORDER BY tahun_ajaran DESC, periode")
	if err != nil {
		return nil, fmt.Errorf("daftar semester: %w", err)
	}
	defer rows.Close()

	var hasil []model.Semester
	for rows.Next() {
		s, err := scanSemester(rows)
		if err != nil {
			return nil, fmt.Errorf("scan semester: %w", err)
		}
		hasil = append(hasil, s)
	}
	return hasil, rows.Err()
}

// CariByID mengambil satu semester berdasarkan id.
func (r *SemesterRepo) CariByID(ctx context.Context, id int64) (model.Semester, error) {
	s, err := scanSemester(r.DB.QueryRowContext(ctx,
		"SELECT "+kolomSemester+" FROM semester WHERE id = ? AND deleted_at IS NULL", id))
	if errors.Is(err, sql.ErrNoRows) {
		return s, model.ErrNotFound
	}
	if err != nil {
		return s, fmt.Errorf("cari semester %d: %w", id, err)
	}
	return s, nil
}

// Aktif mengembalikan semester terbaru yang belum SELESAI.
func (r *SemesterRepo) Aktif(ctx context.Context) (model.Semester, error) {
	s, err := scanSemester(r.DB.QueryRowContext(ctx, `
		SELECT `+kolomSemester+` FROM semester
		WHERE status_periode <> 'SELESAI' AND deleted_at IS NULL
		ORDER BY tahun_ajaran DESC, periode DESC LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) {
		return s, model.ErrNotFound
	}
	if err != nil {
		return s, fmt.Errorf("semester aktif: %w", err)
	}
	return s, nil
}

// Tambah menyimpan semester baru dan mengembalikan id-nya.
func (r *SemesterRepo) Tambah(ctx context.Context, s model.Semester) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO semester (tahun_ajaran, periode, status_periode, tanggal_mulai, tanggal_selesai)
		VALUES (?, ?, ?, ?, ?)`,
		s.TahunAjaran, s.Periode, s.StatusPeriode, s.TanggalMulai, s.TanggalSelesai)
	if err != nil {
		return 0, fmt.Errorf("tambah semester: %w", err)
	}
	return res.LastInsertId()
}

// UbahStatus mengubah status periode semester (mis. ke SELESAI).
func (r *SemesterRepo) UbahStatus(ctx context.Context, id int64, status string) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE semester SET status_periode = ? WHERE id = ?", status, id)
	if err != nil {
		return fmt.Errorf("ubah status semester %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}

// Hapus menonaktifkan semester (soft delete) tanpa menghapus riwayat.
func (r *SemesterRepo) Hapus(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE semester SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus semester %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
