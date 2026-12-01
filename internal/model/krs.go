package model

const (
	StatusDraft     = "DRAFT"
	StatusDiajukan  = "DIAJUKAN"
	StatusRevisi    = "REVISI"
	StatusDisetujui = "DISETUJUI_TERKUNCI"
	StatusPerubahan = "MASA_PERUBAHAN"
	StatusFinal     = "TERKUNCI_FINAL"

	BarisAktif = "AKTIF"
	BarisBatal = "DIBATALKAN"

	AntreMenunggu     = "MENUNGGU"
	AntreDipromosikan = "DIPROMOSIKAN"
	AntreGagal        = "GAGAL"
	AntreBatal        = "BATAL"
)

type KRS struct {
	ID             int64
	MahasiswaID    int64
	SemesterID     int64
	StatusKRS      string
	TotalSKS       int
	CatatanDosen   string
	VersiPengajuan string // representasi submitted_at yang dipakai untuk mendeteksi form lama
}

type KRSDetail struct {
	ID             int64
	KRSID          int64
	KelasParalelID int64
	StatusBaris    string
	MkNama         string
	KodeKelas      string
	SKS            int
}

type DaftarTunggu struct {
	ID             int64
	MahasiswaID    int64
	KelasParalelID int64
	StatusAntre    string
	MkNama         string
	KodeKelas      string
}

type RingkasanBimbingan struct {
	ID          int64
	NIM         string
	Nama        string
	IPSTerakhir float64
	StatusKRS   string
}

type RekapKelas struct {
	KelasParalelID int64
	MkNama         string
	KodeKelas      string
	Ruangan        string
	KuotaMaksimal  int
	JumlahTerisi   int
	JumlahMenunggu int
}
