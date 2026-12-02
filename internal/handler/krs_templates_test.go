// Pemilik: Saghita — Task 17: uji template KRS.
// Berkas ini menguji bahwa template halaman mahasiswa berhasil di-parse.
package handler

import (
	"os"
	"testing"
)

// TestNewRendererParsesMahasiswaTemplates memastikan template mahasiswa terdaftar di renderer.
func TestNewRendererParsesMahasiswaTemplates(t *testing.T) {
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	rd := NewRenderer()
	for _, file := range []string{
		"mahasiswa/dashboard.html",
		"mahasiswa/isi-krs.html",
		"mahasiswa/tunggu.html",
		"mahasiswa/lembar.html",
	} {
		if _, ok := rd.tpl[file]; !ok {
			t.Errorf("template %s belum terdaftar di renderer", file)
		}
	}
}
