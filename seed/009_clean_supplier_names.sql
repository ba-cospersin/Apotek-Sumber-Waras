-- Seed file: 009_clean_supplier_names.sql
-- Hapus penanda (DUMMY) dari nama PBF pada database yang sudah terlanjur
-- memakai seed lama, tanpa mengubah alamat atau kontak.

UPDATE suppliers
SET nama_pbf = REPLACE(nama_pbf, ' (DUMMY)', '')
WHERE nama_pbf LIKE '% (DUMMY)%';
