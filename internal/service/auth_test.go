package service

import (
	"context"
	"errors"
	"testing"
)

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
