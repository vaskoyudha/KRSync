package service

import (
	"context"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

type RekapService struct {
	Semester *repository.SemesterRepo
	Rekap    *repository.RekapRepo
}

func (s *RekapService) SemesterAktif(ctx context.Context) (model.Semester, []model.RekapKelas, error) {
	semester, err := s.Semester.Aktif(ctx)
	if err != nil {
		return semester, nil, err
	}
	kelas, err := s.Rekap.RekapKelas(ctx, semester.ID)
	return semester, kelas, err
}
