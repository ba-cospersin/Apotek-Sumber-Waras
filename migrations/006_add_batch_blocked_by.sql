-- Menyimpan siapa user yang memblokir batch.
-- Alasan dan waktu blokir sudah ada, kolom ini melengkapi jejak audit.
ALTER TABLE batches
    ADD COLUMN diblokir_oleh BIGINT UNSIGNED NULL AFTER tanggal_blokir,
    ADD KEY idx_batches_diblokir_oleh (diblokir_oleh),
    ADD CONSTRAINT fk_batches_diblokir_oleh
        FOREIGN KEY (diblokir_oleh) REFERENCES users (id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
