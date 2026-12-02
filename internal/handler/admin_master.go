// Pemilik: Fariz — Task 13: CRUD master data.
// Berkas ini berisi handler CRUD data master oleh Admin Prodi
// (semester, kurikulum, mata kuliah, kelas, prasyarat, dan nilai).
package handler

import (
	"net/http"

	"github.com/vaskoyudha/krsync/internal/middleware"
	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// AdminMasterHandler mengelola data master akademik.
// Setiap field repository dipakai oleh endpoint terkait.
type AdminMasterHandler struct {
	View        *Renderer
	Semester    *repository.SemesterRepo
	Kurikulum   *repository.KurikulumRepo
	MK          *repository.MataKuliahRepo
	Prasyarat   *repository.PrasyaratRepo
	Ekuivalensi *repository.EkuivalensiRepo
	Kelas       *repository.KelasParalelRepo
	Mahasiswa   *repository.MahasiswaRepo
	DosenWali   *repository.DosenWaliRepo
	Nilai       *repository.RiwayatNilaiRepo
}

// DaftarSemester menampilkan daftar semua semester.
func (h *AdminMasterHandler) DaftarSemester(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.Semester.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/semester.html", map[string]any{
		"Title": "Semester", "User": u, "Daftar": daftar,
	})
}

// SimpanSemester membaca form dan menyimpan semester baru.
func (h *AdminMasterHandler) SimpanSemester(w http.ResponseWriter, r *http.Request) {
	s := model.Semester{
		TahunAjaran:    r.PostFormValue("tahun_ajaran"),
		Periode:        r.PostFormValue("periode"),
		StatusPeriode:  r.PostFormValue("status_periode"),
		TanggalMulai:   r.PostFormValue("tanggal_mulai"),
		TanggalSelesai: r.PostFormValue("tanggal_selesai"),
	}
	if _, err := h.Semester.Tambah(r.Context(), s); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/semester", http.StatusSeeOther)
}

// DaftarKurikulum menampilkan daftar semua kurikulum.
func (h *AdminMasterHandler) DaftarKurikulum(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.Kurikulum.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/kurikulum.html", map[string]any{
		"Title": "Kurikulum", "User": u, "Daftar": daftar,
	})
}

// FormEditKurikulum menampilkan daftar kurikulum dengan satu baris dalam mode edit.
func (h *AdminMasterHandler) FormEditKurikulum(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	u, _ := middleware.UserDari(r.Context())
	item, err := h.Kurikulum.CariByID(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	daftar, err := h.Kurikulum.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/kurikulum.html", map[string]any{
		"Title": "Edit Kurikulum", "User": u, "Daftar": daftar, "Edit": &item,
	})
}

// SimpanKurikulum membaca form dan menyimpan kurikulum baru.
func (h *AdminMasterHandler) SimpanKurikulum(w http.ResponseWriter, r *http.Request) {
	k := model.Kurikulum{
		Kode:       r.PostFormValue("kode"),
		Nama:       r.PostFormValue("nama"),
		TahunMulai: atoiDefault(r.PostFormValue("tahun_mulai"), 0),
		IsActive:   r.PostFormValue("is_active") == "1",
	}
	if _, err := h.Kurikulum.Tambah(r.Context(), k); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/kurikulum", http.StatusSeeOther)
}

// UbahKurikulum memperbarui data kurikulum yang sudah ada.
func (h *AdminMasterHandler) UbahKurikulum(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	k := model.Kurikulum{
		ID:         id,
		Kode:       r.PostFormValue("kode"),
		Nama:       r.PostFormValue("nama"),
		TahunMulai: atoiDefault(r.PostFormValue("tahun_mulai"), 0),
		IsActive:   r.PostFormValue("is_active") == "1",
	}
	if err := h.Kurikulum.Ubah(r.Context(), k); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/kurikulum", http.StatusSeeOther)
}

// DaftarMK menampilkan daftar mata kuliah beserta daftar kurikulum untuk filter.
func (h *AdminMasterHandler) DaftarMK(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.MK.Semua(r.Context(), 0)
	if err != nil {
		gagal(w, err)
		return
	}
	kurikulumList, err := h.Kurikulum.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/mk.html", map[string]any{
		"Title": "Mata Kuliah", "User": u, "Daftar": daftar, "KurikulumList": kurikulumList,
	})
}

// FormEditMK menampilkan daftar mata kuliah dengan satu baris dalam mode edit.
func (h *AdminMasterHandler) FormEditMK(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	u, _ := middleware.UserDari(r.Context())
	item, err := h.MK.CariByID(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	daftar, err := h.MK.Semua(r.Context(), 0)
	if err != nil {
		gagal(w, err)
		return
	}
	kurikulumList, err := h.Kurikulum.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/mk.html", map[string]any{
		"Title": "Edit Mata Kuliah", "User": u, "Daftar": daftar, "KurikulumList": kurikulumList, "Edit": &item,
	})
}

// SimpanMK membaca form dan menyimpan mata kuliah baru.
func (h *AdminMasterHandler) SimpanMK(w http.ResponseWriter, r *http.Request) {
	m := model.MataKuliah{
		KurikulumID: int64Default(r.PostFormValue("kurikulum_id"), 0),
		Kode:        r.PostFormValue("kode"),
		Nama:        r.PostFormValue("nama"),
		SKS:         atoiDefault(r.PostFormValue("sks"), 0),
		SemesterKe:  atoiDefault(r.PostFormValue("semester_ke"), 0),
	}
	if _, err := h.MK.Tambah(r.Context(), m); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/mk", http.StatusSeeOther)
}

// UbahMK memperbarui data mata kuliah yang sudah ada.
func (h *AdminMasterHandler) UbahMK(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	m := model.MataKuliah{
		ID:          id,
		KurikulumID: int64Default(r.PostFormValue("kurikulum_id"), 0),
		Kode:        r.PostFormValue("kode"),
		Nama:        r.PostFormValue("nama"),
		SKS:         atoiDefault(r.PostFormValue("sks"), 0),
		SemesterKe:  atoiDefault(r.PostFormValue("semester_ke"), 0),
	}
	if err := h.MK.Ubah(r.Context(), m); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/mk", http.StatusSeeOther)
}

// DaftarKelas menampilkan kelas paralel pada semester aktif (atau semester
// terbaru bila tidak ada yang aktif), beserta data pendukung untuk form.
func (h *AdminMasterHandler) DaftarKelas(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	semesterList, err := h.Semester.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	var semID int64
	if semAktif, err := h.Semester.Aktif(r.Context()); err == nil {
		semID = semAktif.ID
	} else if len(semesterList) > 0 {
		semID = semesterList[0].ID
	}
	daftar, err := h.Kelas.Semua(r.Context(), semID)
	if err != nil {
		gagal(w, err)
		return
	}
	mkList, err := h.MK.Semua(r.Context(), 0)
	if err != nil {
		gagal(w, err)
		return
	}
	dosenList, err := h.DosenWali.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/kelas.html", map[string]any{
		"Title": "Kelas Paralel", "User": u, "Daftar": daftar,
		"SemesterList": semesterList, "MKList": mkList, "DosenList": dosenList,
	})
}

// SimpanKelas membaca form dan menyimpan kelas paralel baru.
func (h *AdminMasterHandler) SimpanKelas(w http.ResponseWriter, r *http.Request) {
	k := model.KelasParalel{
		SemesterID:    int64Default(r.PostFormValue("semester_id"), 0),
		MkID:          int64Default(r.PostFormValue("mk_id"), 0),
		KodeKelas:     r.PostFormValue("kode_kelas"),
		DosenID:       int64Default(r.PostFormValue("dosen_id"), 0),
		Hari:          r.PostFormValue("hari"),
		JamMulai:      r.PostFormValue("jam_mulai"),
		JamSelesai:    r.PostFormValue("jam_selesai"),
		Ruangan:       r.PostFormValue("ruangan"),
		KuotaMaksimal: atoiDefault(r.PostFormValue("kuota_maksimal"), 0),
	}
	if _, err := h.Kelas.Tambah(r.Context(), k); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/kelas", http.StatusSeeOther)
}

// DaftarPrasyarat menampilkan daftar prasyarat/ekuivalensi beserta daftar MK.
func (h *AdminMasterHandler) DaftarPrasyarat(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	daftar, err := h.Prasyarat.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	mkList, err := h.MK.Semua(r.Context(), 0)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "admin/prasyarat.html", map[string]any{
		"Title": "Prasyarat & Ekuivalensi", "User": u, "Daftar": daftar, "MKList": mkList,
	})
}

// SimpanPrasyarat membuat grup prasyarat lalu menambahkan satu item ke dalamnya.
func (h *AdminMasterHandler) SimpanPrasyarat(w http.ResponseWriter, r *http.Request) {
	mkID := int64Default(r.PostFormValue("mk_id"), 0)
	kondisi := r.PostFormValue("grup_kondisi")
	mkSyaratID := int64Default(r.PostFormValue("mk_prasyarat_id"), 0)
	nilaiMin := floatDefault(r.PostFormValue("nilai_min"), model.NilaiLulus)

	grupID, err := h.Prasyarat.TambahGrup(r.Context(), mkID, kondisi)
	if err != nil {
		gagal(w, err)
		return
	}
	if err := h.Prasyarat.TambahItem(r.Context(), grupID, mkSyaratID, nilaiMin); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/prasyarat", http.StatusSeeOther)
}

// DaftarNilai menampilkan riwayat nilai seorang mahasiswa (default: mahasiswa
// pertama) beserta data pendukung untuk form input nilai.
func (h *AdminMasterHandler) DaftarNilai(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	mhsList, err := h.Mahasiswa.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	mkList, err := h.MK.Semua(r.Context(), 0)
	if err != nil {
		gagal(w, err)
		return
	}
	semList, err := h.Semester.Semua(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}

	mhsID := int64Default(r.URL.Query().Get("mahasiswa_id"), 0)
	if mhsID == 0 && len(mhsList) > 0 {
		mhsID = mhsList[0].ID
	}
	var daftar []model.RiwayatNilai
	if mhsID > 0 {
		daftar, err = h.Nilai.Semua(r.Context(), mhsID)
		if err != nil {
			gagal(w, err)
			return
		}
	}

	h.View.Tampil(w, "admin/nilai.html", map[string]any{
		"Title": "Input Nilai", "User": u, "Daftar": daftar,
		"MahasiswaList": mhsList, "MKList": mkList, "SemesterList": semList,
	})
}

// SimpanNilai membaca form dan menyimpan satu nilai final mahasiswa.
func (h *AdminMasterHandler) SimpanNilai(w http.ResponseWriter, r *http.Request) {
	n := model.RiwayatNilai{
		MahasiswaID: int64Default(r.PostFormValue("mahasiswa_id"), 0),
		MkID:        int64Default(r.PostFormValue("mk_id"), 0),
		NilaiHuruf:  r.PostFormValue("nilai_huruf"),
		NilaiIndeks: floatDefault(r.PostFormValue("nilai_indeks"), 0),
		IsFinal:     true,
	}
	semID := int64Default(r.PostFormValue("semester_id"), 0)
	if err := h.Nilai.Simpan(r.Context(), n, semID); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/nilai", http.StatusSeeOther)
}

// HapusSemester menonaktifkan semester (soft delete).
func (h *AdminMasterHandler) HapusSemester(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	if err := h.Semester.Hapus(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/semester", http.StatusSeeOther)
}

// HapusKurikulum menonaktifkan kurikulum (soft delete).
func (h *AdminMasterHandler) HapusKurikulum(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	if err := h.Kurikulum.Hapus(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/kurikulum", http.StatusSeeOther)
}

// HapusMK menonaktifkan mata kuliah (soft delete).
func (h *AdminMasterHandler) HapusMK(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	if err := h.MK.Hapus(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/mk", http.StatusSeeOther)
}

// HapusKelas menonaktifkan kelas paralel (soft delete).
func (h *AdminMasterHandler) HapusKelas(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	if err := h.Kelas.Hapus(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/kelas", http.StatusSeeOther)
}

// HapusPrasyarat menghapus satu grup prasyarat beserta itemnya.
func (h *AdminMasterHandler) HapusPrasyarat(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	if err := h.Prasyarat.HapusGrup(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/admin/prasyarat", http.StatusSeeOther)
}
