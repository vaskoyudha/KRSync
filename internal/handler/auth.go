// Pemilik: Vasco — Task 5: handler login dan logout.
// Berkas ini berisi handler autentikasi: form login, proses login, dan logout.
package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

// AuthForm adalah data yang dikirim ke template auth/login.html.
type AuthForm struct {
	Email string // email yang diisi ulang saat gagal login
	Error string // pesan error untuk ditampilkan di form
	User  *model.User
	Title string
}

// AuthHandler menangani proses login dan logout.
type AuthHandler struct {
	Svc          *service.AuthService
	View         *Renderer
	CookieSecure bool // true -> cookie session hanya lewat HTTPS
}

// FormLogin menampilkan halaman form login kosong.
func (h *AuthHandler) FormLogin(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "auth/login.html", AuthForm{Title: "Masuk"})
}

// Login memproses email/password, lalu membuat session cookie bila berhasil.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.PostFormValue("email")
	token, err := h.Svc.Login(r.Context(), email, r.PostFormValue("password"))

	// Kredensial salah atau akun nonaktif -> tampilkan form dengan pesan.
	if errors.Is(err, model.ErrLoginGagal) || errors.Is(err, model.ErrAkunNonaktif) {
		msg := "Email atau password salah"
		if errors.Is(err, model.ErrAkunNonaktif) {
			msg = "Akun tidak aktif, hubungi Admin Prodi"
		}
		h.View.TampilStatus(w, http.StatusUnauthorized, "auth/login.html",
			AuthForm{Title: "Masuk", Email: email, Error: msg})
		return
	}
	// Error validasi input (mis. email kosong) -> 400.
	var ve *service.ValidasiError
	if errors.As(err, &ve) {
		h.View.TampilStatus(w, http.StatusBadRequest, "auth/login.html",
			AuthForm{Title: "Masuk", Email: email, Error: ve.Pesan})
		return
	}
	// Error server tak terduga.
	if err != nil {
		log.Printf("login: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	// Login sukses: simpan token session ke cookie selama 7 hari.
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout menghapus session di database dan mengosongkan cookie session.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Hapus session di server bila cookie ada (abaikan bila sudah tidak ada).
	if c, err := r.Cookie("session"); err == nil {
		_ = h.Svc.Logout(r.Context(), c.Value)
	}
	// Kosongkan cookie di browser dengan MaxAge negatif.
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
