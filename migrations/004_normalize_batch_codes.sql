-- Menyeragamkan nomor batch data seed ke format KODE-BULAN-TAHUN-URUT.
-- Contoh: PAR-11-2026-01 untuk Paracetamol yang diterima November 2026.
-- Hanya ID seed (1-9) yang diubah. Batch tambahan pengguna tidak disentuh.
-- Relasi stok memakai batch_id, jadi perubahan label ini tidak memutus relasi.

UPDATE batches SET no_batch = 'PAR-11-2026-01' WHERE id = 1;
UPDATE batches SET no_batch = 'AMX-11-2026-01' WHERE id = 2;
UPDATE batches SET no_batch = 'CTM-11-2026-01' WHERE id = 3;
UPDATE batches SET no_batch = 'PAR-11-2026-02' WHERE id = 4;
UPDATE batches SET no_batch = 'ORS-11-2026-01' WHERE id = 5;
UPDATE batches SET no_batch = 'VTC-11-2026-01' WHERE id = 6;
UPDATE batches SET no_batch = 'SIR-11-2026-01' WHERE id = 7;
UPDATE batches SET no_batch = 'CTM-11-2026-02' WHERE id = 8;
UPDATE batches SET no_batch = 'AMX-11-2026-02' WHERE id = 9;
