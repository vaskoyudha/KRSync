// Pemilik: Saghita — Task 14: repo detail KRS.
// Berkas ini berisi repository detail baris KRS (mata kuliah yang diambil).
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// KRSDetailRepo mengelola tabel krs_detail.
type KRSDetailRepo struct {
	DB *sql.DB
}

// Tambah mengaktifkan kembali detail yang pernah dibatalkan.
func (r *KRSDetailRepo) Tambah(ctx context.Context, krsID, kelasID int64) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO krs_detail (krs_id, kelas_paralel_id, status_baris)
		VALUES (?, ?, 'AKTIF')
		ON DUPLICATE KEY UPDATE status_baris = 'AKTIF'`,
		krsID, kelasID)
	if err != nil {
		return fmt.Errorf("tambah/aktifkan krs_detail: %w", err)
	}
	return nil
}

// Hapus membatalkan detail tanpa menghapus riwayat.
func (r *KRSDetailRepo) Hapus(ctx context.Context, krsID, kelasID int64) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE krs_detail
		SET status_baris = 'DIBATALKAN'
		WHERE krs_id = ? AND kelas_paralel_id = ? AND status_baris = 'AKTIF'`,
		krsID, kelasID)
	if err != nil {
		return fmt.Errorf("batalkan krs_detail: %w", err)
	}
	return pastikanBarisTransaksi(res)
}

// Semua mengembalikan seluruh detail (aktif maupun dibatalkan) satu KRS.
func (r *KRSDetailRepo) Semua(ctx context.Context, krsID int64) ([]model.KRSDetail, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT d.id, d.krs_id, d.kelas_paralel_id, d.status_baris,
		       mk.nama, k.kode_kelas, mk.sks
		FROM krs_detail d
		JOIN kelas_paralel k ON k.id = d.kelas_paralel_id
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE d.krs_id = ?
		ORDER BY d.id`, krsID)
	if err != nil {
		return nil, fmt.Errorf("daftar krs_detail: %w", err)
	}
	defer rows.Close()

	hasil := make([]model.KRSDetail, 0)
	for rows.Next() {
		var d model.KRSDetail
		if err := rows.Scan(&d.ID, &d.KRSID, &d.KelasParalelID, &d.StatusBaris,
			&d.MkNama, &d.KodeKelas, &d.SKS); err != nil {
			return nil, fmt.Errorf("scan krs_detail: %w", err)
		}
		hasil = append(hasil, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca krs_detail: %w", err)
	}
	return hasil, nil
}
