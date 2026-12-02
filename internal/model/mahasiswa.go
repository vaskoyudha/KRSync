// Pemilik: Fariz — Task 11: model mahasiswa.
// Package model berisi struct data mahasiswa, riwayat nilai, dan dosen wali.
package model

// RiwayatNilai adalah satu catatan nilai mata kuliah yang telah ditempuh
// mahasiswa pada semester lampau.
type RiwayatNilai struct {
	ID          int64
	MahasiswaID int64
	MkID        int64
	MkNama      string
	NilaiIndeks float64
	NilaiHuruf  string
	IsFinal     bool
}

// Mahasiswa adalah profil akademik mahasiswa yang terhubung ke akun user.
type Mahasiswa struct {
	ID          int64
	UserID      int64
	NIM         string
	Nama        string
	Angkatan    int
	KurikulumID int64
	DosenWaliID int64 // 0 = belum punya dosen wali (kolom NULL)
	IPSTerakhir float64
}

// DosenWali adalah profil dosen pembimbing akademik mahasiswa.
type DosenWali struct {
	ID     int64
	UserID int64
	NIDN   string
	Nama   string
}
