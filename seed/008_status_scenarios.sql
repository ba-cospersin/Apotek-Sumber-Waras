-- Seed file: 008_status_scenarios.sql
-- Skenario status batch untuk pengujian:
-- id 3 = kedaluwarsa, id 5 = mendekati ED,
-- id 8 dan id 9 = diblokir.
-- File ini hanya mengubah data dummy, bukan data produksi nyata.

UPDATE batches
SET no_batch = CONCAT('CTM-', DATE_FORMAT(DATE_SUB(CURDATE(), INTERVAL 10 DAY), '%m-%Y'), '-01'),
    tgl_kadaluarsa = DATE_SUB(CURDATE(), INTERVAL 10 DAY),
    status_batch = 'AKTIF',
    alasan_blokir = NULL,
    tanggal_blokir = NULL,
    diblokir_oleh = NULL
WHERE id = 3;

UPDATE batches
SET no_batch = CONCAT('ORS-', DATE_FORMAT(DATE_ADD(CURDATE(), INTERVAL 20 DAY), '%m-%Y'), '-01'),
    tgl_kadaluarsa = DATE_ADD(CURDATE(), INTERVAL 20 DAY),
    status_batch = 'AKTIF',
    alasan_blokir = NULL,
    tanggal_blokir = NULL,
    diblokir_oleh = NULL
WHERE id = 5;

UPDATE batches
SET no_batch = CONCAT('CTM-', DATE_FORMAT(DATE_ADD(CURDATE(), INTERVAL 20 DAY), '%m-%Y'), '-01'),
    tgl_kadaluarsa = DATE_ADD(CURDATE(), INTERVAL 20 DAY),
    status_batch = 'DIBLOKIR',
    alasan_blokir = 'Contoh batch penarikan untuk pengujian.',
    tanggal_blokir = NOW(),
    diblokir_oleh = 3
WHERE id = 8;

UPDATE batches
SET status_batch = 'DIBLOKIR',
    alasan_blokir = 'Contoh batch penarikan untuk pengujian.',
    tanggal_blokir = NOW(),
    diblokir_oleh = 3
WHERE id = 9;
