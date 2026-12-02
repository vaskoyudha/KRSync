// Pemilik: Vasco — Task 4: uji auth.
// Berkas ini berisi unit test untuk validasi login.
package service

import (
	"context"
	"errors"
	"testing"
)

// TestLogin_EmptyInput memastikan email/password kosong ditolak dengan ValidasiError.
func TestLogin_EmptyInput(t *testing.T) {
	s := &AuthService{}

	cases := []struct {
		nama     string
		email    string
		password string
	}{
		{"email kosong", "", "rahasia"},
		{"password kosong", "admin@krsync.test", ""},
		{"keduanya kosong", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := s.Login(context.Background(), tc.email, tc.password)
			var ve *ValidasiError
			if !errors.As(err, &ve) {
				t.Fatalf("expected ValidasiError, got %v", err)
			}
			if ve.Pesan == "" {
				t.Fatal("pesan validasi tidak boleh kosong")
			}
		})
	}
}

// TestLogin_EmailDinormalisasi memastikan email yang hanya berisi spasi tetap ditolak.
func TestLogin_EmailDinormalisasi(t *testing.T) {
	s := &AuthService{}

	// Email kosong setelah trim/lowercase harus tetap ditolak sebelum
	// menyentuh repository (yang bernilai nil pada test ini).
	_, err := s.Login(context.Background(), "   ", "rahasia")
	var ve *ValidasiError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidasiError, got %v", err)
	}
}
