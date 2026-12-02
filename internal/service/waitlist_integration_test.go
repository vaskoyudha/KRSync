// Pemilik: Saghita — Task 16: uji antrean.
// Berkas ini berisi uji integrasi MySQL untuk promosi waitlist tanpa overbook.
// Dilewati otomatis bila TEST_DB_DSN tidak di-set.
package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/vaskoyudha/krsync/internal/repository"
)

// newWaitlistIntegrationDB membuat database sementara + seed, mengembalikan koneksinya.
func newWaitlistIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run MySQL integration tests")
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

	name := fmt.Sprintf("krsync_test_waitlist_%d", time.Now().UnixNano())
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

// newWaitlistService merakit WaitlistService dengan repository nyata di atas db.
func newWaitlistService(db *sql.DB) *WaitlistService {
	validasi := &ValidasiService{
		Mahasiswa:   &repository.MahasiswaRepo{DB: db},
		Riwayat:     &repository.RiwayatNilaiRepo{DB: db},
		Prasyarat:   &repository.PrasyaratRepo{DB: db},
		Ekuivalensi: &repository.EkuivalensiRepo{DB: db},
		Kelas:       &repository.KelasParalelRepo{DB: db},
	}
	return &WaitlistService{
		DB:        db,
		Tunggu:    &repository.DaftarTungguRepo{DB: db},
		KRS:       &repository.KRSRepo{DB: db},
		Detail:    &repository.KRSDetailRepo{DB: db},
		Kelas:     &repository.KelasParalelRepo{DB: db},
		Mahasiswa: &repository.MahasiswaRepo{DB: db},
		Validasi:  validasi,
	}
}

// TestPromosikanTidakOverbookSaatKonkuren menjalankan Promosikan secara paralel
// dan memastikan hanya satu kursi terisi (tidak overbook) serta urutan FIFO terjaga.
func TestPromosikanTidakOverbookSaatKonkuren(t *testing.T) {
	db := newWaitlistIntegrationDB(t)
	wl := newWaitlistService(db)
	ctx := context.Background()

	// Kelas 1 berkuota 1: kosongkan kursi Budi, sisakan Citra & Dian di antrean.
	for _, q := range []string{
		`DELETE FROM krs_detail WHERE krs_id = 1 AND kelas_paralel_id = 1`,
		`UPDATE krs SET total_sks = 0 WHERE id = 1`,
		`UPDATE daftar_tunggu SET status_antre = 'MENUNGGU' WHERE kelas_paralel_id = 1`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- wl.Promosikan(ctx, 1)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("Promosikan: %v", err)
		}
	}

	var terisi, dipromosikan, menunggu int
	if err := db.QueryRow(`SELECT COUNT(*) FROM krs_detail
		WHERE kelas_paralel_id = 1 AND status_baris = 'AKTIF'`).Scan(&terisi); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM daftar_tunggu
		WHERE kelas_paralel_id = 1 AND status_antre = 'DIPROMOSIKAN'`).Scan(&dipromosikan); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM daftar_tunggu
		WHERE kelas_paralel_id = 1 AND status_antre = 'MENUNGGU'`).Scan(&menunggu); err != nil {
		t.Fatal(err)
	}
	if terisi != 1 || dipromosikan != 1 || menunggu != 1 {
		t.Fatalf("terisi=%d dipromosikan=%d menunggu=%d; want 1/1/1", terisi, dipromosikan, menunggu)
	}

	var promotedID int64
	if err := db.QueryRow(`SELECT mahasiswa_id FROM daftar_tunggu
		WHERE kelas_paralel_id = 1 AND status_antre = 'DIPROMOSIKAN'`).Scan(&promotedID); err != nil {
		t.Fatal(err)
	}
	if promotedID != 2 {
		t.Fatalf("yang dipromosikan mahasiswa_id=%d; want 2 (FIFO)", promotedID)
	}
}
