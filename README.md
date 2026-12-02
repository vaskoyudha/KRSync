# KRSync

Sistem Kartu Rencana Studi (KRS) berbasis web, ditulis dengan **Go** dan template HTML server-side, memakai **MySQL**.

## Mulai Cepat

Panduan lengkap (database → website): **[`docs/CARA-MENJALANKAN-LOKAL.md`](docs/CARA-MENJALANKAN-LOKAL.md)**

Ringkasnya:

```bash
podman start krsync-mysql
cd /home/vyns/Documents/github/KRSync
go run ./cmd/web
```

Lalu buka <http://localhost:8090>.

## Login & Akun

Login di <http://localhost:8090/login>. **Tidak ada registrasi mandiri** — akun dibuat lewat seed/admin.

| Nama | Email | Role | Password |
|------|-------|------|----------|
| Admin Prodi | `admin@krsync.test` | `ADMIN_PRODI` | `admin123` |
| Dr. Bambang Sutrisno, M.Kom | `dosen@krsync.test` | `DOSEN_WALI` | `dosen123` |
| Budi Santoso | `budi@krsync.test` | `MAHASISWA` | `mhs123` |
| Citra Lestari | `citra@krsync.test` | `MAHASISWA` | `mhs123` |
| Dian Pratama | `dian@krsync.test` | `MAHASISWA` | `mhs123` |
| Eko Wijaya | `eko@krsync.test` | `MAHASISWA` | `mhs123` |

## Perintah Umum

```bash
make test       # unit test
make test-db    # test DB (butuh TEST_DB_DSN)
make lint       # go vet
make build      # build binary ./krsync
```

## Dokumentasi

- [`docs/CARA-MENJALANKAN-LOKAL.md`](docs/CARA-MENJALANKAN-LOKAL.md) — urutan menjalankan dari database sampai website
- [`docs/DEMO.md`](docs/DEMO.md) — skenario demo & acceptance
- [`docs/KRSync-Panduan-Lengkap.pdf`](docs/KRSync-Panduan-Lengkap.pdf) — panduan pemula + bedah kode
- [`PLAN.md`](PLAN.md) — rencana tugas dan pembagian pemilik
