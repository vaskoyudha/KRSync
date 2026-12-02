// Pemilik: Shofwan — Task 19: repo rekap.
// Berkas ini berisi repository rekap kelas untuk Admin Prodi.
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// RekapRepo menghasilkan rekap isi kelas per semester.
type RekapRepo struct {
	DB *sql.DB
}

// RekapKelas mengembalikan isi tiap kelas pada semester tertentu:
// kapasitas, jumlah kursi terisi, dan jumlah antrean menunggu.
func (r *RekapRepo) RekapKelas(ctx context.Context, semesterID int64) ([]model.RekapKelas, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT k.id, mk.nama, k.kode_kelas, k.ruangan, k.kuota_maksimal,
		       COUNT(DISTINCT CASE WHEN d.status_baris = 'AKTIF' THEN d.id END),
		       COUNT(DISTINCT CASE WHEN t.status_antre = 'MENUNGGU' THEN t.id END)
		FROM kelas_paralel k
		JOIN mata_kuliah mk ON mk.id = k.mk_id AND mk.deleted_at IS NULL
		LEFT JOIN krs_detail d ON d.kelas_paralel_id = k.id
		LEFT JOIN daftar_tunggu t ON t.kelas_paralel_id = k.id
		WHERE k.semester_id = ? AND k.deleted_at IS NULL
		GROUP BY k.id, mk.nama, k.kode_kelas, k.ruangan, k.kuota_maksimal
		ORDER BY mk.nama, k.kode_kelas, k.id`, semesterID)
	if err != nil {
		return nil, fmt.Errorf("rekap kelas: %w", err)
	}
	defer rows.Close()

	var hasil []model.RekapKelas
	for rows.Next() {
		var k model.RekapKelas
		if err := rows.Scan(&k.KelasParalelID, &k.MkNama, &k.KodeKelas, &k.Ruangan,
			&k.KuotaMaksimal, &k.JumlahTerisi, &k.JumlahMenunggu); err != nil {
			return nil, fmt.Errorf("scan rekap kelas: %w", err)
		}
		hasil = append(hasil, k)
	}
	return hasil, rows.Err()
}
