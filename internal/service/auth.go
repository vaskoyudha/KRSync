// Pemilik: Vasco — Task 4: service auth.
// Berkas ini berisi service autentikasi (login/logout akun user).
package service

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// ValidasiError menandai kesalahan input yang aman ditampilkan ke pengguna.
type ValidasiError struct {
	Pesan string
}

func (e *ValidasiError) Error() string { return e.Pesan }

// AuthService menangani login, pemetaan token session ke user, dan logout.
type AuthService struct {
	Users    *repository.UserRepo
	Sessions *repository.SessionRepo
}

// Login memverifikasi email dan password, lalu membuat session baru.
// Mengembalikan token session bila berhasil.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	// Normalisasi email: buang spasi dan jadikan huruf kecil.
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return "", &ValidasiError{Pesan: "Email dan password wajib diisi"}
	}

	// Ambil hash password akun berdasarkan email.
	id, hash, active, err := s.Users.HashByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) {
		return "", model.ErrLoginGagal
	}
	if err != nil {
		return "", err
	}
	if !active {
		return "", model.ErrAkunNonaktif
	}
	// Bandingkan password dengan hash bcrypt.
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", model.ErrLoginGagal
	}
	// Buat dan kembalikan token session baru.
	return s.Sessions.Buat(ctx, id)
}

// UserDariToken mengambil user aktif pemilik token session.
func (s *AuthService) UserDariToken(ctx context.Context, token string) (model.User, error) {
	return s.Sessions.UserDariToken(ctx, token)
}

// Logout menghapus session sehingga token tidak bisa dipakai lagi.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.Sessions.Hapus(ctx, token)
}
