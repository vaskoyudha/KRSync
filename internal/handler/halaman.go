package handler

import (
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
)

type HalamanHandler struct {
	View *Renderer
}

func (h *HalamanHandler) Home(w http.ResponseWriter, r *http.Request) {
	var user *model.User
	if u, ok := middleware.UserDari(r.Context()); ok {
		user = &u
	}
	h.View.Tampil(w, "home.html", map[string]any{"Title": "Beranda", "User": user})
}
