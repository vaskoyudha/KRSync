// Pemilik: Vasco — Task 6: uji route dan wiring.
// Berkas ini menguji alur web end-to-end (login, bimbingan, approval, rekap,
// lembar KRS) terhadap database MySQL nyata. Di-skip bila TEST_DB_DSN kosong.
package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/vaskoyudha/krsync/internal/config"
)

// testWeb menyiapkan database MySQL terisolasi (schema+seed), memakai ulang
// TEST_DB_DSN, lalu mengembalikan koneksi DB dan handler mux siap uji.
func testWeb(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run MySQL web integration tests")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName, cfg.MultiStatements, cfg.ParseTime = "", true, true
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	name := fmt.Sprintf("krsync_web_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name); err != nil {
			t.Error(err)
		}
	})
	cfg.DBName = name
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, path := range []string{"../../db/schema.sql", "../../db/seed.sql"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(data)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
	t.Chdir("../..")
	return db, newMux(db, config.Config{})
}

// requestWeb menjalankan satu request HTTP ke handler uji dan memastikan
// status respons sesuai `want` (gagal test bila berbeda).
func requestWeb(t *testing.T, app http.Handler, cookie *http.Cookie, method, path string, form url.Values, want int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, w.Code, want, w.Body.String())
	}
	return w
}

// loginWeb melakukan POST /login lalu mengambil cookie session yang di-set.
func loginWeb(t *testing.T, app http.Handler, email, password string) *http.Cookie {
	t.Helper()
	w := requestWeb(t, app, nil, "POST", "/login", url.Values{"email": {email}, "password": {password}}, http.StatusSeeOther)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "session" {
			return cookie
		}
	}
	t.Fatal("login did not set a session cookie")
	return nil
}

// TestBerandaPublikDanLogin memastikan tamu melihat landing page dan user
// yang sudah login melihat dashboard pada route yang sama.
func TestBerandaPublikDanLogin(t *testing.T) {
	_, app := testWeb(t)
	guest := requestWeb(t, app, nil, "GET", "/", nil, http.StatusOK).Body.String()
	if !strings.Contains(guest, "Mulai dari sini") || !strings.Contains(guest, "Masuk ke KRSync") {
		t.Fatal("beranda tamu tidak menampilkan landing page")
	}
	budi := loginWeb(t, app, "budi@krsync.test", "mhs123")
	dash := requestWeb(t, app, budi, "GET", "/", nil, http.StatusOK).Body.String()
	if !strings.Contains(dash, "Selamat datang, Budi Santoso") || strings.Contains(dash, "Mulai dari sini") {
		t.Fatal("beranda user login tidak menampilkan dashboard")
	}
}

// TestApprovalDosenWali menguji alur menyetujui/meminta revisi KRS oleh
// dosen wali, termasuk validasi catatan, deteksi form usang, dan hasil akhir.
func TestApprovalDosenWali(t *testing.T) {
	db, app := testWeb(t)
	if _, err := db.Exec("UPDATE mahasiswa SET dosen_wali_id = NULL WHERE id = 4"); err != nil {
		t.Fatal(err)
	}
	dosen := loginWeb(t, app, "dosen@krsync.test", "dosen123")
	budi := loginWeb(t, app, "budi@krsync.test", "mhs123")
	requestWeb(t, app, nil, "GET", "/bimbingan", nil, http.StatusSeeOther)
	requestWeb(t, app, budi, "GET", "/bimbingan/1", nil, http.StatusForbidden)
	requestWeb(t, app, dosen, "GET", "/bimbingan/4", nil, http.StatusNotFound)
	requestWeb(t, app, dosen, "POST", "/bimbingan/4/setujui", nil, http.StatusNotFound)
	requestWeb(t, app, dosen, "POST", "/bimbingan/4/revisi", url.Values{"catatan": {"Ubah jadwal"}}, http.StatusNotFound)
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/setujui", nil, http.StatusUnprocessableEntity)

	requestWeb(t, app, budi, "POST", "/krs/ajukan", nil, http.StatusSeeOther)
	list := requestWeb(t, app, dosen, "GET", "/bimbingan", nil, http.StatusOK).Body.String()
	if !strings.Contains(list, "Budi Santoso") || !strings.Contains(list, "DIAJUKAN") || strings.Contains(list, "Eko Wijaya") {
		t.Fatal("daftar bimbingan tidak menampilkan mahasiswa dan status yang tepat")
	}
	detail := requestWeb(t, app, dosen, "GET", "/bimbingan/1", nil, http.StatusOK).Body.String()
	if !strings.Contains(detail, "Basis Data") || !strings.Contains(detail, `/bimbingan/1/setujui`) {
		t.Fatal("detail KRS diajukan tidak menampilkan mata kuliah dan aksi approval")
	}
	pengajuan := formPengajuan(detail)
	pengajuan.Set("catatan", " \t ")
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/revisi", pengajuan, http.StatusBadRequest)
	pengajuan.Set("catatan", " Tambahkan Pemrograman Web ")
	w := requestWeb(t, app, dosen, "POST", "/bimbingan/1/revisi", pengajuan, http.StatusSeeOther)
	if w.Header().Get("Location") != "/bimbingan" {
		t.Fatalf("redirect revisi: %q", w.Header().Get("Location"))
	}
	dash := requestWeb(t, app, budi, "GET", "/krs", nil, http.StatusOK).Body.String()
	if !strings.Contains(dash, "REVISI") || !strings.Contains(dash, "Tambahkan Pemrograman Web") {
		t.Fatal("mahasiswa tidak dapat melihat status dan catatan revisi")
	}
	requestWeb(t, app, budi, "POST", "/krs/kelas", url.Values{"kelas_paralel_id": {"2"}}, http.StatusSeeOther)
	requestWeb(t, app, budi, "POST", "/krs/ajukan", nil, http.StatusSeeOther)
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/setujui", pengajuan, http.StatusUnprocessableEntity)
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/revisi", pengajuan, http.StatusUnprocessableEntity)
	detailBaru := requestWeb(t, app, dosen, "GET", "/bimbingan/1", nil, http.StatusOK).Body.String()
	pengajuanBaru := formPengajuan(detailBaru)
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/setujui", pengajuanBaru, http.StatusSeeOther)
	approved := requestWeb(t, app, dosen, "GET", "/bimbingan/1", nil, http.StatusOK).Body.String()
	if !strings.Contains(approved, "DISETUJUI_TERKUNCI") || !strings.Contains(approved, "Pemrograman Web") ||
		strings.Contains(approved, `/bimbingan/1/setujui`) || strings.Contains(approved, `/bimbingan/1/revisi`) {
		t.Fatal("KRS terkunci harus menampilkan kelas terbaru tanpa aksi approval/revisi")
	}
	requestWeb(t, app, dosen, "POST", "/bimbingan/1/setujui", nil, http.StatusUnprocessableEntity)
	var status, catatan string
	var waktu sql.NullTime
	if err := db.QueryRow("SELECT status_krs, catatan_dosen, approved_at FROM krs WHERE id = 1").Scan(&status, &catatan, &waktu); err != nil {
		t.Fatal(err)
	}
	if status != "DISETUJUI_TERKUNCI" || catatan != "Tambahkan Pemrograman Web" || !waktu.Valid {
		t.Fatalf("status=%q, catatan=%q, approved_at=%v", status, catatan, waktu)
	}
}

// formPengajuan mengekstrak field tersembunyi (krs_id, versi_pengajuan) dari
// halaman detail untuk dipakai sebagai payload form keputusan dosen.
func formPengajuan(html string) url.Values {
	form := url.Values{}
	fields := regexp.MustCompile(`<input type="hidden" name="(krs_id|versi_pengajuan)" value="([^"]*)">`)
	for _, m := range fields.FindAllStringSubmatch(html, -1) {
		form.Set(m[1], m[2])
	}
	return form
}

// TestKeputusanDosenMenolakPermintaanLintasOrigin memastikan aksi dosen
// ditolak (403) bila request berasal dari origin berbeda (proteksi CSRF).
func TestKeputusanDosenMenolakPermintaanLintasOrigin(t *testing.T) {
	_, app := testWeb(t)
	dosen := loginWeb(t, app, "dosen@krsync.test", "dosen123")
	for _, aksi := range []string{"setujui", "revisi"} {
		r := httptest.NewRequest("POST", "http://krsync.test/bimbingan/1/"+aksi, nil)
		r.AddCookie(dosen)
		r.Header.Set("Sec-Fetch-Site", "same-site")
		r.Header.Set("Origin", "http://lain.krsync.test")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("POST %s lintas origin: status %d, want 403", aksi, w.Code)
		}
	}
}

// TestRekapProdi menguji rekap kelas: angka terisi/antrean, entri dibatalkan
// dan kelas terhapus tidak ikut terhitung, serta pembatasan akses role.
func TestRekapProdi(t *testing.T) {
	db, app := testWeb(t)
	admin := loginWeb(t, app, "admin@krsync.test", "admin123")
	dosen := loginWeb(t, app, "dosen@krsync.test", "dosen123")
	requestWeb(t, app, nil, "GET", "/admin/rekap", nil, http.StatusSeeOther)
	requestWeb(t, app, dosen, "GET", "/admin/rekap", nil, http.StatusForbidden)
	seeded := requestWeb(t, app, admin, "GET", "/admin/rekap", nil, http.StatusOK).Body.String()
	for _, want := range []string{
		"Basis Data|A|R101|1 / 1|2",
		"Basis Data Lanjut|A|R104|0 / 40|0",
		"Pemrograman Mobile|A|R103|0 / 40|0",
		"Pemrograman Web|A|R102|0 / 40|0",
	} {
		assertRekapRow(t, seeded, want)
	}

	// A second active enrolment, a cancelled entry, and a cancelled queue
	// entry must not inflate either count when the two tables are joined.
	for _, query := range []string{
		"INSERT INTO krs_detail (krs_id, kelas_paralel_id, status_baris) VALUES (2, 1, 'AKTIF'), (3, 1, 'DIBATALKAN')",
		"INSERT INTO daftar_tunggu (mahasiswa_id, kelas_paralel_id, status_antre) VALUES (4, 1, 'BATAL')",
		"UPDATE kelas_paralel SET deleted_at = NOW() WHERE id = 2",
		"UPDATE mata_kuliah SET deleted_at = NOW() WHERE id = 3",
		"INSERT INTO kelas_paralel (mk_id, semester_id, kode_kelas, hari, jam_mulai, jam_selesai, ruangan, kuota_maksimal) VALUES (1, 2, 'LAMA', 'SENIN', '08:00:00', '09:40:00', 'R999', 10)",
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	body := requestWeb(t, app, admin, "GET", "/admin/rekap", nil, http.StatusOK).Body.String()
	assertRekapRow(t, body, "Basis Data|A|R101|2 / 1|2")
	for _, hidden := range []string{"R102", "R103", "R999"} {
		if strings.Contains(body, hidden) {
			t.Errorf("rekap menampilkan kelas yang tidak aktif: %s", hidden)
		}
	}
}

// assertRekapRow memastikan satu baris rekap tertentu muncul di HTML body.
func assertRekapRow(t *testing.T, body, want string) {
	t.Helper()
	parts := strings.Split(want, "|")
	row := "<td>" + strings.Join(parts, "</td><td>") + "</td>"
	compact := strings.Join(strings.Fields(body), " ")
	if !strings.Contains(strings.ReplaceAll(compact, "> <", "><"), row) {
		t.Errorf("rekap tidak memiliki baris %q", want)
	}
}

// TestLembarKRSSiapCetak memastikan halaman lembar KRS memuat data penting
// (nama, NIM, semester, mata kuliah, total SKS, tombol cetak).
func TestLembarKRSSiapCetak(t *testing.T) {
	_, app := testWeb(t)
	budi := loginWeb(t, app, "budi@krsync.test", "mhs123")
	body := requestWeb(t, app, budi, "GET", "/krs/lembar", nil, http.StatusOK).Body.String()
	for _, want := range []string{
		"<h1>Lembar Rencana Studi</h1>", "Budi Santoso", "2304130001", "2025/2026 GANJIL",
		"Basis Data", "Total SKS", "Dosen Wali", `onclick="window.print()"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("lembar KRS tidak memuat %q", want)
		}
	}
}
