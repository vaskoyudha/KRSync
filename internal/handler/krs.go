package handler

import (
	"errors"
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
	"github.com/vaskoyudha/krsync/internal/service"
)

type KRSHandler struct {
	View     *Renderer
	Svc      *service.KRSService
	Detail   *repository.KRSDetailRepo
	DaftarWT *repository.DaftarTungguRepo
	Kelas    *repository.KelasParalelRepo
	Semester *repository.SemesterRepo
	Mhs      *repository.MahasiswaRepo
}

func (h *KRSHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	h.renderDashboard(w, r, http.StatusOK, "")
}

func (h *KRSHandler) renderDashboard(w http.ResponseWriter, r *http.Request, status int, errMsg string) {
	u, _ := middleware.UserDari(r.Context())
	krs, mhs, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	sem, err := h.Semester.CariByID(r.Context(), krs.SemesterID)
	if err != nil {
		gagal(w, err)
		return
	}

	semuaDetail, err := h.Detail.Semua(r.Context(), krs.ID)
	if err != nil {
		gagal(w, err)
		return
	}
	var aktif []model.KRSDetail
	for _, d := range semuaDetail {
		if d.StatusBaris == model.BarisAktif {
			aktif = append(aktif, d)
		}
	}

	h.View.TampilStatus(w, status, "mahasiswa/dashboard.html", map[string]any{
		"Title":     "Dashboard Akademik",
		"User":      u,
		"Mahasiswa": mhs,
		"Semester":  sem,
		"KRS":       krs,
		"BatasSKS":  service.BatasSKS(mhs.IPSTerakhir),
		"Detail":    aktif,
		"BolehUbah": krs.StatusKRS == model.StatusDraft || krs.StatusKRS == model.StatusRevisi,
		"Pesan":     pesanFlash[r.URL.Query().Get("pesan")],
		"Error":     errMsg,
	})
}

func (h *KRSHandler) FormIsi(w http.ResponseWriter, r *http.Request) {
	h.renderFormIsi(w, r, http.StatusOK, "")
}

func (h *KRSHandler) renderFormIsi(w http.ResponseWriter, r *http.Request, status int, errMsg string) {
	u, _ := middleware.UserDari(r.Context())
	krs, mhs, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	daftarKelas, err := h.Kelas.Semua(r.Context(), krs.SemesterID)
	if err != nil {
		gagal(w, err)
		return
	}
	for i := range daftarKelas {
		terisi, err := h.Kelas.JumlahTerisi(r.Context(), daftarKelas[i].ID)
		if err != nil {
			gagal(w, err)
			return
		}
		daftarKelas[i].JumlahTerisi = terisi
	}

	h.View.TampilStatus(w, status, "mahasiswa/isi-krs.html", map[string]any{
		"Title":     "Isi KRS",
		"User":      u,
		"Mahasiswa": mhs,
		"KRS":       krs,
		"BatasSKS":  service.BatasSKS(mhs.IPSTerakhir),
		"Kelas":     daftarKelas,
		"BolehUbah": krs.StatusKRS == model.StatusDraft || krs.StatusKRS == model.StatusRevisi,
		"Pesan":     pesanFlash[r.URL.Query().Get("pesan")],
		"Error":     errMsg,
	})
}

func (h *KRSHandler) TambahKelas(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	krs, _, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	kelasID := int64Default(r.PostFormValue("kelas_paralel_id"), 0)
	if kelasID <= 0 {
		h.renderFormIsi(w, r, http.StatusBadRequest, "Kelas tidak valid")
		return
	}

	masukAntre, err := h.Svc.TambahKelas(r.Context(), krs.ID, kelasID)
	var ve *service.ValidasiError
	if errors.As(err, &ve) {
		h.renderFormIsi(w, r, http.StatusBadRequest, ve.Pesan)
		return
	}
	if err != nil {
		gagal(w, err)
		return
	}

	if masukAntre {
		http.Redirect(w, r, "/krs/tunggu?pesan=antre", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/krs/isi?pesan=ditambah", http.StatusSeeOther)
}

func (h *KRSHandler) HapusKelas(w http.ResponseWriter, r *http.Request) {
	kelasID, ok := idDariPath(w, r)
	if !ok {
		return
	}

	u, _ := middleware.UserDari(r.Context())
	krs, _, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	err = h.Svc.HapusKelas(r.Context(), krs.ID, kelasID)
	var ve *service.ValidasiError
	if errors.As(err, &ve) {
		h.renderDashboard(w, r, http.StatusBadRequest, ve.Pesan)
		return
	}
	if err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/krs?pesan=dihapus", http.StatusSeeOther)
}

func (h *KRSHandler) Ajukan(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	krs, _, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	err = h.Svc.Ajukan(r.Context(), krs.ID)
	var ve *service.ValidasiError
	if errors.As(err, &ve) {
		h.renderDashboard(w, r, http.StatusBadRequest, ve.Pesan)
		return
	}
	if err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/krs?pesan=diajukan", http.StatusSeeOther)
}

func (h *KRSHandler) Tunggu(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	mhs, err := h.Mhs.CariByUserID(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	daftar, err := h.DaftarWT.SemuaMilik(r.Context(), mhs.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	h.View.Tampil(w, "mahasiswa/tunggu.html", map[string]any{
		"Title":  "Daftar Tunggu",
		"User":   u,
		"Daftar": daftar,
		"Pesan":  pesanFlash[r.URL.Query().Get("pesan")],
	})
}

func (h *KRSHandler) Lembar(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	krs, mhs, err := h.Svc.Ambil(r.Context(), u.ID)
	if err != nil {
		gagal(w, err)
		return
	}

	sem, err := h.Semester.CariByID(r.Context(), krs.SemesterID)
	if err != nil {
		gagal(w, err)
		return
	}

	semuaDetail, err := h.Detail.Semua(r.Context(), krs.ID)
	if err != nil {
		gagal(w, err)
		return
	}
	var aktif []model.KRSDetail
	for _, d := range semuaDetail {
		if d.StatusBaris == model.BarisAktif {
			aktif = append(aktif, d)
		}
	}

	h.View.Tampil(w, "mahasiswa/lembar.html", map[string]any{
		"Title":     "Lembar KRS",
		"User":      u,
		"Mahasiswa": mhs,
		"Semester":  sem,
		"KRS":       krs,
		"Detail":    aktif,
	})
}
