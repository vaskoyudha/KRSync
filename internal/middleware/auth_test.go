// Pemilik: Vasco — Task 5: uji middleware.
// Berkas ini menguji middleware autentikasi: pengambilan user dari context
// dan pembatasan akses berdasarkan role.
package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vaskoyudha/krsync/internal/model"
)

// TestUserDari memastikan UserDari mengembalikan user yang benar dari context
// dan gagal bila context tidak memuat user.
func TestUserDari(t *testing.T) {
	if _, ok := UserDari(context.Background()); ok {
		t.Fatal("context kosong tidak boleh menghasilkan user")
	}

	ctx := context.WithValue(context.Background(), ctxKey{}, model.User{ID: 7, Role: "MAHASISWA"})
	u, ok := UserDari(ctx)
	if !ok || u.ID != 7 {
		t.Fatalf("expected user id 7, got %+v ok=%v", u, ok)
	}
}

// TestRequireRole memastikan RequireRole menolak (403) tanpa user/role salah
// dan meloloskan (200) bila role cocok.
func TestRequireRole(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cases := []struct {
		nama string
		ctx  context.Context
		want int
	}{
		{"tanpa user", context.Background(), http.StatusForbidden},
		{
			"role tidak cocok",
			context.WithValue(context.Background(), ctxKey{}, model.User{ID: 1, Role: "MAHASISWA"}),
			http.StatusForbidden,
		},
		{
			"role cocok",
			context.WithValue(context.Background(), ctxKey{}, model.User{ID: 1, Role: "ADMIN_PRODI"}),
			http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(tc.ctx)
			rec := httptest.NewRecorder()
			(&Auth{}).RequireRole("ADMIN_PRODI", okHandler).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
