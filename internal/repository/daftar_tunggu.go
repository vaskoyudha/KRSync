// Pemilik: Saghita — Task 14: repo daftar tunggu.
// Berkas ini berisi repository daftar tunggu kelas (antrean saat kelas penuh).
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// DaftarTungguRepo mengelola tabel daftar_tunggu.
type DaftarTungguRepo struct {
	DB *sql.DB
}

// Antre memasukkan mahasiswa ke antrean sebuah kelas bila belum antre.
// Kelas dikunci (FOR UPDATE) agar aman dari balapan saat promo waitlist.
func (r *DaftarTungguRepo) Antre(ctx context.Context, mahasiswaID, kelasID int64) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi antre: %w", err)
	}
	defer tx.Rollback()

	var kelasAda int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM kelas_paralel
		WHERE id = ? AND deleted_at IS NULL
		FOR UPDATE`, kelasID).Scan(&kelasAda)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("kunci kelas untuk antre: %w", err)
	}

	var n int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM daftar_tunggu
		WHERE mahasiswa_id = ? AND kelas_paralel_id = ?
		  AND status_antre = 'MENUNGGU'`, mahasiswaID, kelasID).Scan(&n)
	if err != nil {
		return fmt.Errorf("cek antre: %w", err)
	}
	if n > 0 {
		return tx.Commit()
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO daftar_tunggu (mahasiswa_id, kelas_paralel_id, status_antre)
		VALUES (?, ?, 'MENUNGGU')`, mahasiswaID, kelasID)
	if err != nil {
		return fmt.Errorf("masuk antre: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan antre: %w", err)
	}
	return nil
}

// SemuaMilik mengembalikan seluruh antrean milik satu mahasiswa.
func (r *DaftarTungguRepo) SemuaMilik(ctx context.Context, mahasiswaID int64) ([]model.DaftarTunggu, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT t.id, t.mahasiswa_id, t.kelas_paralel_id, t.status_antre,
		       mk.nama, k.kode_kelas
		FROM daftar_tunggu t
		JOIN kelas_paralel k ON k.id = t.kelas_paralel_id
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE t.mahasiswa_id = ?
		ORDER BY t.id`, mahasiswaID)
	if err != nil {
		return nil, fmt.Errorf("daftar tunggu: %w", err)
	}
	defer rows.Close()

	hasil := make([]model.DaftarTunggu, 0)
	for rows.Next() {
		var t model.DaftarTunggu
		if err := rows.Scan(&t.ID, &t.MahasiswaID, &t.KelasParalelID,
			&t.StatusAntre, &t.MkNama, &t.KodeKelas); err != nil {
			return nil, fmt.Errorf("scan antre: %w", err)
		}
		hasil = append(hasil, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca daftar tunggu: %w", err)
	}
	return hasil, nil
}

// KandidatBerikutnyaTx mengambil antrean tertua yang masih MENUNGGU.
func (r *DaftarTungguRepo) KandidatBerikutnyaTx(ctx context.Context, tx *sql.Tx, kelasID int64) (int64, int64, error) {
	var id, mhsID int64
	err := tx.QueryRowContext(ctx, `
		SELECT id, mahasiswa_id
		FROM daftar_tunggu
		WHERE kelas_paralel_id = ? AND status_antre = 'MENUNGGU'
		ORDER BY id
		LIMIT 1
		FOR UPDATE SKIP LOCKED`, kelasID).Scan(&id, &mhsID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, model.ErrNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("ambil kandidat antre: %w", err)
	}
	return id, mhsID, nil
}

// UbahStatusTx mengubah status antre yang masih MENUNGGU menjadi status baru.
func (r *DaftarTungguRepo) UbahStatusTx(ctx context.Context, tx *sql.Tx, id int64, status string) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE daftar_tunggu
		SET status_antre = ?
		WHERE id = ? AND status_antre = 'MENUNGGU'`, status, id)
	if err != nil {
		return fmt.Errorf("ubah status antre %d: %w", id, err)
	}
	return pastikanBarisTransaksi(res)
}
