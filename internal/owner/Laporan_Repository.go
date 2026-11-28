package owner

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// LaporanRepo menjalankan query baca untuk laporan. Tidak ada query tulis.
type LaporanRepo struct {
	DB *sql.DB
}

// StokPerBatch mengambil semua batch yang masih memiliki stok, lengkap dengan lapisan penerimaannya.
// Pencarian (q) berlaku pada nama obat, kode obat, dan nomor batch.
func (r *LaporanRepo) StokPerBatch(ctx context.Context, q string) ([]BarisStok, error) {
	like := "%" + q + "%"
	rows, err := r.DB.QueryContext(ctx, `
		SELECT b.id, m.kode, m.nama, m.satuan_dasar, b.no_batch, b.tgl_kadaluarsa,
		       b.status_batch, COALESCE(b.alasan_blokir, ''),
		       SUM(br.qty_sisa),
		       SUM(br.qty_sisa * br.harga_beli_per_dasar)
		  FROM batches b
		  JOIN medicines m ON m.id = b.medicine_id
		  JOIN batch_receipts br ON br.batch_id = b.id
		 WHERE (? = '' OR m.nama LIKE ? OR m.kode LIKE ? OR b.no_batch LIKE ?)
		 GROUP BY b.id, m.kode, m.nama, m.satuan_dasar, b.no_batch, b.tgl_kadaluarsa,
		          b.status_batch, b.alasan_blokir
		HAVING SUM(br.qty_sisa) > 0
		 ORDER BY b.tgl_kadaluarsa ASC, m.nama ASC, b.id ASC`,
		q, like, like, like)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok per batch: %w", err)
	}
	defer rows.Close()

	hasil := make([]BarisStok, 0)
	for rows.Next() {
		var b BarisStok
		if err := rows.Scan(&b.BatchID, &b.KodeObat, &b.NamaObat, &b.SatuanDasar,
			&b.NoBatch, &b.TglKedaluwarsa, &b.StatusBatch, &b.AlasanBlokir,
			&b.TotalStok, &b.NilaiStok); err != nil {
			return nil, fmt.Errorf("gagal membaca stok per batch: %w", err)
		}
		hasil = append(hasil, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca stok per batch: %w", err)
	}
	return hasil, nil
}

// LapisanPerBatch mengambil lapisan penerimaan yang masih bersisa, dikelompokkan per batch.
// Urutannya mengikuti FEFO: tanggal terima paling awal lebih dulu.
func (r *LaporanRepo) LapisanPerBatch(ctx context.Context) (map[int64][]LapisanStok, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT br.batch_id, p.no_faktur, br.tanggal_terima, br.qty_sisa, br.harga_beli_per_dasar
		  FROM batch_receipts br
		  JOIN purchases p ON p.id = br.purchase_id
		 WHERE br.qty_sisa > 0
		 ORDER BY br.batch_id, br.tanggal_terima ASC, br.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil lapisan penerimaan: %w", err)
	}
	defer rows.Close()

	hasil := make(map[int64][]LapisanStok)
	for rows.Next() {
		var batchID int64
		var l LapisanStok
		if err := rows.Scan(&batchID, &l.NoFaktur, &l.TanggalTerima, &l.QtySisa, &l.HargaBeli); err != nil {
			return nil, fmt.Errorf("gagal membaca lapisan penerimaan: %w", err)
		}
		hasil[batchID] = append(hasil[batchID], l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca lapisan penerimaan: %w", err)
	}
	return hasil, nil
}

// Kerugian mengambil kejadian kerugian persediaan pada rentang [awal, akhir):
//   - pemusnahan dan retur ke PBF (batch_disposals), dikurangi kompensasi PBF;
//   - retur konsumen berstatus TIDAK_LAYAK_JUAL, dinilai dengan harga beli snapshot.
//
// Pencarian (q) berlaku pada nama obat dan nomor batch.
func (r *LaporanRepo) Kerugian(ctx context.Context, awal, akhir time.Time, q string) ([]BarisKerugian, error) {
	like := "%" + q + "%"
	rows, err := r.DB.QueryContext(ctx, `
		SELECT t.tanggal, t.nama, t.satuan_dasar, t.no_batch, t.sumber, t.qty, t.harga_beli, t.kompensasi, t.nilai
		  FROM (
			SELECT d.tanggal, m.nama, m.satuan_dasar, b.no_batch,
			       d.jenis AS sumber, d.qty_dasar AS qty,
			       br.harga_beli_per_dasar AS harga_beli,
			       d.nilai_kompensasi AS kompensasi,
			       GREATEST(d.qty_dasar * br.harga_beli_per_dasar - d.nilai_kompensasi, 0) AS nilai
			  FROM batch_disposals d
			  JOIN batch_receipts br ON br.id = d.batch_receipt_id
			  JOIN batches b ON b.id = br.batch_id
			  JOIN medicines m ON m.id = b.medicine_id
			UNION ALL
			SELECT rt.tanggal, m.nama, m.satuan_dasar, b.no_batch,
			       'RETUR_TIDAK_LAYAK' AS sumber, rt.qty_dasar AS qty,
			       sib.harga_beli_snapshot AS harga_beli,
			       0 AS kompensasi,
			       rt.qty_dasar * sib.harga_beli_snapshot AS nilai
			  FROM returns rt
			  JOIN sale_item_batches sib ON sib.id = rt.sale_item_batch_id
			  JOIN batch_receipts br ON br.id = sib.batch_receipt_id
			  JOIN batches b ON b.id = br.batch_id
			  JOIN medicines m ON m.id = b.medicine_id
			 WHERE rt.status_kelayakan = 'TIDAK_LAYAK_JUAL'
		  ) t
		 WHERE t.tanggal >= ? AND t.tanggal < ?
		   AND (? = '' OR t.nama LIKE ? OR t.no_batch LIKE ?)
		 ORDER BY t.tanggal DESC`,
		awal, akhir, q, like, like)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil laporan kerugian: %w", err)
	}
	defer rows.Close()

	hasil := make([]BarisKerugian, 0)
	for rows.Next() {
		var k BarisKerugian
		if err := rows.Scan(&k.Tanggal, &k.NamaObat, &k.SatuanDasar, &k.NoBatch, &k.Sumber,
			&k.Qty, &k.HargaBeli, &k.Kompensasi, &k.NilaiKerugian); err != nil {
			return nil, fmt.Errorf("gagal membaca laporan kerugian: %w", err)
		}
		hasil = append(hasil, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca laporan kerugian: %w", err)
	}
	return hasil, nil
}
