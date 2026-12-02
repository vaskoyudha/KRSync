// Pemilik: Vasco — Task 1: logging request.
// Package middleware berisi middleware HTTP yang dapat dipasang di depan
// handler, seperti logging request dan pengecekan autentikasi/otorisasi.
package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logging mencatat metode, path, dan durasi setiap request HTTP yang masuk.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Catat waktu mulai sebelum handler dijalankan.
		mulai := time.Now()
		// Teruskan request ke handler berikutnya.
		next.ServeHTTP(w, r)
		// Cetak log setelah handler selesai beserta durasinya.
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(mulai))
	})
}
