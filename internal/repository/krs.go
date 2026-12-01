package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

type KRSRepo struct {
	DB *sql.DB
}

const kolomKRS = `id, mahasiswa_id, semester_id, status_krs, total_sks, COALESCE(catatan_dosen,''), COALESCE(CAST(submitted_at AS CHAR), '0')`

func scanKRS(row interface{ Scan(...any) error }) (model.KRS, error) {
	var k model.KRS
	err := row.Scan(&k.ID, &k.MahasiswaID, &k.SemesterID, &k.StatusKRS, &k.TotalSKS, &k.CatatanDosen, &k.VersiPengajuan)
	return k, err
}

func pastikanBarisTransaksi(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *KRSRepo) CariAktif(ctx context.Context, mahasiswaID, semesterID int64) (model.KRS, error) {
	k, err := scanKRS(r.DB.QueryRowContext(ctx,
		`SELECT `+kolomKRS+` FROM krs WHERE mahasiswa_id = ? AND semester_id = ?`,
		mahasiswaID, semesterID))
	if errors.Is(err, sql.ErrNoRows) {
		return k, model.ErrNotFound
	}
	if err != nil {
		return k, fmt.Errorf("cari krs: %w", err)
	}
	return k, nil
}

func (r *KRSRepo) CariByID(ctx context.Context, id int64) (model.KRS, error) {
	k, err := scanKRS(r.DB.QueryRowContext(ctx,
		`SELECT `+kolomKRS+` FROM krs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return k, model.ErrNotFound
	}
	if err != nil {
		return k, fmt.Errorf("cari krs %d: %w", id, err)
	}
	return k, nil
}

func (r *KRSRepo) Bimbingan(ctx context.Context, dosenID, semesterID int64) ([]model.RingkasanBimbingan, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT m.id, m.nim, m.nama, m.ips_terakhir, COALESCE(k.status_krs, '')
		FROM mahasiswa m
		LEFT JOIN krs k ON k.mahasiswa_id = m.id AND k.semester_id = ?
		WHERE m.dosen_wali_id = ? ORDER BY m.nim`, semesterID, dosenID)
	if err != nil {
		return nil, fmt.Errorf("daftar KRS bimbingan: %w", err)
	}
	defer rows.Close()

	var hasil []model.RingkasanBimbingan
	for rows.Next() {
		var m model.RingkasanBimbingan
		if err := rows.Scan(&m.ID, &m.NIM, &m.Nama, &m.IPSTerakhir, &m.StatusKRS); err != nil {
			return nil, fmt.Errorf("scan KRS bimbingan: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, rows.Err()
}

func (r *KRSRepo) Tambah(ctx context.Context, mahasiswaID, semesterID int64) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO krs (mahasiswa_id, semester_id, status_krs) VALUES (?, ?, 'DRAFT')",
		mahasiswaID, semesterID)
	if err != nil {
		return 0, fmt.Errorf("tambah krs: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id krs baru: %w", err)
	}
	return id, nil
}

func (r *KRSRepo) UbahStatus(ctx context.Context, id int64, dari, ke string) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE krs SET status_krs = ?, updated_at = NOW() WHERE id = ? AND status_krs = ?",
		ke, id, dari)
	if err != nil {
		return fmt.Errorf("ubah status krs %d: %w", id, err)
	}
	return pastikanBarisTransaksi(res)
}

func (r *KRSRepo) TandaiDiajukan(ctx context.Context, id int64, dari, ke string) error {
	// submitted_at has second precision; two submissions in the same second
	// still need distinct versions so a stale advisor form cannot act on both.
	res, err := r.DB.ExecContext(ctx, `UPDATE krs
		SET status_krs = ?, updated_at = NOW(),
		    submitted_at = CASE WHEN submitted_at >= NOW() THEN submitted_at + INTERVAL 1 SECOND ELSE NOW() END
		WHERE id = ? AND status_krs = ?`, ke, id, dari)
	if err != nil {
		return fmt.Errorf("ajukan krs %d: %w", id, err)
	}
	return pastikanBarisTransaksi(res)
}

func (r *KRSRepo) Setujui(ctx context.Context, id, dosenID int64, dari, ke, versi string) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE krs k JOIN mahasiswa m ON m.id = k.mahasiswa_id
		SET k.status_krs = ?, k.approved_at = NOW(), k.updated_at = NOW()
		WHERE k.id = ? AND k.status_krs = ? AND m.dosen_wali_id = ?
		  AND COALESCE(CAST(k.submitted_at AS CHAR), '0') = ?`, ke, id, dari, dosenID, versi)
	if err != nil {
		return fmt.Errorf("setujui krs %d: %w", id, err)
	}
	return pastikanBarisTransaksi(res)
}

func (r *KRSRepo) MintaRevisi(ctx context.Context, id, dosenID int64, dari, ke, versi, catatan string) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE krs k JOIN mahasiswa m ON m.id = k.mahasiswa_id
		SET k.status_krs = ?, k.catatan_dosen = ?, k.updated_at = NOW()
		WHERE k.id = ? AND k.status_krs = ? AND m.dosen_wali_id = ?
		  AND COALESCE(CAST(k.submitted_at AS CHAR), '0') = ?`, ke, catatan, id, dari, dosenID, versi)
	if err != nil {
		return fmt.Errorf("minta revisi krs %d: %w", id, err)
	}
	return pastikanBarisTransaksi(res)
}

// pastikanKRSAda membedakan total yang tidak berubah dari KRS yang tidak ada.
func (r *KRSRepo) pastikanKRSAda(ctx context.Context, id int64) error {
	var ada int
	err := r.DB.QueryRowContext(ctx, "SELECT 1 FROM krs WHERE id = ?", id).Scan(&ada)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("cek krs %d: %w", id, err)
	}
	return nil
}

func (r *KRSRepo) UbahTotalSKS(ctx context.Context, id int64, total int) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE krs SET total_sks = ?, updated_at = NOW() WHERE id = ?", total, id)
	if err != nil {
		return fmt.Errorf("ubah total sks %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek perubahan total sks %d: %w", id, err)
	}
	if n == 0 {
		return r.pastikanKRSAda(ctx, id)
	}
	return nil
}

func (r *KRSRepo) UbahTotalSKSTx(ctx context.Context, tx *sql.Tx, id int64, total int) error {
	res, err := tx.ExecContext(ctx,
		"UPDATE krs SET total_sks = ?, updated_at = NOW() WHERE id = ?", total, id)
	if err != nil {
		return fmt.Errorf("ubah total sks %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek perubahan total sks %d dalam transaksi: %w", id, err)
	}
	if n == 0 {
		var ada int
		err := tx.QueryRowContext(ctx, "SELECT 1 FROM krs WHERE id = ?", id).Scan(&ada)
		if errors.Is(err, sql.ErrNoRows) {
			return model.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("cek krs %d dalam transaksi: %w", id, err)
		}
	}
	return nil
}
