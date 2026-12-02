// Pemilik: Vasco — Task 4: model user.
// Package model berisi definisi akun user dan error terkait autentikasi.
package model

import "errors"

var (
	// ErrEmailTerpakai terjadi saat mendaftarkan email yang sudah dipakai.
	ErrEmailTerpakai = errors.New("email sudah terdaftar")
	// ErrLoginGagal dipakai saat email/password tidak cocok.
	ErrLoginGagal = errors.New("email atau password salah")
	// ErrAkunNonaktif dipakai saat akun ada tetapi tidak boleh login.
	ErrAkunNonaktif = errors.New("akun tidak aktif")
)

// User tidak memuat password hash, jadi aman dikirim ke handler dan template.
type User struct {
	ID    int64
	Nama  string
	Email string
	Role  string
}
