// Pemilik: Saghita — Task 15: service KRS.
// Berkas ini berisi service inti KRS: aturan transisi status, validasi
// penambahan kelas, dan alur isi/pengajuan KRS mahasiswa.
package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
	"github.com/vaskoyudha/krsync/internal/repository"
)

// Nama-nama aksi yang memicu transisi status KRS.
const (
	AksiAjukan        = "AJUKAN"
	AksiSetujui       = "SETUJUI"
	AksiMintaRevisi   = "MINTA_REVISI"
	AksiBukaPerubahan = "BUKA_PERUBAHAN"
	AksiKunciFinal    = "KUNCI_FINAL"
)

// transisi memetakan status saat ini → aksi → status berikutnya.
// Menjadi sumber tunggal kebenaran machine state KRS.
var transisi = map[string]map[string]string{
	model.StatusDraft: {
		AksiAjukan: model.StatusDiajukan,
	},
	model.StatusDiajukan: {
		AksiSetujui:     model.StatusDisetujui,
		AksiMintaRevisi: model.StatusRevisi,
	},
	model.StatusRevisi: {
		AksiAjukan: model.StatusDiajukan,
	},
	model.StatusDisetujui: {
		AksiBukaPerubahan: model.StatusPerubahan,
	},
	model.StatusPerubahan: {
		AksiKunciFinal: model.StatusFinal,
	},
}

// TransisiStatus mengembalikan status tujuan untuk aksi dari status tertentu,
// atau ValidasiError bila transisi tidak diizinkan.
func TransisiStatus(dari, aksi string) (string, error) {
	ke, ok := transisi[dari][aksi]
	if !ok {
		return "", &ValidasiError{Pesan: fmt.Sprintf("Aksi %s tidak diizinkan dari status %s", aksi, dari)}
	}
	return ke, nil
}

// ValidasiService menjalankan aturan bisnis untuk penambahan kelas ke KRS.
type ValidasiService struct {
	Mahasiswa   *repository.MahasiswaRepo
	Riwayat     *repository.RiwayatNilaiRepo
	Prasyarat   *repository.PrasyaratRepo
	Ekuivalensi *repository.EkuivalensiRepo
	Kelas       *repository.KelasParalelRepo
}

// CekTambahKelas menjalankan seluruh aturan bisnis sebelum satu kelas
// ditambahkan ke KRS. Dipakai oleh TambahKelas dan oleh waitlist promotion.
// Pembacaan dilakukan di luar transaksi promosi karena satu-satunya state
// bersama lintas-request adalah jumlah kursi, yang sudah dikunci di dalam tx.
func (s *ValidasiService) CekTambahKelas(
	ctx context.Context,
	mhs model.Mahasiswa,
	krs model.KRS,
	kandidat model.KelasParalel,
) error {
	diambil, err := s.Kelas.KelasDiambil(ctx, krs.ID)
	if err != nil {
		return err
	}

	// 1. Cek duplikasi kelas atau mata kuliah yang sama
	for _, k := range diambil {
		if k.ID == kandidat.ID {
			return &ValidasiError{Pesan: fmt.Sprintf("Kelas %s (%s) sudah ada di KRS", kandidat.MkNama, kandidat.KodeKelas)}
		}
		if k.MkID == kandidat.MkID {
			return &ValidasiError{Pesan: fmt.Sprintf("Mata kuliah %s sudah diambil di kelas lain", kandidat.MkNama)}
		}
	}

	// 2. Bentrok jadwal
	if bentrok := BentrokJadwal(kandidat, diambil); len(bentrok) > 0 {
		return &ValidasiError{Pesan: fmt.Sprintf("Bentrok jadwal dengan %s", bentrok[0].MkNama)}
	}

	// 3. Batas SKS
	batas := BatasSKS(mhs.IPSTerakhir)
	if SKSMelebihi(krs.TotalSKS, kandidat.SKS, batas) {
		return &ValidasiError{Pesan: fmt.Sprintf("Batas SKS %d terlampaui", batas)}
	}

	// 4. Prasyarat + ekuivalensi MK lama
	riwayat, err := s.Riwayat.Semua(ctx, mhs.ID)
	if err != nil {
		return err
	}
	nilai := PetaNilai(riwayat)

	petaEku, err := s.Ekuivalensi.PetaSemua(ctx)
	if err != nil {
		return err
	}
	for baru, lama := range petaEku {
		for _, old := range lama {
			if v, ok := nilai[old]; ok && v > nilai[baru] {
				nilai[baru] = v
			}
		}
	}

	grup, err := s.Prasyarat.GrupUntukMK(ctx, kandidat.MkID)
	if err != nil {
		return err
	}
	if hasil := CekPrasyarat(grup, nilai); !hasil.Lolos {
		return &ValidasiError{Pesan: hasil.Pesan()}
	}

	return nil
}

// KRSService mengatur alur KRS mahasiswa: ambil, tambah/hapus kelas, ajukan.
type KRSService struct {
	KRS       *repository.KRSRepo
	Detail    *repository.KRSDetailRepo
	Kelas     *repository.KelasParalelRepo
	Mahasiswa *repository.MahasiswaRepo
	Semester  *repository.SemesterRepo
	Tunggu    *repository.DaftarTungguRepo
	Validasi  *ValidasiService
	Waitlist  *WaitlistService
}

// Ambil mengembalikan KRS semester aktif milik user, membuat DRAFT bila belum ada.
func (s *KRSService) Ambil(ctx context.Context, userID int64) (model.KRS, model.Mahasiswa, error) {
	mhs, err := s.Mahasiswa.CariByUserID(ctx, userID)
	if err != nil {
		return model.KRS{}, mhs, err
	}
	sem, err := s.Semester.Aktif(ctx)
	if err != nil {
		return model.KRS{}, mhs, err
	}

	krs, err := s.KRS.CariAktif(ctx, mhs.ID, sem.ID)
	if errors.Is(err, model.ErrNotFound) {
		id, err := s.KRS.Tambah(ctx, mhs.ID, sem.ID)
		if err != nil {
			return model.KRS{}, mhs, err
		}
		krs = model.KRS{
			ID:          id,
			MahasiswaID: mhs.ID,
			SemesterID:  sem.ID,
			StatusKRS:   model.StatusDraft,
		}
		return krs, mhs, nil
	}
	if err != nil {
		return model.KRS{}, mhs, err
	}
	return krs, mhs, nil
}

// TambahKelas menambahkan satu kelas ke KRS; bila kelas penuh, mahasiswa masuk
// daftar tunggu dan bool kedua bernilai true.
func (s *KRSService) TambahKelas(ctx context.Context, krsID, kelasID int64) (bool, error) {
	krs, err := s.KRS.CariByID(ctx, krsID)
	if err != nil {
		return false, err
	}
	if !bolehUbahKRS(krs.StatusKRS) {
		return false, &ValidasiError{Pesan: "KRS sudah diajukan dan tidak dapat diubah"}
	}

	sem, err := s.Semester.Aktif(ctx)
	if err != nil {
		return false, err
	}
	if !periodePengisianAktif(sem.StatusPeriode) {
		return false, &ValidasiError{Pesan: "Periode pengisian KRS tidak aktif"}
	}

	mhs, err := s.Mahasiswa.CariByID(ctx, krs.MahasiswaID)
	if err != nil {
		return false, err
	}
	kelas, err := s.Kelas.CariByID(ctx, kelasID)
	if err != nil {
		return false, err
	}
	if kelas.SemesterID != krs.SemesterID {
		return false, &ValidasiError{Pesan: "Kelas tidak tersedia pada semester aktif"}
	}

	if err := s.Validasi.CekTambahKelas(ctx, mhs, krs, kelas); err != nil {
		return false, err
	}

	terisi, err := s.Kelas.JumlahTerisi(ctx, kelasID)
	if err != nil {
		return false, err
	}
	if terisi >= kelas.KuotaMaksimal {
		if err := s.Tunggu.Antre(ctx, mhs.ID, kelasID); err != nil {
			return false, err
		}
		return true, nil
	}

	if err := s.Detail.Tambah(ctx, krsID, kelasID); err != nil {
		return false, err
	}
	if err := s.hitungUlangSKS(ctx, krsID); err != nil {
		return false, err
	}
	return false, nil
}

// HapusKelas membatalkan satu kelas dari KRS lalu mempromosikan antrean waitlist.
func (s *KRSService) HapusKelas(ctx context.Context, krsID, kelasID int64) error {
	krs, err := s.KRS.CariByID(ctx, krsID)
	if err != nil {
		return err
	}
	if !bolehUbahKRS(krs.StatusKRS) {
		return &ValidasiError{Pesan: "KRS sudah diajukan dan tidak dapat diubah"}
	}

	if err := s.Detail.Hapus(ctx, krsID, kelasID); err != nil {
		return err
	}
	if err := s.hitungUlangSKS(ctx, krsID); err != nil {
		return err
	}

	if s.Waitlist != nil {
		if err := s.Waitlist.Promosikan(ctx, kelasID); err != nil {
			return err
		}
	}
	return nil
}

// Ajukan mengajukan KRS ke dosen wali bila status dan isinya memenuhi syarat.
func (s *KRSService) Ajukan(ctx context.Context, krsID int64) error {
	krs, err := s.KRS.CariByID(ctx, krsID)
	if err != nil {
		return err
	}

	ke, err := TransisiStatus(krs.StatusKRS, AksiAjukan)
	if err != nil {
		return err
	}

	sem, err := s.Semester.Aktif(ctx)
	if err != nil {
		return err
	}
	if !periodePengisianAktif(sem.StatusPeriode) {
		return &ValidasiError{Pesan: "Periode pengisian KRS tidak aktif"}
	}

	detail, err := s.Detail.Semua(ctx, krsID)
	if err != nil {
		return err
	}
	adaAktif := false
	for _, d := range detail {
		if d.StatusBaris == model.BarisAktif {
			adaAktif = true
			break
		}
	}
	if !adaAktif {
		return &ValidasiError{Pesan: "Pilih minimal satu mata kuliah sebelum mengajukan KRS"}
	}

	return s.KRS.TandaiDiajukan(ctx, krsID, krs.StatusKRS, ke)
}

// hitungUlangSKS menjumlah SKS baris aktif dan menyimpannya ke KRS.
func (s *KRSService) hitungUlangSKS(ctx context.Context, krsID int64) error {
	detail, err := s.Detail.Semua(ctx, krsID)
	if err != nil {
		return err
	}
	total := 0
	for _, d := range detail {
		if d.StatusBaris == model.BarisAktif {
			total += d.SKS
		}
	}
	return s.KRS.UbahTotalSKS(ctx, krsID, total)
}

// bolehUbahKRS menandakan apakah status KRS masih bisa diubah isinya.
func bolehUbahKRS(status string) bool {
	return status == model.StatusDraft || status == model.StatusRevisi
}

// periodePengisianAktif menandakan apakah semester sedang dalam masa pengisian KRS.
func periodePengisianAktif(status string) bool {
	return status == "PENGISIAN_KRS" || status == "MASA_PERUBAHAN_KRS"
}
