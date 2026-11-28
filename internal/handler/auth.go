package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

type AuthForm struct {
	Email string
	Error string
	User  *model.User
	Title string
}

type AuthHandler struct {
	Svc          *service.AuthService
	View         *Renderer
	CookieSecure bool
}

func (h *AuthHandler) FormLogin(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "auth/login.html", AuthForm{Title: "Masuk"})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.PostFormValue("email")
	token, err := h.Svc.Login(r.Context(), email, r.PostFormValue("password"))

	if errors.Is(err, model.ErrLoginGagal) || errors.Is(err, model.ErrAkunNonaktif) {
		msg := "Email atau password salah"
		if errors.Is(err, model.ErrAkunNonaktif) {
			msg = "Akun tidak aktif, hubungi Admin Prodi"
		}
		h.View.TampilStatus(w, http.StatusUnauthorized, "auth/login.html",
			AuthForm{Title: "Masuk", Email: email, Error: msg})
		return
	}
	var ve *service.ValidasiError
	if errors.As(err, &ve) {
		h.View.TampilStatus(w, http.StatusBadRequest, "auth/login.html",
			AuthForm{Title: "Masuk", Email: email, Error: ve.Pesan})
		return
	}
	if err != nil {
		log.Printf("login: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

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

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		_ = h.Svc.Logout(r.Context(), c.Value)
	}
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
