// Pemilik: Vasco — Task 3: util handler.
// Berkas ini berisi helper kecil untuk parsing form dan penanganan error HTTP.
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

// pesanFlash memetakan kode query (?pesan=...) ke teks notifikasi
// yang ditampilkan setelah redirect (pola flash message).
var pesanFlash = map[string]string{
	"antre":    "Kelas penuh. Anda masuk daftar tunggu.",
	"ditambah": "Kelas ditambahkan ke KRS.",
	"dihapus":  "Kelas dihapus dari KRS.",
	"diajukan": "KRS diajukan ke Dosen Wali.",
}

// atoiDefault mengubah string ke int; mengembalikan def bila gagal.
func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

// int64Default mengubah string ke int64; mengembalikan def bila gagal.
func int64Default(s string, def int64) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return def
	}
	return n
}

// floatDefault mengubah string ke float64; mengembalikan def bila gagal.
func floatDefault(s string, def float64) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return f
}

// idDariPath mengambil parameter path "id" dan memvalidasinya sebagai int64 positif.
// Bila tidak valid, fungsi menulis respons 400 dan mengembalikan ok=false.
func idDariPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// gagal menerjemahkan error domain menjadi respons HTTP yang sesuai:
// validasi -> 400, tidak ditemukan -> 404, lainnya -> 500.
func gagal(w http.ResponseWriter, err error) {
	var ve *service.ValidasiError
	switch {
	case errors.As(err, &ve):
		// Input pengguna tidak lolos validasi bisnis.
		http.Error(w, ve.Pesan, http.StatusBadRequest)
	case errors.Is(err, model.ErrNotFound):
		// Data yang diminta tidak ada.
		http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
	default:
		// Error tak terduga; catat log dan sembunyikan detail dari klien.
		log.Printf("error: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
	}
}
