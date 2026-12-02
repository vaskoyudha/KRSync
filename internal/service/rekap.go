// Pemilik: Shofwan — Task 19: service rekap.
// Berkas ini berisi service rekap kelas untuk Admin Prodi.
package service

import (
	"context"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// RekapService menyediakan rekap isi kelas pada semester aktif.
type RekapService struct {
	Semester *repository.SemesterRepo
	Rekap    *repository.RekapRepo
}

// SemesterAktif mengambil semester aktif beserta rekap kelasnya.
func (s *RekapService) SemesterAktif(ctx context.Context) (model.Semester, []model.RekapKelas, error) {
	semester, err := s.Semester.Aktif(ctx)
	if err != nil {
		return semester, nil, err
	}
	kelas, err := s.Rekap.RekapKelas(ctx, semester.ID)
	return semester, kelas, err
}
