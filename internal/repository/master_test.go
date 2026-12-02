// Pemilik: Fariz — Task 11–12: uji master.
// Berkas ini berisi uji integrasi repository terhadap MySQL sungguhan.
// Dilewati otomatis bila TEST_DB_DSN tidak di-set.
package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// setupTestDB membuat database sementara, menjalankan schema.sql + seed.sql,
// lalu mengembalikan koneksi. Database dihapus otomatis saat test selesai.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run MySQL repository tests")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = ""
	cfg.MultiStatements = true
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })

	name := fmt.Sprintf("krsync_repo_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE `" + name + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE `" + name + "`"); err != nil {
			t.Error(err)
		}
	})

	cfg.DBName = name
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	for _, path := range []string{"../../db/schema.sql", "../../db/seed.sql"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(data)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
	return db
}

// TestMasterRepositories menguji repository data master terhadap data seed.
func TestMasterRepositories(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("SemesterRepo", func(t *testing.T) {
		r := &repository.SemesterRepo{DB: db}
		aktif, err := r.Aktif(ctx)
		if err != nil || aktif.ID != 1 {
			t.Fatalf("Aktif() = %+v, %v; want id=1", aktif, err)
		}
		id, err := r.Tambah(ctx, model.Semester{
			TahunAjaran: "2026/2027", Periode: "GANJIL", StatusPeriode: "PENGISIAN_KRS",
			TanggalMulai: "2026-09-01", TanggalSelesai: "2027-01-31",
		})
		if err != nil || id == 0 {
			t.Fatalf("Tambah: %v", err)
		}
		if err := r.UbahStatus(ctx, id, "SELESAI"); err != nil {
			t.Fatalf("UbahStatus: %v", err)
		}
		got, err := r.CariByID(ctx, id)
		if err != nil || got.StatusPeriode != "SELESAI" {
			t.Fatalf("CariByID = %+v, %v", got, err)
		}
	})

	t.Run("Kurikulum_MataKuliah_SoftDelete", func(t *testing.T) {
		kr := &repository.KurikulumRepo{DB: db}
		kid, err := kr.Tambah(ctx, model.Kurikulum{Kode: "K2026", Nama: "Kurikulum 2026", TahunMulai: 2026, IsActive: true})
		if err != nil {
			t.Fatalf("Tambah kurikulum: %v", err)
		}
		if err := kr.Hapus(ctx, kid); err != nil {
			t.Fatalf("Hapus kurikulum: %v", err)
		}
		if _, err := kr.CariByID(ctx, kid); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound after soft delete, got %v", err)
		}

		mr := &repository.MataKuliahRepo{DB: db}
		mid, err := mr.Tambah(ctx, model.MataKuliah{KurikulumID: 2, Kode: "IF999", Nama: "Uji MK", SKS: 3, SemesterKe: 5})
		if err != nil {
			t.Fatalf("Tambah MK: %v", err)
		}
		if err := mr.Hapus(ctx, mid); err != nil {
			t.Fatalf("Hapus MK: %v", err)
		}
		if _, err := mr.CariByID(ctx, mid); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound after MK soft delete, got %v", err)
		}
	})

	t.Run("Prasyarat_Ekuivalensi_Kelas_Mahasiswa_Dosen_Nilai", func(t *testing.T) {
		pr := &repository.PrasyaratRepo{DB: db}
		grups, err := pr.GrupUntukMK(ctx, 4)
		if err != nil || len(grups) != 2 {
			t.Fatalf("GrupUntukMK(4) = %d grup, err=%v; want 2", len(grups), err)
		}

		er := &repository.EkuivalensiRepo{DB: db}
		peta, err := er.PetaSemua(ctx)
		if err != nil || len(peta[2]) != 1 || peta[2][0] != 5 {
			t.Fatalf("PetaSemua = %v, err=%v", peta, err)
		}

		kpr := &repository.KelasParalelRepo{DB: db}
		terisi, err := kpr.JumlahTerisi(ctx, 1)
		if err != nil || terisi != 1 {
			t.Fatalf("JumlahTerisi(1) = %d, err=%v; want 1", terisi, err)
		}
		diambil, err := kpr.KelasDiambil(ctx, 1)
		if err != nil || len(diambil) != 1 {
			t.Fatalf("KelasDiambil(1) = %d, err=%v; want 1", len(diambil), err)
		}

		mhsRepo := &repository.MahasiswaRepo{DB: db}
		if bimbingan, err := mhsRepo.Bimbingan(ctx, 1); err != nil || len(bimbingan) != 10 {
			t.Fatalf("Bimbingan(1) = %d, err=%v; want 10", len(bimbingan), err)
		}

		dwRepo := &repository.DosenWaliRepo{DB: db}
		if dosen, err := dwRepo.CariByUserID(ctx, 2); err != nil || dosen.ID != 1 {
			t.Fatalf("DosenWali.CariByUserID(2) = %+v, err=%v", dosen, err)
		}

		rnRepo := &repository.RiwayatNilaiRepo{DB: db}
		if nilai, err := rnRepo.Semua(ctx, 1); err != nil || len(nilai) != 2 {
			t.Fatalf("RiwayatNilai.Semua(1) = %d, err=%v; want 2", len(nilai), err)
		}
	})
}
