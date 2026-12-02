// Pemilik: Fariz — Task 12: repo kelas paralel.
// Berkas ini berisi repository kelas paralel (kelas yang ditawarkan tiap semester).
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// KelasParalelRepo mengelola tabel kelas_paralel.
type KelasParalelRepo struct {
	DB *sql.DB
}

// kolomKelas adalah daftar kolom standar untuk SELECT kelas (dipakai bersama).
const kolomKelas = `k.id, k.mk_id, mk.nama, mk.sks, k.semester_id, k.kode_kelas, COALESCE(k.dosen_id,0),
	k.hari, TIME_FORMAT(k.jam_mulai,'%H:%i'), TIME_FORMAT(k.jam_selesai,'%H:%i'),
	k.ruangan, k.kuota_maksimal`

// scanKelas memindai satu baris hasil query ke model.KelasParalel.
func scanKelas(row interface{ Scan(...any) error }) (model.KelasParalel, error) {
	var k model.KelasParalel
	err := row.Scan(&k.ID, &k.MkID, &k.MkNama, &k.SKS, &k.SemesterID, &k.KodeKelas, &k.DosenID,
		&k.Hari, &k.JamMulai, &k.JamSelesai, &k.Ruangan, &k.KuotaMaksimal)
	return k, err
}

// Semua mengembalikan kelas yang belum dihapus pada semester tertentu.
func (r *KelasParalelRepo) Semua(ctx context.Context, semesterID int64) ([]model.KelasParalel, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+kolomKelas+`
		FROM kelas_paralel k
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE k.semester_id = ? AND k.deleted_at IS NULL
		ORDER BY mk.nama, k.kode_kelas`, semesterID)
	if err != nil {
		return nil, fmt.Errorf("daftar kelas: %w", err)
	}
	defer rows.Close()

	var hasil []model.KelasParalel
	for rows.Next() {
		k, err := scanKelas(rows)
		if err != nil {
			return nil, fmt.Errorf("scan kelas: %w", err)
		}
		hasil = append(hasil, k)
	}
	return hasil, rows.Err()
}

// CariByID mengambil satu kelas berdasarkan id (bila belum dihapus).
func (r *KelasParalelRepo) CariByID(ctx context.Context, id int64) (model.KelasParalel, error) {
	k, err := scanKelas(r.DB.QueryRowContext(ctx, `
		SELECT `+kolomKelas+`
		FROM kelas_paralel k
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE k.id = ? AND k.deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return k, model.ErrNotFound
	}
	if err != nil {
		return k, fmt.Errorf("cari kelas %d: %w", id, err)
	}
	return k, nil
}

// JumlahTerisi menghitung baris krs_detail AKTIF untuk kelas tersebut.
func (r *KelasParalelRepo) JumlahTerisi(ctx context.Context, kelasID int64) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM krs_detail
		WHERE kelas_paralel_id = ? AND status_baris = 'AKTIF'`, kelasID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("jumlah terisi kelas %d: %w", kelasID, err)
	}
	return n, nil
}

// KelasDiambil mengembalikan kelas AKTIF pada satu KRS.
func (r *KelasParalelRepo) KelasDiambil(ctx context.Context, krsID int64) ([]model.KelasParalel, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+kolomKelas+`
		FROM krs_detail d
		JOIN kelas_paralel k ON k.id = d.kelas_paralel_id
		JOIN mata_kuliah mk ON mk.id = k.mk_id
		WHERE d.krs_id = ? AND d.status_baris = 'AKTIF'`, krsID)
	if err != nil {
		return nil, fmt.Errorf("kelas diambil: %w", err)
	}
	defer rows.Close()

	var hasil []model.KelasParalel
	for rows.Next() {
		k, err := scanKelas(rows)
		if err != nil {
			return nil, fmt.Errorf("scan kelas diambil: %w", err)
		}
		hasil = append(hasil, k)
	}
	return hasil, rows.Err()
}

// dosenNull mengubah DosenID 0 menjadi NULL agar tidak melanggar FK.
func dosenNull(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: id > 0}
}

// Tambah menyimpan kelas paralel baru dan mengembalikan id-nya.
func (r *KelasParalelRepo) Tambah(ctx context.Context, k model.KelasParalel) (int64, error) {
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO kelas_paralel
		  (mk_id, semester_id, kode_kelas, dosen_id, hari, jam_mulai, jam_selesai, ruangan, kuota_maksimal)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		k.MkID, k.SemesterID, k.KodeKelas, dosenNull(k.DosenID), k.Hari,
		k.JamMulai, k.JamSelesai, k.Ruangan, k.KuotaMaksimal)
	if err != nil {
		return 0, fmt.Errorf("tambah kelas: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui data kelas paralel yang sudah ada.
func (r *KelasParalelRepo) Ubah(ctx context.Context, k model.KelasParalel) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE kelas_paralel
		SET mk_id=?, semester_id=?, kode_kelas=?, dosen_id=?, hari=?, jam_mulai=?, jam_selesai=?,
		    ruangan=?, kuota_maksimal=?, updated_at=NOW()
		WHERE id=? AND deleted_at IS NULL`,
		k.MkID, k.SemesterID, k.KodeKelas, dosenNull(k.DosenID), k.Hari,
		k.JamMulai, k.JamSelesai, k.Ruangan, k.KuotaMaksimal, k.ID)
	if err != nil {
		return fmt.Errorf("ubah kelas %d: %w", k.ID, err)
	}
	return pastikanAdaBaris(res)
}

// Hapus adalah soft delete.
func (r *KelasParalelRepo) Hapus(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE kelas_paralel SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus kelas %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
