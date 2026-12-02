// Pemilik: Vasco — Task 3: beranda.
// Berkas ini berisi handler untuk halaman umum seperti beranda.
package handler

import (
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
)

// HalamanHandler menangani halaman-halaman umum yang tidak butuh role khusus.
type HalamanHandler struct {
	View *Renderer
}

// Home menampilkan halaman beranda. Bila user sudah login, data user
// disertakan agar header menampilkan nama dan menu yang sesuai.
func (h *HalamanHandler) Home(w http.ResponseWriter, r *http.Request) {
	// Ambil user dari context (diisi RequireLogin); boleh kosong bila publik.
	var user *model.User
	if u, ok := middleware.UserDari(r.Context()); ok {
		user = &u
	}
	h.View.Tampil(w, "home.html", map[string]any{"Title": "Beranda", "User": user})
}
