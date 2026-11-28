-- Menyesuaikan nomor batch seed agar memakai bulan dan tahun kedaluwarsa.
-- Format: KODE-BULAN-TAHUN-URUT, misalnya PAR-01-2028-01.
-- Nomor batch pada data nyata tetap harus mengikuti kemasan.
-- Relasi stok memakai batch_id sehingga perubahan label ini aman.

UPDATE batches SET no_batch = CONCAT('PAR-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 1;
UPDATE batches SET no_batch = CONCAT('AMX-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 2;
UPDATE batches SET no_batch = CONCAT('CTM-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 3;
UPDATE batches SET no_batch = CONCAT('PAR-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 4;
UPDATE batches SET no_batch = CONCAT('ORS-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 5;
UPDATE batches SET no_batch = CONCAT('VTC-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 6;
UPDATE batches SET no_batch = CONCAT('SIR-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 7;
UPDATE batches SET no_batch = CONCAT('CTM-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 8;
UPDATE batches SET no_batch = CONCAT('AMX-', DATE_FORMAT(tgl_kadaluarsa, '%m-%Y'), '-01') WHERE id = 9;
