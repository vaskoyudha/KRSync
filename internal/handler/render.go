// Pemilik: Vasco — Task 3: renderer template.
// Berkas ini berisi renderer template HTML beserta layout bersama.
package handler

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

// Renderer menyimpan satu set template per halaman. Setiap halaman
// dirender di dalam layout yang sama agar header, sidebar, dan footer
// konsisten.
type Renderer struct {
	tpl map[string]*template.Template
}

// funcs berisi helper function yang bisa dipakai di dalam template.
var funcs = template.FuncMap{
	// add_one menambah satu; dipakai untuk penomoran baris di template.
	"add_one": func(n int) int { return n + 1 },
	// asset mengembalikan URL statis dengan query versi dari waktu ubah file,
	// sehingga browser tidak memakai CSS/JS lama dari cache setelah diubah.
	"asset": func(path string) string {
		info, err := os.Stat("public/" + path)
		if err != nil {
			return "/static/" + path
		}
		return fmt.Sprintf("/static/%s?v=%d", path, info.ModTime().Unix())
	},
}

// NewRenderer memuat semua template halaman. Setiap task yang menambah
// file template WAJIB menambahkan path-nya di sini.
func NewRenderer() *Renderer {
	halaman := []string{
		"home.html",
		"auth/login.html",
		"admin/semester.html",
		"admin/kurikulum.html",
		"admin/mk.html",
		"admin/kelas.html",
		"admin/prasyarat.html",
		"admin/nilai.html",
		"admin/rekap.html",
		"mahasiswa/dashboard.html",
		"mahasiswa/isi-krs.html",
		"mahasiswa/tunggu.html",
		"mahasiswa/lembar.html",
		"dosen/bimbingan.html",
		"dosen/detail.html",
	}

	// Siapkan map template lalu rakit tiap halaman di atas layout bersama.
	rd := &Renderer{tpl: make(map[string]*template.Template)}
	for _, file := range halaman {
		// Gabungkan layout, header, sidebar, footer dengan halaman tujuan.
		rd.tpl[file] = template.Must(template.New("layout").Funcs(funcs).ParseFiles(
			"templates/layout.html",
			"templates/header.html",
			"templates/sidebar.html",
			"templates/footer.html",
			"templates/"+file,
		))
	}
	return rd
}

// Tampil merender halaman dengan status 200.
func (rd *Renderer) Tampil(w http.ResponseWriter, file string, data any) {
	rd.TampilStatus(w, http.StatusOK, file, data)
}

// TampilStatus merender halaman ke buffer terlebih dahulu supaya respons
// tidak setengah jadi ketika template gagal dieksekusi, lalu mengirim
// status HTTP yang diminta.
func (rd *Renderer) TampilStatus(w http.ResponseWriter, status int, file string, data any) {
	t, ok := rd.tpl[file]
	if !ok {
		log.Printf("render %s: template belum terdaftar", file)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render %s: %v", file, err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
