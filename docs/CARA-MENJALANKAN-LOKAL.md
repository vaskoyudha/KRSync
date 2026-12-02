# Cara Menjalankan KRSync di Lokal

Panduan urutan lengkap: **database → website**. Ikuti berurutan agar tidak bingung.

## Prasyarat

- Go 1.22+ (`go version`)
- Podman atau Docker (untuk MySQL)
- Port `3306` (MySQL) dan `8090` (web) bebas

---

## Ringkasan Urutan

1. Jalankan MySQL (container)
2. Tunggu MySQL siap
3. Terapkan schema
4. Isi seed
5. Verifikasi data
6. Pastikan `.env`
7. Jalankan aplikasi
8. Buka website
9. Login akun demo

---

## 1. Jalankan MySQL (container)

Kalau container `krsync-mysql` sudah ada:

```bash
podman start krsync-mysql
```

Kalau belum ada, buat baru:

```bash
podman run -d --name krsync-mysql \
  -e MYSQL_ROOT_PASSWORD=rahasia \
  -e MYSQL_DATABASE=krsync \
  -p 127.0.0.1:3306:3306 \
  mysql:8.0
```

## 2. Tunggu MySQL siap

```bash
until podman exec krsync-mysql mysqladmin ping -uroot -prahasia --silent; do sleep 1; done
echo "MySQL siap"
```

## 3. Terapkan schema

```bash
cd /home/vyns/Documents/github/KRSync
podman exec -i krsync-mysql mysql -uroot -prahasia krsync < db/schema.sql
```

## 4. Isi data seed

```bash
podman exec -i krsync-mysql mysql -uroot -prahasia krsync < db/seed.sql
```

## 5. Verifikasi data

```bash
podman exec krsync-mysql mysql -uroot -prahasia -N -e \
  "SELECT COUNT(*) FROM krsync.users; SELECT COUNT(*) FROM krsync.kelas_paralel;"
```

Hasil yang diharapkan: `6` users dan `6` kelas paralel (sesuai seed).

## 6. Pastikan `.env` benar

Isi file `.env` di root proyek:

```
ADDR=:8090
DB_DSN=root:rahasia@tcp(127.0.0.1:3306)/krsync?parseTime=true&charset=utf8mb4
COOKIE_SECURE=false
```

## 7. Jalankan aplikasi

```bash
cd /home/vyns/Documents/github/KRSync
go run ./cmd/web
```

Alternatif:

```bash
make dev            # hot-reload (butuh wgo)
make build && ./krsync
```

Kalau port `:8090` sudah dipakai server lama:

```bash
ss -ltnp | grep :8090   # lihat PID
kill <PID>
```

## 8. Buka website

Buka di browser:

```
http://localhost:8090
```

## 9. Login & Registrasi

**Login:** buka <http://localhost:8090/login>. Kalau membuka <http://localhost:8090> tanpa sesi, otomatis diarahkan ke halaman login.

**Registrasi:** aplikasi ini **tidak menyediakan registrasi mandiri** — tidak ada halaman `/register`. Akun hanya dibuat oleh **Admin Prodi** atau lewat data seed (`db/seed.sql`).

Route autentikasi:

| Method | Path | Fungsi |
|--------|------|--------|
| GET  | `/login`  | Menampilkan form login |
| POST | `/login`  | Memproses login (buat cookie session) |
| POST | `/logout` | Menghapus session dan keluar |

### Daftar Akun (dari seed)

| ID | Nama | Email | Role | Password |
|----|------|-------|------|----------|
| 1 | Admin Prodi | `admin@krsync.test` | `ADMIN_PRODI` | `admin123` |
| 2 | Dr. Bambang Sutrisno, M.Kom | `dosen@krsync.test` | `DOSEN_WALI` | `dosen123` |
| 3 | Budi Santoso | `budi@krsync.test` | `MAHASISWA` | `mhs123` |
| 4 | Citra Lestari | `citra@krsync.test` | `MAHASISWA` | `mhs123` |
| 5 | Dian Pratama | `dian@krsync.test` | `MAHASISWA` | `mhs123` |
| 6 | Eko Wijaya | `eko@krsync.test` | `MAHASISWA` | `mhs123` |

Password disimpan sebagai hash **bcrypt** (bukan teks biasa).

### Hak Akses per Role

| Role | Akses |
|------|-------|
| `ADMIN_PRODI` | Master data (semester, kurikulum, mata kuliah, kelas, prasyarat, nilai), rekap prodi |
| `DOSEN_WALI` | Daftar bimbingan, tinjau/putuskan KRS mahasiswa |
| `MAHASISWA` | Isi KRS, ajukan, lihat daftar tunggu, cetak lembar KRS |

**Logout:** tekan tombol keluar di aplikasi, atau kirim `POST /logout`.

---

## Perintah Lain yang Berguna

```bash
make test          # unit test
make test-db       # test DB (butuh TEST_DB_DSN)
make lint          # go vet
make check-fmt     # cek format
make schema        # muat schema via mysql client
make seed          # muat seed via mysql client
```

Contoh `make test-db`:

```bash
TEST_DB_DSN='root:rahasia@tcp(127.0.0.1:3306)/?parseTime=true&multiStatements=true' make test-db
```

---

## Troubleshooting

- **`DB_DSN belum di-set`** → pastikan `.env` ada di root proyek dan berisi `DB_DSN`.
- **`connection refused` ke MySQL** → container belum siap; ulangi langkah 2.
- **Port 8090 sudah dipakai** → hentikan proses lama (`kill <PID>`) atau ubah `ADDR`.
- **Jangan pakai port 8080** → di mesin ini dipakai layanan lain; gunakan `:8090`.

---

## Hentikan Semua

```bash
# Hentikan web: Ctrl+C di terminal `go run`
podman stop krsync-mysql     # hentikan database
```
