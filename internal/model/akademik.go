package model

type PrasyaratGrup struct {
	ID      int64
	MkID    int64
	Kondisi string // "AND" | "OR"
	Items   []PrasyaratItem
}

type PrasyaratItem struct {
	MkID     int64
	MkNama   string
	NilaiMin float64
}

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

type Semester struct {
	ID             int64
	TahunAjaran    string
	Periode        string
	StatusPeriode  string
	TanggalMulai   string // "YYYY-MM-DD"
	TanggalSelesai string // "YYYY-MM-DD"
}

type Kurikulum struct {
	ID         int64
	Kode       string
	Nama       string
	TahunMulai int
	IsActive   bool
}

type MataKuliah struct {
	ID          int64
	KurikulumID int64
	Kode        string
	Nama        string
	SKS         int
	SemesterKe  int
}

type Ekuivalensi struct {
	ID       int64
	MkBaruID int64
	MkLamaID int64
}
