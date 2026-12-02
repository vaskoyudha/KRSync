// Pemilik: Vasco — Task 1: konfigurasi aplikasi.
// Package config bertanggung jawab membaca konfigurasi aplikasi dari file
// .env dan variabel environment (alamat server, DSN database, opsi cookie).
package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config menampung seluruh nilai konfigurasi aplikasi.
type Config struct {
	Addr         string // alamat bind server HTTP, mis. ":8080"
	DBDSN        string // Data Source Name koneksi MySQL
	CookieSecure bool   // true bila cookie session hanya boleh via HTTPS
}

// Load memuat file .env (jika ada), lalu membaca konfigurasi dari environment.
// DB_DSN wajib diisi; bila kosong akan mengembalikan error.
func Load() (Config, error) {
	// Muat .env bila tersedia; kegagalan diabaikan agar tetap jalan di produksi.
	_ = godotenv.Load()

	// Susun konfigurasi dengan nilai default untuk ADDR.
	cfg := Config{
		Addr:         getEnv("ADDR", ":8080"),
		DBDSN:        os.Getenv("DB_DSN"),
		CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
	}
	// DSN database wajib ada, jika tidak aplikasi tidak bisa berjalan.
	if cfg.DBDSN == "" {
		return cfg, errors.New("DB_DSN belum di-set (cek file .env)")
	}
	return cfg, nil
}

// getEnv mengembalikan nilai environment untuk key, atau def bila kosong.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
