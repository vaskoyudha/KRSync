// Pemilik: Shofwan — Task 18: bimbingan dan keputusan dosen.
// Berkas ini berisi handler untuk dosen wali: daftar bimbingan dan
// keputusan KRS (setujui / minta revisi).
package handler

import (
	"errors"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

// DosenHandler menangani halaman dosen wali.
type DosenHandler struct {
	View *Renderer
	Svc  *service.DosenService
}

// Bimbingan menampilkan daftar mahasiswa bimbingan milik dosen yang login.
func (h *DosenHandler) Bimbingan(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.Svc.Bimbingan(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}
	// Hitung ringkasan status untuk kartu statistik di halaman bimbingan.
	diajukan, draft := 0, 0
	for _, d := range daftar {
		switch d.StatusKRS {
		case model.StatusDiajukan:
			diajukan++
		case model.StatusDraft:
			draft++
		}
	}
	h.View.Tampil(w, "dosen/bimbingan.html", map[string]any{
		"Title": "Mahasiswa Bimbingan", "User": u, "Daftar": daftar,
		"TotalBimbingan": len(daftar), "TotalDiajukan": diajukan, "TotalDraft": draft,
	})
}

// Detail menampilkan detail KRS satu mahasiswa bimbingan dengan status 200.
func (h *DosenHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	h.renderDetail(w, r, id, http.StatusOK, "", "")
}

// renderDetail mengambil data bimbingan lalu merender halaman detail
// dengan status HTTP dan pesan tertentu (dipakai untuk error validasi).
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

// Setujui memproses aksi persetujuan KRS oleh dosen wali.
func (h *DosenHandler) Setujui(w http.ResponseWriter, r *http.Request) {
	h.putuskan(w, r, service.AksiSetujui)
}

// MintaRevisi memproses aksi meminta revisi KRS oleh dosen wali.
func (h *DosenHandler) MintaRevisi(w http.ResponseWriter, r *http.Request) {
	h.putuskan(w, r, service.AksiMintaRevisi)
}

// putuskan menjalankan keputusan (aksi) pada satu KRS bimbingan.
// Error validasi ditampilkan kembali di halaman detail, bukan sebagai halaman error.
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
	// Jalankan aksi; versi_pengajuan dipakai untuk menolak form usang.
	err := h.Svc.Putuskan(r.Context(), u.ID, id, krsID, r.PostForm.Get("versi_pengajuan"), aksi, catatan)
	var ve *service.ValidasiError
	switch {
	case errors.Is(err, service.ErrCatatanRevisiWajib):
		// Revisi wajib disertai catatan untuk mahasiswa.
		h.renderDetail(w, r, id, http.StatusBadRequest, err.Error(), catatan)
	case errors.As(err, &ve):
		// Validasi bisnis lain gagal -> tampilkan pesan ke form.
		h.renderDetail(w, r, id, http.StatusUnprocessableEntity, ve.Pesan, catatan)
	case err != nil:
		gagal(w, err)
	default:
		// Sukses -> kembali ke daftar bimbingan.
		http.Redirect(w, r, "/bimbingan", http.StatusSeeOther)
	}
}
