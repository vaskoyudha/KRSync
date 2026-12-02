// Pemilik: Saghita — Task 16: antrean.
// Berkas ini berisi service promosi daftar tunggu (waitlist) saat kursi kosong.
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// WaitlistService mempromosikan kandidat antrean ke kursi yang kosong.
type WaitlistService struct {
	DB        *sql.DB
	Tunggu    *repository.DaftarTungguRepo
	KRS       *repository.KRSRepo
	Detail    *repository.KRSDetailRepo
	Kelas     *repository.KelasParalelRepo
	Mahasiswa *repository.MahasiswaRepo
	Validasi  *ValidasiService
}

// Promosikan dipanggil setiap kali ada kursi kosong di satu kelas.
// Satu transaksi per kandidat: ambil kandidat (FOR UPDATE SKIP LOCKED),
// cek kelayakan, isi kursi, perbarui total SKS, dan tandai DIPROMOSIKAN.
// Kandidat yang tidak layak ditandai GAGAL lalu lanjut ke antrean berikutnya.
func (s *WaitlistService) Promosikan(ctx context.Context, kelasID int64) error {
	for {
		lanjut, err := s.cobaSatu(ctx, kelasID)
		if err != nil {
			return err
		}
		if !lanjut {
			return nil
		}
	}
}

// cobaSatu memproses satu kandidat antrean dalam satu transaksi.
// Mengembalikan true bila masih ada kandidat yang mungkin bisa diproses lagi.
func (s *WaitlistService) cobaSatu(ctx context.Context, kelasID int64) (bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Kunci baris kelas lebih dulu agar dua pemanggilan Promosikan untuk
	// kelas yang sama tidak sama-sama melihat kursi kosong lalu overbook.
	var kuota int
	if err := tx.QueryRowContext(ctx, `
		SELECT kuota_maksimal FROM kelas_paralel
		WHERE id = ? AND deleted_at IS NULL
		FOR UPDATE`, kelasID).Scan(&kuota); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("kunci kelas: %w", err)
	}

	antreID, mhsID, err := s.Tunggu.KandidatBerikutnyaTx(ctx, tx, kelasID)
	if errors.Is(err, model.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	terisi, err := jumlahTerisiTx(ctx, tx, kelasID)
	if err != nil {
		return false, err
	}
	kelas, err := s.Kelas.CariByID(ctx, kelasID)
	if err != nil {
		return false, err
	}
	if terisi >= kuota {
		return false, nil
	}

	krs, err := s.KRS.CariAktif(ctx, mhsID, kelas.SemesterID)
	if errors.Is(err, model.ErrNotFound) || (err == nil && !bolehUbahKRS(krs.StatusKRS)) {
		if err := s.Tunggu.UbahStatusTx(ctx, tx, antreID, model.AntreGagal); err != nil {
			return false, err
		}
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	}
	if err != nil {
		return false, err
	}

	mhs, err := s.Mahasiswa.CariByID(ctx, mhsID)
	if err != nil {
		return false, err
	}
	if err := s.Validasi.CekTambahKelas(ctx, mhs, krs, kelas); err != nil {
		if err := s.Tunggu.UbahStatusTx(ctx, tx, antreID, model.AntreGagal); err != nil {
			return false, err
		}
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO krs_detail (krs_id, kelas_paralel_id, status_baris)
		VALUES (?, ?, 'AKTIF')
		ON DUPLICATE KEY UPDATE status_baris = 'AKTIF'`,
		krs.ID, kelasID); err != nil {
		return false, fmt.Errorf("isi kursi: %w", err)
	}

	totalSKS, err := totalSKSTx(ctx, tx, krs.ID)
	if err != nil {
		return false, err
	}
	if err := s.KRS.UbahTotalSKSTx(ctx, tx, krs.ID, totalSKS); err != nil {
		return false, err
	}

	if err := s.Tunggu.UbahStatusTx(ctx, tx, antreID, model.AntreDipromosikan); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// jumlahTerisiTx menghitung kursi terisi (baris AKTIF) dalam transaksi.
func jumlahTerisiTx(ctx context.Context, tx *sql.Tx, kelasID int64) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM krs_detail
		WHERE kelas_paralel_id = ? AND status_baris = 'AKTIF'`, kelasID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("hitung terisi: %w", err)
	}
	return n, nil
}

// totalSKSTx menghitung total SKS baris aktif sebuah KRS dalam transaksi.
func totalSKSTx(ctx context.Context, tx *sql.Tx, krsID int64) (int, error) {
	var total int
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(mk.sks), 0)
		FROM krs_detail d
		JOIN kelas_paralel k ON k.id = d.kelas_paralel_id
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE d.krs_id = ? AND d.status_baris = 'AKTIF'`, krsID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("hitung total sks: %w", err)
	}
	return total, nil
}
