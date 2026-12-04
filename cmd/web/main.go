// Pemilik: Vasco — Task 1 & 6: shell server dan wiring route.
// Package main adalah titik masuk aplikasi web KRSync.
// Berkas ini menyusun seluruh dependensi (config, database, repository,
// service, handler), mendaftarkan route, lalu menjalankan server HTTP.
package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/vaskoyudha/krsync/internal/config"
	"github.com/vaskoyudha/krsync/internal/handler"
	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/repository"
	"github.com/vaskoyudha/krsync/internal/service"
)

// main menjalankan urutan startup: baca konfigurasi, buka koneksi database,
// susun server HTTP (dengan middleware logging), lalu mulai mendengarkan.
func main() {
	// Muat konfigurasi dari environment (alamat server, DSN, dll).
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Buka pool koneksi database MySQL.
	db, err := bukaDB(cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	// Pastikan pool ditutup saat aplikasi berhenti.
	defer db.Close()

	// Konfigurasi server HTTP beserta batas waktu (timeout) untuk keamanan.
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           middleware.Logging(newMux(db, cfg)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("server jalan di %s", cfg.Addr)
	// ListenAndServe memblokir sampai server berhenti; error fatal dicatat.
	log.Fatal(srv.ListenAndServe())
}

// newMux merangkai seluruh lapisan aplikasi (repository, service, handler)
// lalu mendaftarkan semua route ke http.ServeMux. Dependensi disuntikkan
// manual di sini (dependency injection sederhana tanpa framework).
func newMux(db *sql.DB, cfg config.Config) *http.ServeMux {
	// Renderer menyiapkan mesin template HTML untuk semua halaman.
	view := handler.NewRenderer()
	halaman := &handler.HalamanHandler{View: view}

	// --- Lapisan autentikasi: repository user/session + service + handler + middleware ---
	userRepo := &repository.UserRepo{DB: db}
	sessionRepo := &repository.SessionRepo{DB: db}
	authSvc := &service.AuthService{Users: userRepo, Sessions: sessionRepo}
	authH := &handler.AuthHandler{Svc: authSvc, View: view, CookieSecure: cfg.CookieSecure}
	authMw := &middleware.Auth{Svc: authSvc}

	adminH := &handler.AdminMasterHandler{
		View:        view,
		Semester:    &repository.SemesterRepo{DB: db},
		Kurikulum:   &repository.KurikulumRepo{DB: db},
		MK:          &repository.MataKuliahRepo{DB: db},
		Prasyarat:   &repository.PrasyaratRepo{DB: db},
		Ekuivalensi: &repository.EkuivalensiRepo{DB: db},
		Kelas:       &repository.KelasParalelRepo{DB: db},
		Mahasiswa:   &repository.MahasiswaRepo{DB: db},
		DosenWali:   &repository.DosenWaliRepo{DB: db},
		Nilai:       &repository.RiwayatNilaiRepo{DB: db},
	}

	// --- Repository transaksi KRS (dipakai bersama oleh service KRS, waitlist, dan rekap) ---
	krsRepo := &repository.KRSRepo{DB: db}
	detailRepo := &repository.KRSDetailRepo{DB: db}
	kelasRepo := &repository.KelasParalelRepo{DB: db}
	semesterRepo := &repository.SemesterRepo{DB: db}
	mhsRepo := &repository.MahasiswaRepo{DB: db}
	tungguRepo := &repository.DaftarTungguRepo{DB: db}
	riwayatRepo := &repository.RiwayatNilaiRepo{DB: db}
	prasyaratRepo := &repository.PrasyaratRepo{DB: db}
	ekuivalensiRepo := &repository.EkuivalensiRepo{DB: db}

	// Service validasi memeriksa aturan bisnis sebelum kelas ditambahkan
	// (duplikasi, bentrok jadwal, batas SKS, prasyarat, ekuivalensi).
	validasiSvc := &service.ValidasiService{
		Mahasiswa:   mhsRepo,
		Riwayat:     riwayatRepo,
		Prasyarat:   prasyaratRepo,
		Ekuivalensi: ekuivalensiRepo,
		Kelas:       kelasRepo,
	}
	// Service waitlist menangani promosi otomatis dari daftar tunggu
	// ketika ada kursi kelas yang kosong.
	waitlistSvc := &service.WaitlistService{
		DB:        db,
		Tunggu:    tungguRepo,
		KRS:       krsRepo,
		Detail:    detailRepo,
		Kelas:     kelasRepo,
		Mahasiswa: mhsRepo,
		Validasi:  validasiSvc,
	}
	// Service KRS mengorkestrasi pengisian KRS mahasiswa: tambah/hapus kelas,
	// ajukan ke dosen wali, dan perhitungan ulang total SKS.
	krsSvc := &service.KRSService{
		KRS:       krsRepo,
		Detail:    detailRepo,
		Kelas:     kelasRepo,
		Mahasiswa: mhsRepo,
		Semester:  semesterRepo,
		Tunggu:    tungguRepo,
		Validasi:  validasiSvc,
		Waitlist:  waitlistSvc,
	}
	// --- Handler: menerjemahkan request HTTP menjadi pemanggilan service ---
	krsH := &handler.KRSHandler{
		View:     view,
		Svc:      krsSvc,
		Detail:   detailRepo,
		DaftarWT: tungguRepo,
		Kelas:    kelasRepo,
		Semester: semesterRepo,
		Mhs:      mhsRepo,
	}
	dosenH := &handler.DosenHandler{
		View: view,
		Svc: &service.DosenService{
			Dosen: adminH.DosenWali, Mhs: mhsRepo, Semester: semesterRepo,
			KRS: krsRepo, Detail: detailRepo,
		},
	}
	rekapH := &handler.AdminRekapHandler{
		View: view,
		Svc: &service.RekapService{
			Semester: semesterRepo,
			Rekap:    &repository.RekapRepo{DB: db},
		},
	}

	// --- Registrasi route ---
	// mux publik: halaman login dan berkas statis yang boleh diakses tanpa login.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", authH.FormLogin)
	mux.HandleFunc("POST /login", authH.Login)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))
	// Beranda publik: tamu melihat landing page, user login melihat dashboard.
	mux.Handle("GET /{$}", authMw.Optional(http.HandlerFunc(halaman.Home)))

	// privat: route yang wajib login. Semua route di bawah ini juga dibungkus
	// middleware RequireLogin sebelum dipasang ke mux utama.
	privat := http.NewServeMux()
	privat.HandleFunc("POST /logout", authH.Logout)

	// adminOnly membatasi sebuah handler agar hanya bisa diakses role ADMIN_PRODI.
	adminOnly := func(h http.HandlerFunc) http.Handler {
		return authMw.RequireRole("ADMIN_PRODI", h)
	}
	privat.Handle("GET /admin/rekap", adminOnly(rekapH.Daftar))
	privat.Handle("GET /admin/semester", adminOnly(adminH.DaftarSemester))
	privat.Handle("POST /admin/semester", adminOnly(adminH.SimpanSemester))
	privat.Handle("POST /admin/semester/{id}/hapus", adminOnly(adminH.HapusSemester))
	privat.Handle("GET /admin/kurikulum", adminOnly(adminH.DaftarKurikulum))
	privat.Handle("POST /admin/kurikulum", adminOnly(adminH.SimpanKurikulum))
	privat.Handle("GET /admin/kurikulum/{id}/edit", adminOnly(adminH.FormEditKurikulum))
	privat.Handle("POST /admin/kurikulum/{id}/edit", adminOnly(adminH.UbahKurikulum))
	privat.Handle("POST /admin/kurikulum/{id}/hapus", adminOnly(adminH.HapusKurikulum))
	privat.Handle("GET /admin/mk", adminOnly(adminH.DaftarMK))
	privat.Handle("POST /admin/mk", adminOnly(adminH.SimpanMK))
	privat.Handle("GET /admin/mk/{id}/edit", adminOnly(adminH.FormEditMK))
	privat.Handle("POST /admin/mk/{id}/edit", adminOnly(adminH.UbahMK))
	privat.Handle("POST /admin/mk/{id}/hapus", adminOnly(adminH.HapusMK))
	privat.Handle("GET /admin/kelas", adminOnly(adminH.DaftarKelas))
	privat.Handle("POST /admin/kelas", adminOnly(adminH.SimpanKelas))
	privat.Handle("POST /admin/kelas/{id}/hapus", adminOnly(adminH.HapusKelas))
	privat.Handle("GET /admin/prasyarat", adminOnly(adminH.DaftarPrasyarat))
	privat.Handle("POST /admin/prasyarat", adminOnly(adminH.SimpanPrasyarat))
	privat.Handle("POST /admin/prasyarat/{id}/hapus", adminOnly(adminH.HapusPrasyarat))
	privat.Handle("GET /admin/nilai", adminOnly(adminH.DaftarNilai))
	privat.Handle("POST /admin/nilai", adminOnly(adminH.SimpanNilai))

	// studentOnly membatasi sebuah handler agar hanya bisa diakses role MAHASISWA.
	studentOnly := func(h http.HandlerFunc) http.Handler {
		return authMw.RequireRole("MAHASISWA", h)
	}
	privat.Handle("GET /krs", studentOnly(krsH.Dashboard))
	privat.Handle("GET /krs/isi", studentOnly(krsH.FormIsi))
	privat.Handle("POST /krs/kelas", studentOnly(krsH.TambahKelas))
	privat.Handle("POST /krs/kelas/{id}/hapus", studentOnly(krsH.HapusKelas))
	privat.Handle("POST /krs/ajukan", studentOnly(krsH.Ajukan))
	privat.Handle("GET /krs/tunggu", studentOnly(krsH.Tunggu))
	privat.Handle("GET /krs/lembar", studentOnly(krsH.Lembar))

	// dosenOnly membatasi sebuah handler agar hanya bisa diakses role DOSEN_WALI.
	dosenOnly := func(h http.HandlerFunc) http.Handler {
		return authMw.RequireRole("DOSEN_WALI", h)
	}
	privat.Handle("GET /bimbingan", dosenOnly(dosenH.Bimbingan))
	privat.Handle("GET /bimbingan/{id}", dosenOnly(dosenH.Detail))
	// proteksiAsal menolak keputusan dosen yang dikirim dari situs lain (anti-CSRF).
	proteksiAsal := http.NewCrossOriginProtection()
	privat.Handle("POST /bimbingan/{id}/setujui", proteksiAsal.Handler(dosenOnly(dosenH.Setujui)))
	privat.Handle("POST /bimbingan/{id}/revisi", proteksiAsal.Handler(dosenOnly(dosenH.MintaRevisi)))

	mux.Handle("/", authMw.RequireLogin(privat))
	return mux
}

// bukaDB membuka pool koneksi MySQL, memverifikasi koneksi dengan Ping,
// dan mengatur batas jumlah serta umur koneksi.
func bukaDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	// Batasi jumlah koneksi agar tidak membebani database.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	// Daur ulang koneksi setiap 5 menit agar tidak basi.
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("database terhubung")
	return db, nil
}
