// Pemilik: Fariz — Task 11: model akademik.
// Package model berisi struct dan konstanta inti yang merepresentasikan
// data akademik (mahasiswa, kelas, mata kuliah, KRS, dan lainnya).
package model

// PrasyaratGrup adalah sekumpulan syarat mata kuliah dengan kondisi logika
// AND atau OR yang harus dipenuhi agar sebuah mata kuliah bisa diambil.
type PrasyaratGrup struct {
	ID      int64
	MkID    int64
	Kondisi string // "AND" | "OR"
	Items   []PrasyaratItem
}

// PrasyaratItem adalah satu mata kuliah prasyarat beserta nilai minimumnya.
type PrasyaratItem struct {
	MkID     int64
	MkNama   string
	NilaiMin float64
}

// KelasParalel merepresentasikan satu kelas yang ditawarkan pada suatu semester,
// lengkap dengan jadwal, ruangan, kuota, dan jumlah kursi yang sudah terisi.
type KelasParalel struct {
	ID            int64
	MkID          int64
	MkNama        string
	SKS           int
	SemesterID    int64
	KodeKelas     string
	DosenID       int64
	Hari          string
	JamMulai      string // "HH:MM"
	JamSelesai    string // "HH:MM"
	Ruangan       string
	KuotaMaksimal int
	JumlahTerisi  int
}

// Semester menyimpan informasi periode akademik dan statusnya
// (mis. sedang PENGISIAN_KRS atau sudah SELESAI).
type Semester struct {
	ID             int64
	TahunAjaran    string
	Periode        string
	StatusPeriode  string
	TanggalMulai   string // "YYYY-MM-DD"
	TanggalSelesai string // "YYYY-MM-DD"
}

// Kurikulum adalah daftar mata kuliah untuk satu angkatan/tahun tertentu.
type Kurikulum struct {
	ID         int64
	Kode       string
	Nama       string
	TahunMulai int
	IsActive   bool
}

// MataKuliah adalah mata kuliah yang terdaftar dalam sebuah kurikulum.
type MataKuliah struct {
	ID          int64
	KurikulumID int64
	Kode        string
	Nama        string
	SKS         int
	SemesterKe  int
}

// Ekuivalensi memetakan mata kuliah baru ke mata kuliah lama yang setara,
// dipakai saat penggantian kurikulum.
type Ekuivalensi struct {
	ID       int64
	MkBaruID int64
	MkLamaID int64
}
