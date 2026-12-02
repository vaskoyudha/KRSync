// Pemilik: Fariz — Task 12: repo prasyarat.
// Berkas ini berisi repository prasyarat mata kuliah (grup AND/OR beserta item).
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// PrasyaratRepo mengelola tabel prasyarat_grup dan prasyarat_item.
type PrasyaratRepo struct {
	DB *sql.DB
}

// queryGrup adalah query dasar join grup-item-MK; pemakaian menambahkan WHERE/ORDER.
const queryGrup = `
	SELECT g.id, g.mk_id, g.grup_kondisi, i.mk_prasyarat_id, mk.nama, i.nilai_min
	FROM prasyarat_grup g
	JOIN prasyarat_item i ON i.grup_id = g.id
	JOIN mata_kuliah mk ON mk.id = i.mk_prasyarat_id`

// GrupUntukMK mengembalikan grup beserta item-nya, sudah dikelompokkan.
func (r *PrasyaratRepo) GrupUntukMK(ctx context.Context, mkID int64) ([]model.PrasyaratGrup, error) {
	rows, err := r.DB.QueryContext(ctx, queryGrup+" WHERE g.mk_id = ? ORDER BY g.id, i.id", mkID)
	if err != nil {
		return nil, fmt.Errorf("prasyarat mk %d: %w", mkID, err)
	}
	return bacaGrup(rows)
}

// Semua mengembalikan seluruh grup prasyarat (untuk halaman admin).
func (r *PrasyaratRepo) Semua(ctx context.Context) ([]model.PrasyaratGrup, error) {
	rows, err := r.DB.QueryContext(ctx, queryGrup+" ORDER BY g.mk_id, g.id, i.id")
	if err != nil {
		return nil, fmt.Errorf("daftar prasyarat: %w", err)
	}
	return bacaGrup(rows)
}

// bacaGrup mengelompokkan baris (urut per grup) menjadi grup berisi item, lalu menutup rows.
func bacaGrup(rows *sql.Rows) ([]model.PrasyaratGrup, error) {
	defer rows.Close()

	var hasil []model.PrasyaratGrup
	for rows.Next() {
		var (
			grupID  int64
			mkID    int64
			kondisi string
			item    model.PrasyaratItem
		)
		if err := rows.Scan(&grupID, &mkID, &kondisi, &item.MkID, &item.MkNama, &item.NilaiMin); err != nil {
			return nil, fmt.Errorf("scan prasyarat: %w", err)
		}
		if n := len(hasil); n > 0 && hasil[n-1].ID == grupID {
			hasil[n-1].Items = append(hasil[n-1].Items, item)
			continue
		}
		hasil = append(hasil, model.PrasyaratGrup{
			ID: grupID, MkID: mkID, Kondisi: kondisi, Items: []model.PrasyaratItem{item},
		})
	}
	return hasil, rows.Err()
}

// TambahGrup membuat satu grup prasyarat dengan kondisi AND/OR.
func (r *PrasyaratRepo) TambahGrup(ctx context.Context, mkID int64, kondisi string) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO prasyarat_grup (mk_id, grup_kondisi) VALUES (?, ?)", mkID, kondisi)
	if err != nil {
		return 0, fmt.Errorf("tambah grup prasyarat: %w", err)
	}
	return res.LastInsertId()
}

// TambahItem menambahkan satu mata kuliah prasyarat ke sebuah grup.
func (r *PrasyaratRepo) TambahItem(ctx context.Context, grupID, mkPrasyaratID int64, nilaiMin float64) error {
	_, err := r.DB.ExecContext(ctx,
		"INSERT INTO prasyarat_item (grup_id, mk_prasyarat_id, nilai_min) VALUES (?, ?, ?)",
		grupID, mkPrasyaratID, nilaiMin)
	if err != nil {
		return fmt.Errorf("tambah item prasyarat: %w", err)
	}
	return nil
}

// HapusGrup menghapus grup beserta item-nya (ON DELETE CASCADE).
func (r *PrasyaratRepo) HapusGrup(ctx context.Context, grupID int64) error {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM prasyarat_grup WHERE id = ?", grupID)
	if err != nil {
		return fmt.Errorf("hapus grup prasyarat %d: %w", grupID, err)
	}
	return pastikanAdaBaris(res)
}
