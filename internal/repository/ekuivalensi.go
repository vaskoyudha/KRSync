// Pemilik: Fariz — Task 12: repo ekuivalensi.
// Berkas ini berisi repository ekuivalensi mata kuliah (MK baru <-> MK lama).
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// EkuivalensiRepo mengelola tabel ekuivalensi_mk.
type EkuivalensiRepo struct {
	DB *sql.DB
}

// UntukMK mengembalikan semua mk_lama_id yang setara dengan mkID (MK baru).
func (r *EkuivalensiRepo) UntukMK(ctx context.Context, mkID int64) ([]int64, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT mk_lama_id FROM ekuivalensi_mk WHERE mk_baru_id = ?", mkID)
	if err != nil {
		return nil, fmt.Errorf("ekuivalensi mk %d: %w", mkID, err)
	}
	defer rows.Close()

	var hasil []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan ekuivalensi: %w", err)
		}
		hasil = append(hasil, id)
	}
	return hasil, rows.Err()
}

// PetaSemua mengembalikan peta mk_baru_id → []mk_lama_id untuk seluruh kurikulum.
// Dipakai validasi prasyarat agar nilai MK lama ikut dihitung.
func (r *EkuivalensiRepo) PetaSemua(ctx context.Context) (map[int64][]int64, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT mk_baru_id, mk_lama_id FROM ekuivalensi_mk")
	if err != nil {
		return nil, fmt.Errorf("peta ekuivalensi: %w", err)
	}
	defer rows.Close()

	peta := make(map[int64][]int64)
	for rows.Next() {
		var baru, lama int64
		if err := rows.Scan(&baru, &lama); err != nil {
			return nil, fmt.Errorf("scan ekuivalensi: %w", err)
		}
		peta[baru] = append(peta[baru], lama)
	}
	return peta, rows.Err()
}

// Semua mengembalikan seluruh pasangan ekuivalensi (untuk halaman admin).
func (r *EkuivalensiRepo) Semua(ctx context.Context) ([]model.Ekuivalensi, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT id, mk_baru_id, mk_lama_id FROM ekuivalensi_mk ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("daftar ekuivalensi: %w", err)
	}
	defer rows.Close()

	var hasil []model.Ekuivalensi
	for rows.Next() {
		var e model.Ekuivalensi
		if err := rows.Scan(&e.ID, &e.MkBaruID, &e.MkLamaID); err != nil {
			return nil, fmt.Errorf("scan ekuivalensi: %w", err)
		}
		hasil = append(hasil, e)
	}
	return hasil, rows.Err()
}

// Tambah menyimpan satu pasangan ekuivalensi baru dan mengembalikan id-nya.
func (r *EkuivalensiRepo) Tambah(ctx context.Context, mkBaruID, mkLamaID int64) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO ekuivalensi_mk (mk_baru_id, mk_lama_id) VALUES (?, ?)", mkBaruID, mkLamaID)
	if err != nil {
		return 0, fmt.Errorf("tambah ekuivalensi: %w", err)
	}
	return res.LastInsertId()
}

// Hapus menghapus permanen satu pasangan (tabel ini tidak punya deleted_at).
func (r *EkuivalensiRepo) Hapus(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM ekuivalensi_mk WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("hapus ekuivalensi %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
