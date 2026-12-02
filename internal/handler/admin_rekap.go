// Pemilik: Shofwan — Task 19: rekap prodi.
// Berkas ini berisi handler rekap kelas untuk Admin Prodi.
package handler

import (
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/service"
)

// AdminRekapHandler menampilkan rekap isi kelas per semester.
type AdminRekapHandler struct {
	View *Renderer
	Svc  *service.RekapService
}

// Daftar menampilkan rekap kelas pada semester aktif.
func (h *AdminRekapHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	semester, kelas, err := h.Svc.SemesterAktif(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	// Ringkas total keterisian untuk kartu statistik di halaman rekap.
	totalTerisi, totalKuota, totalMenunggu := 0, 0, 0
	for _, k := range kelas {
		totalTerisi += k.JumlahTerisi
		totalKuota += k.KuotaMaksimal
		totalMenunggu += k.JumlahMenunggu
	}
	h.View.Tampil(w, "admin/rekap.html", map[string]any{
		"Title": "Rekap Kelas", "User": u, "Semester": semester, "Kelas": kelas,
		"TotalKelas": len(kelas), "TotalTerisi": totalTerisi, "TotalKuota": totalKuota,
		"TotalMenunggu": totalMenunggu,
	})
}
