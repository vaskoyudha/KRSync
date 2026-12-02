// Pemilik: Fariz — Task 12: repo riwayat nilai.
// Berkas ini berisi repository riwayat nilai mahasiswa.
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// RiwayatNilaiRepo mengelola tabel riwayat_nilai.
type RiwayatNilaiRepo struct {
	DB *sql.DB
}

// Semua mengembalikan seluruh riwayat nilai satu mahasiswa, urut nama MK.
func (r *RiwayatNilaiRepo) Semua(ctx context.Context, mahasiswaID int64) ([]model.RiwayatNilai, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT r.id, r.mahasiswa_id, r.mk_id, mk.nama, r.nilai_indeks, r.nilai_huruf, r.is_final
		FROM riwayat_nilai r
		JOIN mata_kuliah mk ON mk.id = r.mk_id
		WHERE r.mahasiswa_id = ?
		ORDER BY mk.nama, r.id`, mahasiswaID)
	if err != nil {
		return nil, fmt.Errorf("riwayat nilai mahasiswa %d: %w", mahasiswaID, err)
	}
	defer rows.Close()

	var hasil []model.RiwayatNilai
	for rows.Next() {
		var n model.RiwayatNilai
		if err := rows.Scan(&n.ID, &n.MahasiswaID, &n.MkID, &n.MkNama, &n.NilaiIndeks, &n.NilaiHuruf, &n.IsFinal); err != nil {
			return nil, fmt.Errorf("scan riwayat nilai: %w", err)
		}
		hasil = append(hasil, n)
	}
	return hasil, rows.Err()
}

// Simpan memasukkan nilai, atau memperbarui bila (mahasiswa, mk, semester) sudah ada.
// semesterID dipisah dari struct karena model.RiwayatNilai belum punya field SemesterID.
func (r *RiwayatNilaiRepo) Simpan(ctx context.Context, n model.RiwayatNilai, semesterID int64) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO riwayat_nilai (mahasiswa_id, mk_id, semester_id, nilai_indeks, nilai_huruf, is_final)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		  nilai_indeks = VALUES(nilai_indeks),
		  nilai_huruf  = VALUES(nilai_huruf),
		  is_final     = VALUES(is_final)`,
		n.MahasiswaID, n.MkID, semesterID, n.NilaiIndeks, n.NilaiHuruf, n.IsFinal)
	if err != nil {
		return fmt.Errorf("simpan nilai mahasiswa %d mk %d: %w", n.MahasiswaID, n.MkID, err)
	}
	return nil
}
