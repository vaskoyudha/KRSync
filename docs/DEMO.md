# KRSync — Demo & Acceptance Script

Skrip penerimaan (Task 21) untuk memverifikasi seluruh aturan bisnis KRSync
pada database yang baru di-seed. Setiap pemeriksaan berisi langkah klik yang
persis dan hasil yang diharapkan.

## Prasyarat

```bash
# MySQL 8.0.16+ (CHECK constraint ditegakkan) dan Go 1.26+
make schema DB_NAME=krsync
make seed   DB_NAME=krsync
make dev            # http://localhost:8080
```

Untuk menjalankan ulang satu bagian yang mengubah state, seed ulang datanya
lebih dulu:

```bash
mysql -u app -p krsync < db/schema.sql   # atau DB_NAME=... pada make
make seed DB_NAME=krsync
```

## Akun demo

| Peran | Email | Password |
|---|---|---|
| Admin Prodi | `admin@krsync.test` | `admin123` |
| Dosen Wali (Dr. Bambang Sutrisno) | `dosen@krsync.test` | `dosen123` |
| Mahasiswa — Budi Santoso (IPS 3.25) | `budi@krsync.test` | `mhs123` |
| Mahasiswa — Citra Lestari (IPS 2.75) | `citra@krsync.test` | `mhs123` |
| Mahasiswa — Dian Pratama (IPS 2.10) | `dian@krsync.test` | `mhs123` |
| Mahasiswa — Eko Wijaya (IPS 1.80) | `eko@krsync.test` | `mhs123` |

## Matriks data seed

| Skenario | Data |
|---|---|
| Mata kuliah kasus copyright | Basis Data, Pemrograman Web, Pemrograman Mobile, Basis Data Lanjut |
| Prasyarat | Basis Data Lanjut = `AND`(Basis Data) + `OR`(Web, Mobile), semua `nilai_min = 2.00` |
| Kurikulum lama + ekuivalensi | Pemrograman Web (K2024) ⇔ Pemrograman Web (K2018) |
| Pita SKS | IPS 3.25 → 24, 2.75 → 21, 2.10 → 18, 1.80 → 15 |
| Riwayat nilai | Budi: Basis Data A + Web K2018 B · Citra: Basis Data B + Mobile C · Dian: Basis Data C · Eko: — |
| Kelas penuh | Basis Data kelas A, `kuota_maksimal = 1`, terisi 1 |
| Daftar tunggu | Citra dan Dian antre (`MENUNGGU`) di kelas penuh |
| Konflik jadwal + ruangan | Web B `SENIN 08:00–09:40` dan Mobile B `SENIN 09:00–10:40`, keduanya `A101` |
| Peran | 1 admin, 1 dosen wali, 4 mahasiswa; semua mahasiswa punya dosen wali |

## Pemeriksaan penerimaan

> Jalankan berurutan. Bagian 8 dan 9 mengubah state mahasiswa; seed ulang
> sebelum bagian tersebut bila sudah menjalankan bagian lain.

### 1. Admin melihat rekap kelas

1. Login `admin@krsync.test` / `admin123`.
2. Buka **Rekap** (`/admin/rekap`).

Diharapkan tabel memuat baris:

| Mata Kuliah | Kelas | Ruangan | Terisi / Kuota | Menunggu |
|---|---|---|---|---|
| Basis Data | A | R101 | 1 / 1 | 2 |
| Basis Data Lanjut | A | R104 | 0 / 40 | 0 |
| Pemrograman Mobile | A | R103 | 0 / 40 | 0 |
| Pemrograman Web | A | R102 | 0 / 40 | 0 |

Kelas yang di-soft-delete atau milik semester non-aktif tidak boleh muncul.

### 2. Admin menambah mata kuliah

1. Login admin → **Mata Kuliah** (`/admin/mk`).
2. Isi kode `IF999`, nama `MK Uji Demo`, SKS `3`, semester `2`, kurikulum 2024.
3. Simpan.

Diharapkan mata kuliah baru muncul di daftar dan tidak merusak halaman rekap.

### 3. Batas SKS ditampilkan dan ditegakkan

1. Login `budi@krsync.test`; dashboard menampilkan **Batas SKS 24**.
2. Login `eko@krsync.test`; dashboard menampilkan **Batas SKS 15**.

Batas atas ini ditegakkan oleh `SKSMelebihi` (pesan `Batas SKS 24 terlampaui`);
batas persisnya diuji oleh `TestBatasSKS` (lihat bagian otomatis).

### 4. Prasyarat `OR` lolos lewat jalur Web

1. Login `citra@krsync.test` (lulus Basis Data B + Mobile C).
2. Buka **Isi KRS** (`/krs/isi`), tambahkan **Basis Data Lanjut** kelas A.

Diharapkan kelas ditambahkan (redirect `303`, kembali ke form) karena cabang
`OR` terpenuhi oleh Mobile C. Hal yang sama berlaku untuk Budi lewat
ekuivalensi Web K2018.

### 5. Prasyarat gagal dan pesan menyebut semua MK kurang

1. Login `dian@krsync.test` (hanya lulus Basis Data C).
2. Tambahkan **Basis Data Lanjut** kelas A.

Diharapkan ditolak `400` dengan pesan
`Prasyarat belum terpenuhi: [Pemrograman Mobile Pemrograman Web]`
(cabang `OR` belum terpenuhi). Untuk Eko (tanpa nilai) pesan juga menyebut
`Basis Data`.

### 6. Bentrok jadwal ditolak

1. Login `eko@krsync.test`; seed ulang bila Eko sudah punya kelas.
2. Tambahkan **Pemrograman Web kelas B** (`SENIN 08:00–09:40`).
3. Tambahkan **Pemrograman Mobile kelas B** (`SENIN 09:00–10:40`).

Diharapkan penambahan kedua ditolak `400` dengan pesan
`Bentrok jadwal dengan Pemrograman Web` (irisan waktu terdeteksi oleh
`BentrokJadwal`). Kedua kelas juga memakai ruangan `A101` yang sama; konflik
ruangan divalidasi oleh `BentrokRuangan` dan diuji di `TestBentrokRuangan`.

### 7. Kelas penuh masuk daftar tunggu

1. Login `eko@krsync.test`.
2. Tambahkan **Basis Data kelas A** (kuota 1, sudah terisi).

Diharapkan redirect ke `/krs/tunggu?pesan=antre`; Eko tercatat `MENUNGGU`.

### 8. Promosi daftar tunggu menjaga kuota

1. Seed ulang data.
2. Login `budi@krsync.test` (pemegang kursi kelas penuh) dan hapus **Basis Data
   kelas A** dari KRS.
3. Login `citra@krsync.test`; kursi kini dimiliki Citra (antrean FIFO).
4. Buka rekap sebagai admin.

Diharapkan `Basis Data A` tetap `Terisi 1 / 1`; `Menunggu` turun dari 2 menjadi 1.

### 9. Siklus persetujuan dosen wali

1. Seed ulang. Login `budi@krsync.test` → **Ajukan KRS** (`POST /krs/ajukan`).
2. Login `dosen@krsync.test` → **Bimbingan** (`/bimbingan`); Budi tampil dengan
   status `DIAJUKAN`.
3. Buka detail `/bimbingan/1`; klik **Minta Revisi** dengan catatan kosong →
   ditolak `400` (`Catatan revisi wajib diisi`).
4. Ulangi dengan catatan `Tambahkan Pemrograman Web` → redirect ke `/bimbingan`.
5. Login Budi; dashboard menampilkan status `REVISI` dan catatan tersebut.
6. Budi menambah kelas lalu **Ajukan** lagi.
7. Dosen membuka detail (versi pengajuan baru) dan klik **Setujui**.
8. Status menjadi `DISETUJUI_TERKUNCI`; tombol Setujui/Revisi hilang, dan
   `approved_at` terisi.

Mengirim keputusan dengan `versi_pengajuan` lama ditolak `422`
(`Pengajuan KRS sudah berubah...`). Endpoint juga menolak `POST` lintas origin
(`403`).

### 10. Lembar KRS siap cetak

1. Login `budi@krsync.test` → **Lembar KRS** (`/krs/lembar`).
2. Tekan **Cetak** (atau `Ctrl+P`).

Diharapkan kop `Lembar Rencana Studi`, nama/NIM/semester, daftar MK, `Total SKS`,
dan kolom tanda tangan tampil rapi pada satu halaman A4; sidebar dan tombol
hilang saat dicetak.

## Verifikasi otomatis

```bash
go build ./...
go vet ./...
gofmt -l .            # harus kosong
go test ./...         # unit test, tidak butuh database
make test-db TEST_DB_DSN='root@tcp(127.0.0.1:3306)/?parseTime=true&multiStatements=true'
```

`make test-db` menjalankan seluruh integrasi MySQL, termasuk:

- `TestTransisiStatus`
- `TestBatasSKS`, `TestCekPrasyarat`, `TestBentrokJadwal`, `TestBentrokRuangan`,
  `TestNilaiTerbaik`, `TestPetaNilai`
- `TestPromosikanTidakOverbookSaatKonkuren`
- `TestApprovalDosenWali`, `TestKeputusanDosenMenolakPermintaanLintasOrigin`
- `TestRekapProdi`, `TestLembarKRSSiapCetak`

Semua harus lulus pada database yang baru di-seed.
