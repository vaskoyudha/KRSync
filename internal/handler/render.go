package handler

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

// Renderer menyimpan satu set template per halaman. Setiap halaman
// dirender di dalam layout yang sama agar header, sidebar, dan footer
// konsisten.
type Renderer struct {
	tpl map[string]*template.Template
}

var funcs = template.FuncMap{
	"add_one": func(n int) int { return n + 1 },
}

// NewRenderer memuat semua template halaman. Setiap task yang menambah
// file template WAJIB menambahkan path-nya di sini.
func NewRenderer() *Renderer {
	halaman := []string{
		"home.html",
	}

	rd := &Renderer{tpl: make(map[string]*template.Template)}
	for _, file := range halaman {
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

// Tampil merender halaman ke buffer terlebih dahulu supaya respons tidak
// setengah jadi ketika template gagal dieksekusi.
func (rd *Renderer) Tampil(w http.ResponseWriter, file string, data any) {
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
	buf.WriteTo(w)
}
