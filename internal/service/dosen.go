// Pemilik: Shofwan — Task 18: service dosen.
// Berkas ini berisi service untuk dosen wali (bimbingan dan keputusan KRS).
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// ErrCatatanRevisiWajib dikembalikan bila minta revisi tanpa catatan.
var ErrCatatanRevisiWajib = errors.New("Catatan revisi wajib diisi")

// DosenService menghubungkan dosen wali dengan KRS mahasiswa bimbingannya.
type DosenService struct {
	Dosen    *repository.DosenWaliRepo
	Mhs      *repository.MahasiswaRepo
	Semester *repository.SemesterRepo
	KRS      *repository.KRSRepo
	Detail   *repository.KRSDetailRepo
}

// DetailBimbingan adalah data lengkap satu KRS mahasiswa untuk ditinjau dosen.
type DetailBimbingan struct {
	Mahasiswa model.Mahasiswa
	Semester  model.Semester
	KRS       model.KRS
	Detail    []model.KRSDetail
}

// Bimbingan mengembalikan ringkasan KRS seluruh mahasiswa bimbingan dosen pada semester aktif.
func (s *DosenService) Bimbingan(ctx context.Context, userID int64) ([]model.RingkasanBimbingan, error) {
	dosen, err := s.Dosen.CariByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	semester, err := s.Semester.Aktif(ctx)
	if err != nil {
		return nil, err
	}
	return s.KRS.Bimbingan(ctx, dosen.ID, semester.ID)
}

// krsBimbingan memuat data KRS + mahasiswa setelah memastikan mahasiswa
// benar dibimbing oleh dosen pemilik akun ini.
func (s *DosenService) krsBimbingan(ctx context.Context, userID, mahasiswaID int64) (DetailBimbingan, error) {
	var hasil DetailBimbingan
	dosen, err := s.Dosen.CariByUserID(ctx, userID)
	if err != nil {
		return hasil, err
	}
	hasil.Mahasiswa, err = s.Mhs.CariByID(ctx, mahasiswaID)
	if err != nil {
		return hasil, err
	}
	if hasil.Mahasiswa.DosenWaliID != dosen.ID {
		return DetailBimbingan{}, model.ErrNotFound
	}
	hasil.Semester, err = s.Semester.Aktif(ctx)
	if err != nil {
		return hasil, err
	}
	hasil.KRS, err = s.KRS.CariAktif(ctx, mahasiswaID, hasil.Semester.ID)
	if errors.Is(err, model.ErrNotFound) {
		return hasil, nil // Dosen dapat melihat bimbingan tanpa membuat DRAFT.
	}
	return hasil, err
}

// Tinjau mengambil data KRS bimbingan beserta detail baris yang aktif saja.
func (s *DosenService) Tinjau(ctx context.Context, userID, mahasiswaID int64) (DetailBimbingan, error) {
	hasil, err := s.krsBimbingan(ctx, userID, mahasiswaID)
	if err != nil || hasil.KRS.ID == 0 {
		return hasil, err
	}
	detail, err := s.Detail.Semua(ctx, hasil.KRS.ID)
	if err != nil {
		return hasil, err
	}
	for _, d := range detail {
		if d.StatusBaris == model.BarisAktif {
			hasil.Detail = append(hasil.Detail, d)
		}
	}
	return hasil, nil
}

// Putuskan menjalankan aksi dosen pada KRS semester aktif mahasiswa bimbingannya.
func (s *DosenService) Putuskan(ctx context.Context, userID, mahasiswaID, krsID int64, versi, aksi, catatan string) error {
	hasil, err := s.krsBimbingan(ctx, userID, mahasiswaID)
	if err != nil {
		return err
	}
	krs := hasil.KRS
	if krs.ID == 0 {
		return &ValidasiError{Pesan: "Mahasiswa belum memiliki KRS semester aktif"}
	}
	ke, err := TransisiStatus(krs.StatusKRS, aksi)
	if err != nil {
		return err
	}
	if krs.ID != krsID || krs.VersiPengajuan != versi {
		return &ValidasiError{Pesan: "Pengajuan KRS sudah berubah. Tinjau kembali sebelum mengambil keputusan"}
	}
	dosenID := hasil.Mahasiswa.DosenWaliID
	switch aksi {
	case AksiSetujui:
		err = s.KRS.Setujui(ctx, krs.ID, dosenID, krs.StatusKRS, ke, versi)
	case AksiMintaRevisi:
		catatan = strings.TrimSpace(catatan)
		if catatan == "" {
			return ErrCatatanRevisiWajib
		}
		err = s.KRS.MintaRevisi(ctx, krs.ID, dosenID, krs.StatusKRS, ke, versi, catatan)
	default:
		return &ValidasiError{Pesan: "Aksi dosen wali tidak valid"}
	}
	if errors.Is(err, model.ErrNotFound) {
		return &ValidasiError{Pesan: "Pengajuan KRS atau dosen wali sudah berubah. Tinjau kembali sebelum mengambil keputusan"}
	}
	return err
}
