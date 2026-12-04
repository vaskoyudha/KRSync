// Pemilik: Vasco — Task 5: middleware login dan role.
// Berkas ini menyediakan middleware autentikasi dan otorisasi berbasis role.
package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

// ctxKey adalah tipe kunci privat untuk menyimpan data user di context request.
type ctxKey struct{}

// Auth membungkus AuthService untuk memvalidasi session dan role user.
type Auth struct {
	Svc *service.AuthService
}

// RequireLogin memastikan request memiliki cookie session yang valid.
// Bila tidak, user diarahkan ke /login; bila valid, data user disimpan
// ke context agar bisa dibaca handler dan middleware berikutnya.
func (a *Auth) RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ambil cookie session dari request.
		c, err := r.Cookie("session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		// Validasi token session ke database dan ambil user pemiliknya.
		u, err := a.Svc.UserDariToken(r.Context(), c.Value)
		if errors.Is(err, model.ErrNotFound) {
			// Session tidak dikenal/kedaluwarsa -> kembali ke halaman login.
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err != nil {
			// Kesalahan server saat mengecek session.
			log.Printf("cek session: %v", err)
			http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
			return
		}
		// Simpan user ke context lalu lanjutkan ke handler berikutnya.
		ctx := context.WithValue(r.Context(), ctxKey{}, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Optional mencoba mengisi data user dari cookie session, tetapi tetap
// melanjutkan request sebagai tamu bila tidak ada session yang valid.
// Dipakai halaman publik yang tampilannya berubah untuk user yang login.
func (a *Auth) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		u, err := a.Svc.UserDariToken(r.Context(), c.Value)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole membatasi akses berdasarkan role user.
// WAJIB dipasang SETELAH RequireLogin karena bergantung pada user di context.
func (a *Auth) RequireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ambil user dari context; tolak bila tidak ada atau role tidak cocok.
		u, ok := UserDari(r.Context())
		if !ok || u.Role != role {
			http.Error(w, "Anda tidak berhak mengakses halaman ini", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// UserDari mengambil data user yang sudah disimpan di context oleh RequireLogin.
// Nilai kedua bernilai false bila context tidak memuat user.
func UserDari(ctx context.Context) (model.User, bool) {
	u, ok := ctx.Value(ctxKey{}).(model.User)
	return u, ok
}
