// Pemilik: Saghita — Task 14: model KRS.
// Package model berisi konstanta status dan struct transaksi KRS,
// daftar tunggu, bimbingan, serta rekap kelas.
package model

const (
	// Status-status siklus hidup KRS, dari draft sampai terkunci final.
	StatusDraft     = "DRAFT"
	StatusDiajukan  = "DIAJUKAN"
	StatusRevisi    = "REVISI"
	StatusDisetujui = "DISETUJUI_TERKUNCI"
	StatusPerubahan = "MASA_PERUBAHAN"
	StatusFinal     = "TERKUNCI_FINAL"

	// Status baris detail KRS.
	BarisAktif = "AKTIF"
	BarisBatal = "DIBATALKAN"

	// Status antrean pada daftar tunggu kelas.
	AntreMenunggu     = "MENUNGGU"
	AntreDipromosikan = "DIPROMOSIKAN"
	AntreGagal        = "GAGAL"
	AntreBatal        = "BATAL"
)

// KRS (Kartu Rencana Studi) adalah dokumen pengambilan mata kuliah seorang
// mahasiswa pada satu semester.
type KRS struct {
	ID             int64
	MahasiswaID    int64
	SemesterID     int64
	StatusKRS      string
	TotalSKS       int
	CatatanDosen   string
	VersiPengajuan string // representasi submitted_at yang dipakai untuk mendeteksi form lama
}

// KRSDetail adalah satu baris mata kuliah yang diambil dalam sebuah KRS
// (menunjuk ke satu kelas paralel).
type KRSDetail struct {
	ID             int64
	KRSID          int64
	KelasParalelID int64
	StatusBaris    string
	MkNama         string
	KodeKelas      string
	SKS            int
}

// DaftarTunggu adalah antrean mahasiswa yang menunggu kursi pada sebuah kelas
// yang sudah penuh.
type DaftarTunggu struct {
	ID             int64
	MahasiswaID    int64
	KelasParalelID int64
	StatusAntre    string
	MkNama         string
	KodeKelas      string
}

// RingkasanBimbingan adalah data ringkas satu mahasiswa bimbingan dosen wali.
type RingkasanBimbingan struct {
	ID          int64
	NIM         string
	Nama        string
	IPSTerakhir float64
	StatusKRS   string
}

// RekapKelas merangkum isi satu kelas paralel: kapasitas dan antrean.
type RekapKelas struct {
	KelasParalelID int64
	MkNama         string
	KodeKelas      string
	Ruangan        string
	KuotaMaksimal  int
	JumlahTerisi   int
	JumlahMenunggu int
}
