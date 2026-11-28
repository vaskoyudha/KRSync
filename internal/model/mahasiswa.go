package model

type RiwayatNilai struct {
	ID          int64
	MahasiswaID int64
	MkID        int64
	MkNama      string
	NilaiIndeks float64
	NilaiHuruf  string
	IsFinal     bool
}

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

type DosenWali struct {
	ID     int64
	UserID int64
	NIDN   string
	Nama   string
}
