package handler

import (
	"errors"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

type DosenHandler struct {
	View *Renderer
	Svc  *service.DosenService
}

func (h *DosenHandler) Bimbingan(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.Svc.Bimbingan(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "dosen/bimbingan.html", map[string]any{
		"Title": "Mahasiswa Bimbingan", "User": u, "Daftar": daftar,
	})
}

func (h *DosenHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	h.renderDetail(w, r, id, http.StatusOK, "", "")
}

func (h *DosenHandler) renderDetail(w http.ResponseWriter, r *http.Request, id int64, status int, pesan, catatan string) {
	u, _ := middleware.UserDari(r.Context())
	hasil, err := h.Svc.Tinjau(r.Context(), u.ID, id)
	if err != nil {
		gagal(w, err)
		return
	}
	if status == http.StatusOK {
		catatan = hasil.KRS.CatatanDosen
	}
	h.View.TampilStatus(w, status, "dosen/detail.html", map[string]any{
		"Title": "Detail KRS Bimbingan", "User": u, "Bimbingan": hasil,
		"BolehPutuskan": hasil.KRS.StatusKRS == model.StatusDiajukan,
		"Error":         pesan, "Catatan": catatan,
	})
}

func (h *DosenHandler) Setujui(w http.ResponseWriter, r *http.Request) {
	h.putuskan(w, r, service.AksiSetujui)
}

func (h *DosenHandler) MintaRevisi(w http.ResponseWriter, r *http.Request) {
	h.putuskan(w, r, service.AksiMintaRevisi)
}

func (h *DosenHandler) putuskan(w http.ResponseWriter, r *http.Request, aksi string) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	u, _ := middleware.UserDari(r.Context())
	if err := r.ParseForm(); err != nil {
		h.renderDetail(w, r, id, http.StatusBadRequest, "Form keputusan tidak valid", "")
		return
	}
	catatan := r.PostForm.Get("catatan")
	krsID := int64Default(r.PostForm.Get("krs_id"), 0)
	err := h.Svc.Putuskan(r.Context(), u.ID, id, krsID, r.PostForm.Get("versi_pengajuan"), aksi, catatan)
	var ve *service.ValidasiError
	switch {
	case errors.Is(err, service.ErrCatatanRevisiWajib):
		h.renderDetail(w, r, id, http.StatusBadRequest, err.Error(), catatan)
	case errors.As(err, &ve):
		h.renderDetail(w, r, id, http.StatusUnprocessableEntity, ve.Pesan, catatan)
	case err != nil:
		gagal(w, err)
	default:
		http.Redirect(w, r, "/bimbingan", http.StatusSeeOther)
	}
}
