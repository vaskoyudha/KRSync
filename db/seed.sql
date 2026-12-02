-- ============================================================
-- KRSync - db/seed.sql
-- Gabungan seed master (Fariz) + seed transaksi (Shofwan).
-- Dijalankan setelah db/schema.sql pada database yang sama.
-- Password login (bcrypt, cost 10):
--   admin@krsync.test / admin123
--   dosen@krsync.test, siti@krsync.test, ahmad@krsync.test,
--   dewi@krsync.test / dosen123
--   budi|citra|dian|eko@krsync.test / mhs123
--   fajar|gita|hendra|indah|joko|kartika|lukman|maya|nanda|oscar|
--   putri|rizky|sinta|taufik|umi|vina|wahyu|yuliana@krsync.test / mhs123
-- Kontrak data demo: docs/SHOFWAN-MINGGU-1.md.
-- ============================================================

-- Hash bcrypt: admin123, dosen123, mhs123 (PHP password_hash, prefiks $2a$)
SET @h_admin = '$2a$10$zv4/T8xmQj.yEDVQ16bUruVt/.g63FJcmDpgirEU5HsaToJoq13R2';
SET @h_dosen = '$2a$10$ZKRNpIwnWqwN81XNcpVDbOgDD3NdMGyInWXKWb.VOKiANm80855W2';
SET @h_mhs   = '$2a$10$0Ub.NHnu.BgQSGV1.Z1IL.lpoJS5FUwXYfele7fEI3hQrIXEzx1TS';

-- 1 admin, 4 dosen wali, 22 mahasiswa.
INSERT INTO users (id, nama, email, password_hash, role) VALUES
(1, 'Admin Prodi',                     'admin@krsync.test',  @h_admin, 'ADMIN_PRODI'),
(2, 'Dr. Bambang Sutrisno, M.Kom',     'dosen@krsync.test',  @h_dosen, 'DOSEN_WALI'),
(3, 'Budi Santoso',                    'budi@krsync.test',   @h_mhs,   'MAHASISWA'),
(4, 'Citra Lestari',                   'citra@krsync.test',  @h_mhs,   'MAHASISWA'),
(5, 'Dian Pratama',                    'dian@krsync.test',   @h_mhs,   'MAHASISWA'),
(6, 'Eko Wijaya',                      'eko@krsync.test',    @h_mhs,   'MAHASISWA'),
(7, 'Dr. Siti Rahmawati, M.T.',        'siti@krsync.test',   @h_dosen, 'DOSEN_WALI'),
(8, 'Ir. Ahmad Fauzi, M.Kom',          'ahmad@krsync.test',  @h_dosen, 'DOSEN_WALI'),
(9, 'Dewi Anggraini, S.Kom., M.Kom',   'dewi@krsync.test',   @h_dosen, 'DOSEN_WALI'),
(10, 'Fajar Nugroho',                  'fajar@krsync.test',  @h_mhs,   'MAHASISWA'),
(11, 'Gita Permata Sari',              'gita@krsync.test',   @h_mhs,   'MAHASISWA'),
(12, 'Hendra Wijaya',                  'hendra@krsync.test', @h_mhs,   'MAHASISWA'),
(13, 'Indah Puspita',                  'indah@krsync.test',  @h_mhs,   'MAHASISWA'),
(14, 'Joko Susilo',                    'joko@krsync.test',   @h_mhs,   'MAHASISWA'),
(15, 'Kartika Dewi',                   'kartika@krsync.test',@h_mhs,   'MAHASISWA'),
(16, 'Lukman Hakim',                   'lukman@krsync.test', @h_mhs,   'MAHASISWA'),
(17, 'Maya Sari',                      'maya@krsync.test',   @h_mhs,   'MAHASISWA'),
(18, 'Nanda Pratama',                  'nanda@krsync.test',  @h_mhs,   'MAHASISWA'),
(19, 'Oscar Simanjuntak',              'oscar@krsync.test',  @h_mhs,   'MAHASISWA'),
(20, 'Putri Ayu',                      'putri@krsync.test',  @h_mhs,   'MAHASISWA'),
(21, 'Rizky Ramadhan',                 'rizky@krsync.test',  @h_mhs,   'MAHASISWA'),
(22, 'Sinta Maharani',                 'sinta@krsync.test',  @h_mhs,   'MAHASISWA'),
(23, 'Taufik Hidayat',                 'taufik@krsync.test', @h_mhs,   'MAHASISWA'),
(24, 'Umi Kalsum',                     'umi@krsync.test',    @h_mhs,   'MAHASISWA'),
(25, 'Vina Oktaviani',                 'vina@krsync.test',   @h_mhs,   'MAHASISWA'),
(26, 'Wahyu Setiawan',                 'wahyu@krsync.test',  @h_mhs,   'MAHASISWA'),
(27, 'Yuliana Putri',                  'yuliana@krsync.test',@h_mhs,   'MAHASISWA'),
(28, 'Zaki Firmansyah',                'zaki@krsync.test',   @h_mhs,   'MAHASISWA'),
(29, 'Anisa Rahma',                    'anisa@krsync.test',  @h_mhs,   'MAHASISWA'),
(30, 'Bagas Prakoso',                  'bagas@krsync.test',  @h_mhs,   'MAHASISWA'),
(31, 'Clara Wulandari',                'clara@krsync.test',  @h_mhs,   'MAHASISWA'),
(32, 'Dimas Saputra',                  'dimas@krsync.test',  @h_mhs,   'MAHASISWA'),
(33, 'Elsa Novita',                    'elsa@krsync.test',   @h_mhs,   'MAHASISWA');

INSERT INTO kurikulum (id, kode, nama, tahun_mulai, is_active) VALUES
(1, 'K2018', 'Kurikulum 2018 (Lama)', 2018, 1),
(2, 'K2024', 'Kurikulum 2024 (Baru)', 2024, 1);

-- Empat MK bernama dari tugas + satu MK kurikulum lama untuk ekuivalensi,
-- ditambah MK pendukung agar daftar mata kuliah lebih lengkap.
INSERT INTO mata_kuliah (id, kurikulum_id, kode, nama, sks, semester_ke) VALUES
(1, 2, 'IF101', 'Basis Data',                3, 3),
(2, 2, 'IF201', 'Pemrograman Web',           3, 4),
(3, 2, 'IF202', 'Pemrograman Mobile',        3, 4),
(4, 2, 'IF301', 'Basis Data Lanjut',         3, 5),
(5, 1, 'TI210', 'Pemrograman Web (K2018)',   3, 4),
(6, 2, 'IF203', 'Struktur Data',             3, 3),
(7, 2, 'IF204', 'Algoritma & Pemrograman',   3, 1),
(8, 2, 'IF205', 'Matematika Diskrit',        3, 1),
(9, 2, 'IF206', 'Sistem Operasi',            3, 5),
(10, 2, 'IF207', 'Jaringan Komputer',        3, 5),
(11, 2, 'IF208', 'Rekayasa Perangkat Lunak', 3, 6),
(12, 2, 'IF209', 'Kecerdasan Buatan',        3, 6),
(13, 2, 'IF210', 'Keamanan Informasi',       3, 7),
(14, 2, 'IF211', 'Basis Data Terdistribusi', 3, 6),
(15, 2, 'IF212', 'Pemrograman Web Lanjut',   3, 5),
(16, 2, 'IF213', 'Analisis & Desain Sistem', 3, 4),
(17, 2, 'IF214', 'Interaksi Manusia & Komputer', 2, 4),
(18, 2, 'IF215', 'Cloud Computing',          3, 7),
(19, 2, 'IF216', 'Data Mining',              3, 6),
(20, 2, 'IF217', 'Etika Profesi TI',         2, 8);

-- Pemrograman Web (K2024) setara dengan Pemrograman Web (K2018)
INSERT INTO ekuivalensi_mk (id, mk_baru_id, mk_lama_id) VALUES
(1, 2, 5);

-- Basis Data Lanjut: Basis Data DAN (Pemrograman Web ATAU Pemrograman Mobile)
INSERT INTO prasyarat_grup (id, mk_id, grup_kondisi) VALUES
(1, 4, 'AND'),
(2, 4, 'OR');
INSERT INTO prasyarat_item (id, grup_id, mk_prasyarat_id, nilai_min) VALUES
(1, 1, 1, 2.00),
(2, 2, 2, 2.00),
(3, 2, 3, 2.00);

-- Semester berjalan = id 1 (PENGISIAN_KRS); id 2 dan 3 sudah selesai.
INSERT INTO semester (id, tahun_ajaran, periode, status_periode, tanggal_mulai, tanggal_selesai) VALUES
(1, '2025/2026', 'GANJIL', 'PENGISIAN_KRS', '2025-08-25', '2026-01-31'),
(2, '2024/2025', 'GENAP',  'SELESAI',       '2025-02-17', '2025-07-31'),
(3, '2024/2025', 'GANJIL', 'SELESAI',       '2024-09-01', '2025-01-31');

-- Empat dosen wali. Dosen 1 membimbing tepat 4 mahasiswa (kontrak uji).
INSERT INTO dosen_wali (id, user_id, nidn, nama) VALUES
(1, 2, '0011223301', 'Dr. Bambang Sutrisno, M.Kom'),
(2, 7, '0011223302', 'Dr. Siti Rahmawati, M.T.'),
(3, 8, '0011223303', 'Ir. Ahmad Fauzi, M.Kom'),
(4, 9, '0011223304', 'Dewi Anggraini, S.Kom., M.Kom');

-- Mahasiswa 1-4 dan 23-28 di bawah dosen 1 (banyak KRS untuk demo keputusan);
-- mahasiswa 5-22 tersebar ke dosen 2-4.
INSERT INTO mahasiswa (id, user_id, nim, nama, angkatan, kurikulum_id, dosen_wali_id, ips_terakhir) VALUES
(1, 3,  '2304130001', 'Budi Santoso',        2023, 2, 1, 3.25),
(2, 4,  '2304130002', 'Citra Lestari',       2023, 2, 1, 2.75),
(3, 5,  '2304130003', 'Dian Pratama',        2023, 2, 1, 2.10),
(4, 6,  '2304130004', 'Eko Wijaya',          2023, 2, 1, 1.80),
(5, 10, '2304130005', 'Fajar Nugroho',       2023, 2, 2, 3.40),
(6, 11, '2304130006', 'Gita Permata Sari',   2023, 2, 2, 3.10),
(7, 12, '2304130007', 'Hendra Wijaya',       2023, 2, 2, 2.90),
(8, 13, '2304130008', 'Indah Puspita',       2023, 2, 2, 3.70),
(9, 14, '2304130009', 'Joko Susilo',         2023, 2, 2, 2.50),
(10, 15, '2304130010', 'Kartika Dewi',       2023, 2, 2, 3.00),
(11, 16, '2404130011', 'Lukman Hakim',       2024, 2, 3, 2.80),
(12, 17, '2404130012', 'Maya Sari',          2024, 2, 3, 3.60),
(13, 18, '2404130013', 'Nanda Pratama',      2024, 2, 3, 2.30),
(14, 19, '2404130014', 'Oscar Simanjuntak',  2024, 2, 3, 3.20),
(15, 20, '2404130015', 'Putri Ayu',          2024, 2, 3, 3.50),
(16, 21, '2404130016', 'Rizky Ramadhan',     2024, 2, 3, 2.70),
(17, 22, '2204130017', 'Sinta Maharani',     2022, 2, 4, 3.80),
(18, 23, '2204130018', 'Taufik Hidayat',     2022, 2, 4, 2.60),
(19, 24, '2204130019', 'Umi Kalsum',         2022, 2, 4, 3.30),
(20, 25, '2204130020', 'Vina Oktaviani',     2022, 2, 4, 2.40),
(21, 26, '2204130021', 'Wahyu Setiawan',     2022, 2, 4, 3.90),
(22, 27, '2204130022', 'Yuliana Putri',      2022, 2, 4, 2.95),
(23, 28, '2304130023', 'Zaki Firmansyah',     2023, 2, 1, 3.10),
(24, 29, '2304130024', 'Anisa Rahma',         2023, 2, 1, 2.85),
(25, 30, '2304130025', 'Bagas Prakoso',       2023, 2, 1, 2.40),
(26, 31, '2304130026', 'Clara Wulandari',     2023, 2, 1, 3.55),
(27, 32, '2304130027', 'Dimas Saputra',       2023, 2, 1, 2.15),
(28, 33, '2304130028', 'Elsa Novita',         2023, 2, 1, 3.00);

-- Budi: lulus Basis Data (A) + Pemrograman Web K2018 (B, lewat ekuivalensi)
-- Citra: lulus Basis Data (B) + Pemrograman Mobile (C)
-- Dian: Basis Data C saja (grup OR belum terpenuhi)
-- Eko: belum punya nilai
INSERT INTO riwayat_nilai (mahasiswa_id, mk_id, semester_id, nilai_indeks, nilai_huruf, is_final) VALUES
(1, 1, 3, 4.00, 'A', 1),
(1, 5, 3, 3.00, 'B', 1),
(2, 1, 3, 3.00, 'B', 1),
(2, 3, 2, 2.00, 'C', 1),
(3, 1, 3, 2.00, 'C', 1),
-- Riwayat nilai mahasiswa lain agar daftar nilai lebih bervariasi.
(5, 1, 3, 3.50, 'AB', 1),
(5, 6, 2, 3.00, 'B', 1),
(6, 1, 3, 4.00, 'A', 1),
(6, 7, 2, 3.50, 'AB', 1),
(7, 1, 3, 2.50, 'BC', 1),
(8, 1, 3, 3.00, 'B', 1),
(8, 8, 2, 2.00, 'C', 1),
(9, 1, 3, 2.00, 'C', 1),
(10, 1, 3, 3.75, 'A', 1),
(10, 7, 2, 3.25, 'AB', 1),
(11, 1, 3, 2.75, 'B', 1),
(12, 1, 3, 3.50, 'AB', 1),
(12, 9, 2, 3.00, 'B', 1),
(13, 1, 3, 2.25, 'C', 1),
(14, 1, 3, 3.00, 'B', 1),
(15, 1, 3, 3.80, 'A', 1),
(16, 1, 3, 2.60, 'BC', 1),
(17, 1, 3, 3.40, 'AB', 1),
(17, 10, 2, 3.10, 'B', 1),
(18, 1, 3, 2.80, 'B', 1),
(19, 1, 3, 3.60, 'AB', 1),
(20, 1, 3, 2.90, 'B', 1),
(21, 1, 3, 3.30, 'B', 1),
(22, 1, 3, 3.70, 'A', 1);

-- Kelas semester berjalan. Kelas id 1 = Basis Data, kuota 1, sudah terisi
-- (kontrak demo kelas penuh di docs/SHOFWAN-MINGGU-1.md).
-- Kelas id 5 & 6 = demo konflik jadwal/ruangan.
INSERT INTO kelas_paralel (id, mk_id, semester_id, kode_kelas, dosen_id, hari, jam_mulai, jam_selesai, ruangan, kuota_maksimal) VALUES
(1, 1, 1, 'A', 1, 'SENIN',  '08:00:00', '09:40:00', 'R101', 1),
(2, 2, 1, 'A', 1, 'SELASA', '10:00:00', '11:40:00', 'R102', 40),
(3, 3, 1, 'A', 1, 'RABU',   '08:00:00', '09:40:00', 'R103', 40),
(4, 4, 1, 'A', 1, 'KAMIS',  '08:00:00', '09:40:00', 'R104', 40),
(5, 2, 1, 'B', 1, 'SENIN',  '08:00:00', '09:40:00', 'A101', 40),
(6, 3, 1, 'B', 1, 'SENIN',  '09:00:00', '10:40:00', 'A101', 40),
-- Kelas tambahan untuk memperkaya jadwal dan daftar kelas.
(7,  6,  1, 'A', 2, 'SENIN',  '10:00:00', '11:40:00', 'R201', 40),
(8,  7,  1, 'A', 3, 'SELASA', '08:00:00', '09:40:00', 'R202', 40),
(9,  8,  1, 'A', 4, 'RABU',   '10:00:00', '11:40:00', 'R203', 35),
(10, 9,  1, 'A', 2, 'KAMIS',  '13:00:00', '14:40:00', 'R204', 30),
(11, 10, 1, 'A', 3, 'JUMAT',  '08:00:00', '09:40:00', 'LAB1', 25),
(12, 11, 1, 'A', 4, 'SENIN',  '13:00:00', '14:40:00', 'R205', 40),
(13, 12, 1, 'A', 2, 'SELASA', '13:00:00', '14:40:00', 'R206', 30),
(14, 13, 1, 'A', 3, 'RABU',   '08:00:00', '09:40:00', 'R207', 25),
(15, 14, 1, 'A', 4, 'KAMIS',  '10:00:00', '11:40:00', 'R208', 30),
(16, 15, 1, 'A', 2, 'JUMAT',  '10:00:00', '11:40:00', 'LAB2', 25),
(17, 16, 1, 'A', 3, 'SENIN',  '08:00:00', '09:40:00', 'R209', 40),
(18, 17, 1, 'A', 4, 'SELASA', '10:00:00', '11:40:00', 'R210', 40),
(19, 18, 1, 'A', 2, 'RABU',   '13:00:00', '14:40:00', 'LAB3', 25),
(20, 19, 1, 'A', 3, 'KAMIS',  '08:00:00', '09:40:00', 'R211', 30),
(21, 20, 1, 'A', 4, 'JUMAT',  '13:00:00', '14:40:00', 'R212', 40),
(22, 6,  1, 'B', 3, 'SELASA', '15:00:00', '16:40:00', 'R213', 40),
(23, 9,  1, 'B', 4, 'RABU',   '15:00:00', '16:40:00', 'R214', 30),
(24, 12, 1, 'B', 2, 'KAMIS',  '15:00:00', '16:40:00', 'R215', 30);

-- ------------------------------------------------------------
-- Transaksi (Shofwan)
-- ------------------------------------------------------------
START TRANSACTION;

-- Banyak KRS berstatus DIAJUKAN agar dosen punya beberapa keputusan sekaligus.
-- Budi, Citra, dan Dian tetap DRAFT (Citra/Dian adalah kandidat waitlist kelas 1).
INSERT INTO krs (id, mahasiswa_id, semester_id, status_krs, total_sks) VALUES
(1, 1, 1, 'DRAFT', 3),
(2, 2, 1, 'DRAFT', 0),
(3, 3, 1, 'DRAFT', 0),
(4, 4, 1, 'DIAJUKAN', 6),
(5, 23, 1, 'DIAJUKAN', 6),
(6, 24, 1, 'DIAJUKAN', 6),
(7, 25, 1, 'DIAJUKAN', 6),
(8, 26, 1, 'DIAJUKAN', 6),
(9, 27, 1, 'DIAJUKAN', 6),
(10, 28, 1, 'DIAJUKAN', 6);

-- Satu kursi terisi pada kelas dengan kuota_maksimal = 1.
-- KRS lain mengambil kelas 7-12 (mk6-11, masing-masing 3 SKS).
INSERT INTO krs_detail (id, krs_id, kelas_paralel_id, status_baris) VALUES
(1, 1, 1, 'AKTIF'),
(2, 4, 11, 'AKTIF'), (3, 4, 12, 'AKTIF'),
(4, 5, 7, 'AKTIF'), (5, 5, 9, 'AKTIF'),
(6, 6, 8, 'AKTIF'), (7, 6, 10, 'AKTIF'),
(8, 7, 11, 'AKTIF'), (9, 7, 12, 'AKTIF'),
(10, 8, 7, 'AKTIF'), (11, 8, 10, 'AKTIF'),
(12, 9, 8, 'AKTIF'), (13, 9, 11, 'AKTIF'),
(14, 10, 9, 'AKTIF'), (15, 10, 12, 'AKTIF');

-- FIFO menggunakan id, bukan created_at (timestamp dapat sama).
INSERT INTO daftar_tunggu (id, mahasiswa_id, kelas_paralel_id, status_antre) VALUES
(1, 2, 1, 'MENUNGGU'),
(2, 3, 1, 'MENUNGGU');

COMMIT;
