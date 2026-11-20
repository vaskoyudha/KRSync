# State Diagram — Status KRS, Baris KRS, dan Daftar Tunggu

Dokumen ini menjadi kontrak untuk `service.TransisiStatus` (Task 15) dan
`WaitlistService` (Task 16). Jika implementasi berbeda dari dokumen ini,
dokumen menjadi acuan kecuali ada perubahan desain yang disepakati.

## 1. Status KRS

| Status | Makna |
|---|---|
| `DRAFT` | KRS sedang disusun mahasiswa |
| `DIAJUKAN` | KRS telah diajukan kepada Dosen Wali |
| `REVISI` | KRS dikembalikan untuk diperbaiki |
| `DISETUJUI_TERKUNCI` | KRS disetujui dan terkunci |
| `MASA_PERUBAHAN` | Periode perubahan KRS dibuka |
| `TERKUNCI_FINAL` | KRS final dan tidak dapat diubah |

```mermaid
stateDiagram-v2
    [*] --> DRAFT
    DRAFT --> DIAJUKAN: AJUKAN
    DIAJUKAN --> REVISI: MINTA_REVISI
    REVISI --> DIAJUKAN: AJUKAN
    DIAJUKAN --> DISETUJUI_TERKUNCI: SETUJUI
    DISETUJUI_TERKUNCI --> MASA_PERUBAHAN: BUKA_PERUBAHAN
    MASA_PERUBAHAN --> TERKUNCI_FINAL: KUNCI_FINAL
    TERKUNCI_FINAL --> [*]
```

| Status awal | Aksi | Status tujuan | Pelaku |
|---|---|---|---|
| — | Buat KRS | `DRAFT` | Sistem |
| `DRAFT` | `AJUKAN` | `DIAJUKAN` | Mahasiswa |
| `DIAJUKAN` | `MINTA_REVISI` | `REVISI` | Dosen Wali |
| `REVISI` | `AJUKAN` | `DIAJUKAN` | Mahasiswa |
| `DIAJUKAN` | `SETUJUI` | `DISETUJUI_TERKUNCI` | Dosen Wali |
| `DISETUJUI_TERKUNCI` | `BUKA_PERUBAHAN` | `MASA_PERUBAHAN` | Belum ditentukan |
| `MASA_PERUBAHAN` | `KUNCI_FINAL` | `TERKUNCI_FINAL` | Belum ditentukan |

Transisi yang tidak tercantum pada tabel ditolak. Service mengembalikan
`ValidasiError` dengan pesan `Aksi X tidak diizinkan dari status Y`.

Perubahan status harus memakai guarded update berdasarkan status sebelumnya
(`WHERE id = ? AND status_krs = ?`) agar request bersamaan tidak menimpa
transisi yang lebih dahulu berhasil. Saat transisi `DRAFT` atau `REVISI`
menjadi `DIAJUKAN`, kolom `submitted_at` diisi.

## 2. Aturan pengisian KRS

- Mahasiswa hanya dapat menambah atau membatalkan kelas saat status KRS
  `DRAFT` atau `REVISI`.
- Status `DIAJUKAN`, `DISETUJUI_TERKUNCI`, `MASA_PERUBAHAN`, dan
  `TERKUNCI_FINAL` tidak dapat diedit. Untuk `MASA_PERUBAHAN`, perilaku
  mengikuti CRUD matrix dan tetap tidak dapat diedit pada tahap ini.
- Aksi `AJUKAN` hanya dapat dilakukan jika terdapat minimal satu baris
  `krs_detail` berstatus `AKTIF`.
- Total SKS dihitung dari baris `AKTIF`, bukan dari seluruh riwayat detail.

## 3. Status baris KRS (`krs_detail.status_baris`)

| Status | Makna | Dihitung ke SKS/kuota? |
|---|---|---|
| `AKTIF` | Kelas sedang diambil | Ya |
| `DIBATALKAN` | Kelas pernah diambil lalu dibatalkan | Tidak |

Baris detail tidak dihapus secara fisik. Pembatalan mengubah status menjadi
`DIBATALKAN`, sehingga riwayat tetap tersedia. Kombinasi
`(krs_id, kelas_paralel_id)` unik. Jika kelas yang sama ditambahkan kembali,
baris yang sama diaktifkan kembali.

## 4. Status daftar tunggu (`daftar_tunggu.status_antre`)

| Status | Makna |
|---|---|
| `MENUNGGU` | Masih berada dalam antrean FIFO |
| `DIPROMOSIKAN` | Mendapat kursi dan baris KRS aktif dibuat |
| `GAGAL` | Giliran tiba, tetapi KRS/kandidat tidak memenuhi syarat |
| `BATAL` | Status cadangan; pembatalan antrean tidak termasuk fitur tahap 1 |

Urutan antrean ditentukan berdasarkan `daftar_tunggu.id` secara menaik.

## 5. Promosi daftar tunggu

Promosi dijalankan setiap kali satu kursi kelas dilepas. Dalam satu transaksi:

1. Kunci baris kelas dan hitung ulang jumlah kursi yang terisi.
2. Ambil kandidat MENUNGGU paling lama menggunakan `ORDER BY id LIMIT 1
   FOR UPDATE SKIP LOCKED`.
3. Kandidat hanya dapat dipromosikan jika KRS-nya berstatus `DRAFT`, `REVISI`,
   atau `DIAJUKAN`, serta lolos seluruh validasi penambahan kelas.
4. Jika kandidat tidak memenuhi syarat, ubah status antreannya menjadi `GAGAL`
   lalu lanjutkan ke kandidat berikutnya.
5. Jika memenuhi syarat, buat/aktifkan baris `krs_detail`, ubah antrean menjadi
   `DIPROMOSIKAN`, dan perbarui total SKS KRS dalam transaksi yang sama.
6. Berhenti jika kuota penuh atau antrean habis.

## 6. Hal yang belum ditetapkan

- Aktor/proses yang menjalankan `BUKA_PERUBAHAN` belum ditentukan.
- Aktor/proses yang menjalankan `KUNCI_FINAL` belum ditentukan.
- Pembukaan periode perubahan tidak mengubah hak edit KRS pada tahap ini;
  perubahan tetap mengikuti CRUD matrix.
