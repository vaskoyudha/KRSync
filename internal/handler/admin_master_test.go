// Pemilik: Fariz — Task 13: uji CRUD master.
// Berkas ini menguji helper handler dan registrasi template admin.
package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/service"
)

// TestHandlerHelpers menguji atoiDefault, idDariPath, dan pemetaan error gagal.
func TestHandlerHelpers(t *testing.T) {
	if got := atoiDefault("42", 0); got != 42 {
		t.Fatalf("atoiDefault(42) = %d, want 42", got)
	}
	if got := atoiDefault("abc", 7); got != 7 {
		t.Fatalf("atoiDefault(abc) = %d, want 7", got)
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/mk/15/edit", nil)
	req.SetPathValue("id", "15")
	rec := httptest.NewRecorder()
	if id, ok := idDariPath(rec, req); !ok || id != 15 {
		t.Fatalf("idDariPath = (%d, %v), want (15, true)", id, ok)
	}

	badReq := httptest.NewRequest(http.MethodGet, "/admin/mk/0/edit", nil)
	badReq.SetPathValue("id", "0")
	badRec := httptest.NewRecorder()
	if _, ok := idDariPath(badRec, badReq); ok || badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid id, got ok=%v code=%d", ok, badRec.Code)
	}

	cases := []struct {
		err  error
		want int
	}{
		{&service.ValidasiError{Pesan: "input salah"}, http.StatusBadRequest},
		{model.ErrNotFound, http.StatusNotFound},
		{errors.New("db down"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		gagal(w, tc.err)
		if w.Code != tc.want {
			t.Fatalf("gagal(%v) = %d, want %d", tc.err, w.Code, tc.want)
		}
	}
}

// TestNewRendererParsesAdminTemplates memastikan template admin terdaftar di renderer.
func TestNewRendererParsesAdminTemplates(t *testing.T) {
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	rd := NewRenderer()
	for _, f := range []string{
		"admin/semester.html",
		"admin/kurikulum.html",
		"admin/mk.html",
		"admin/kelas.html",
		"admin/prasyarat.html",
		"admin/nilai.html",
	} {
		if rd.tpl[f] == nil {
			t.Fatalf("template %s not registered", f)
		}
	}
}
