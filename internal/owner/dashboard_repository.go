package owner

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// DashboardRepo membaca data dashboard langsung dari database.
type DashboardRepo struct {
	DB *sql.DB
}

type dashboardSnapshot struct {
	SellQty      float64
	NearQty      float64
	ExpiredQty   float64
	BlockedQty   float64
	NearCount    int
	BlockedCount int
	ExpiredCount int
	TotalQty     float64
}

type dashboardLowStock struct {
	Nama    string
	Kode    string
	Satuan  string
	Minimum float64
	Stok    float64
}

type dashboardProblem struct {
	Nama         string
	Kode         string
	NoBatch      string
	StatusBatch  string
	AlasanBlokir string
	Satuan       string
	Kadaluarsa   time.Time
	Qty          float64
}

type dashboardDaily struct {
	Tanggal   time.Time
	Penjualan float64
	Laba      float64
}

type dashboardActivityRaw struct {
	Waktu      time.Time
	Jenis      string
	Nama       string
	NoBatch    string
	Petugas    string
	Keterangan string
	Satuan     string
	Total      float64
	Qty        float64
}

type dashboardOpnameRaw struct {
	Tanggal       time.Time
	Pelaksana     string
	Catatan       string
	JumlahBatch   int
	JumlahLapisan int
	QtySistem     float64
	QtyFisik      float64
	Selisih       float64
}

type dashboardPendingReturn struct {
	Nama   string
	Satuan string
	Qty    float64
}

// Snapshot menghitung kuantitas stok per status jual dan jumlah batch.
func (r *DashboardRepo) Snapshot(ctx context.Context, today, cutoff time.Time) (*dashboardSnapshot, error) {
	var s dashboardSnapshot
	err := r.DB.QueryRowContext(ctx, `
		SELECT
		  COALESCE(SUM(CASE WHEN t.status_batch = 'AKTIF' AND t.tgl_kadaluarsa > ? THEN t.total ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'AKTIF' AND t.tgl_kadaluarsa > ? AND t.tgl_kadaluarsa <= ? THEN t.total ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'AKTIF' AND t.tgl_kadaluarsa <= ? THEN t.total ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'DIBLOKIR' THEN t.total ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'AKTIF' AND t.tgl_kadaluarsa > ? AND t.tgl_kadaluarsa <= ? THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'DIBLOKIR' THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN t.status_batch = 'AKTIF' AND t.tgl_kadaluarsa <= ? THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(t.total), 0)
		FROM (
		  SELECT b.id, b.status_batch, b.tgl_kadaluarsa, SUM(r.qty_sisa) AS total
		    FROM batches b
		    JOIN batch_receipts r ON r.batch_id = b.id
		   GROUP BY b.id, b.status_batch, b.tgl_kadaluarsa
		  HAVING SUM(r.qty_sisa) > 0
		) t`,
		cutoff.Format("2006-01-02"), today.Format("2006-01-02"), cutoff.Format("2006-01-02"),
		today.Format("2006-01-02"), today.Format("2006-01-02"), cutoff.Format("2006-01-02"),
		today.Format("2006-01-02"),
	).Scan(
		&s.SellQty, &s.NearQty, &s.ExpiredQty, &s.BlockedQty,
		&s.NearCount, &s.BlockedCount, &s.ExpiredCount, &s.TotalQty,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal menghitung ringkasan stok dashboard: %w", err)
	}
	return &s, nil
}

// LowStock mengambil obat aktif yang stok boleh dijualnya di bawah minimum.
func (r *DashboardRepo) LowStock(ctx context.Context, cutoff time.Time) ([]dashboardLowStock, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT t.nama, t.kode, t.satuan_dasar, t.stok_minimum, t.stok
		  FROM (
		    SELECT m.nama, m.kode, m.satuan_dasar, m.stok_minimum,
		           COALESCE(SUM(CASE WHEN b.status_batch = 'AKTIF' AND b.tgl_kadaluarsa > ?
		                             THEN r.qty_sisa ELSE 0 END), 0) AS stok
		      FROM medicines m
		      LEFT JOIN batches b ON b.medicine_id = m.id
		      LEFT JOIN batch_receipts r ON r.batch_id = b.id
		     WHERE m.is_active = 1
		     GROUP BY m.id, m.nama, m.kode, m.satuan_dasar, m.stok_minimum
		  ) t
		 WHERE t.stok < t.stok_minimum
		 ORDER BY (t.stok / NULLIF(t.stok_minimum, 0)) ASC, t.nama ASC`,
		cutoff.Format("2006-01-02"),
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil stok minimum: %w", err)
	}
	defer rows.Close()

	var hasil []dashboardLowStock
	for rows.Next() {
		var item dashboardLowStock
		if err := rows.Scan(&item.Nama, &item.Kode, &item.Satuan, &item.Minimum, &item.Stok); err != nil {
			return nil, fmt.Errorf("gagal membaca stok minimum: %w", err)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca stok minimum: %w", err)
	}
	return hasil, nil
}

// Problems mengambil batch diblokir atau yang sudah memasuki batas kedaluwarsa.
func (r *DashboardRepo) Problems(ctx context.Context, today, cutoff time.Time) ([]dashboardProblem, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT t.nama, t.kode, t.no_batch, t.status_batch,
		       t.alasan_blokir, t.satuan_dasar, t.tgl_kadaluarsa, t.total
		  FROM (
		    SELECT m.nama, m.kode, b.no_batch, b.status_batch,
		           COALESCE(b.alasan_blokir, '') AS alasan_blokir,
		           m.satuan_dasar, b.tgl_kadaluarsa,
		           SUM(r.qty_sisa) AS total
		      FROM batches b
		      JOIN medicines m ON m.id = b.medicine_id
		      JOIN batch_receipts r ON r.batch_id = b.id
		     WHERE b.status_batch = 'DIBLOKIR' OR b.tgl_kadaluarsa <= ?
		     GROUP BY m.nama, m.kode, b.no_batch, b.status_batch,
		              b.alasan_blokir, m.satuan_dasar, b.tgl_kadaluarsa, b.id
		  ) t
		 WHERE t.total > 0
		 ORDER BY CASE
		            WHEN t.status_batch = 'DIBLOKIR' THEN 0
		            WHEN t.tgl_kadaluarsa <= ? THEN 1
		            ELSE 2
		          END,
		          t.tgl_kadaluarsa ASC, t.nama ASC`,
		cutoff.Format("2006-01-02"), today.Format("2006-01-02"),
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil batch bermasalah: %w", err)
	}
	defer rows.Close()

	var hasil []dashboardProblem
	for rows.Next() {
		var item dashboardProblem
		if err := rows.Scan(
			&item.Nama, &item.Kode, &item.NoBatch, &item.StatusBatch,
			&item.AlasanBlokir, &item.Satuan, &item.Kadaluarsa, &item.Qty,
		); err != nil {
			return nil, fmt.Errorf("gagal membaca batch bermasalah: %w", err)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca batch bermasalah: %w", err)
	}
	return hasil, nil
}

// DailySales mengambil penjualan dan laba kotor per hari pada rentang [awal, akhir).
func (r *DashboardRepo) DailySales(ctx context.Context, awal, akhir time.Time) ([]dashboardDaily, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT DATE(s.tanggal),
		       COALESCE(SUM(s.total), 0),
		       COALESCE(SUM(s.total - COALESCE((
		           SELECT SUM(sib.qty_dasar * sib.harga_beli_snapshot)
		             FROM sale_items si
		             JOIN sale_item_batches sib ON sib.sale_item_id = si.id
		            WHERE si.sale_id = s.id
		       ), 0)), 0)
		  FROM sales s
		 WHERE s.tanggal >= ? AND s.tanggal < ?
		 GROUP BY DATE(s.tanggal)
		 ORDER BY DATE(s.tanggal)`,
		awal, akhir,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil penjualan harian: %w", err)
	}
	defer rows.Close()

	var hasil []dashboardDaily
	for rows.Next() {
		var item dashboardDaily
		if err := rows.Scan(&item.Tanggal, &item.Penjualan, &item.Laba); err != nil {
			return nil, fmt.Errorf("gagal membaca penjualan harian: %w", err)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca penjualan harian: %w", err)
	}
	return hasil, nil
}

// LabaPeriode menghitung laba kotor penjualan pada rentang [awal, akhir).
func (r *DashboardRepo) LabaPeriode(ctx context.Context, awal, akhir time.Time) (float64, error) {
	var total float64
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(s.total - COALESCE((
		           SELECT SUM(sib.qty_dasar * sib.harga_beli_snapshot)
		             FROM sale_items si
		             JOIN sale_item_batches sib ON sib.sale_item_id = si.id
		            WHERE si.sale_id = s.id
		       ), 0)), 0)
		  FROM sales s
		 WHERE s.tanggal >= ? AND s.tanggal < ?`,
		awal, akhir,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung laba periode: %w", err)
	}
	return total, nil
}

// KerugianPeriode menjumlahkan nilai kerugian tindak lanjut pada rentang [awal, akhir).
func (r *DashboardRepo) KerugianPeriode(ctx context.Context, awal, akhir time.Time) (float64, error) {
	var total float64
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(GREATEST(0, r.harga_beli_per_dasar * d.qty_dasar - d.nilai_kompensasi)), 0)
		  FROM batch_disposals d
		  JOIN batch_receipts r ON r.id = d.batch_receipt_id
		 WHERE d.tanggal >= ? AND d.tanggal < ?`,
		awal, akhir,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung kerugian periode: %w", err)
	}
	return total, nil
}

// Activities mengambil gabungan aktivitas terbaru dari penerimaan, penjualan,
// retur, stock opname, dan tindak lanjut.
func (r *DashboardRepo) Activities(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	var hasil []dashboardActivityRaw

	purchases, err := r.activitiesPurchase(ctx, limit)
	if err != nil {
		return nil, err
	}
	hasil = append(hasil, purchases...)

	sales, err := r.activitiesSale(ctx, limit)
	if err != nil {
		return nil, err
	}
	hasil = append(hasil, sales...)

	returns, err := r.activitiesReturn(ctx, limit)
	if err != nil {
		return nil, err
	}
	hasil = append(hasil, returns...)

	opnames, err := r.activitiesOpname(ctx, limit)
	if err != nil {
		return nil, err
	}
	hasil = append(hasil, opnames...)

	disposals, err := r.activitiesDisposal(ctx, limit)
	if err != nil {
		return nil, err
	}
	hasil = append(hasil, disposals...)

	return hasil, nil
}

func (r *DashboardRepo) activitiesPurchase(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT COALESCE(MAX(br.tanggal_terima), p.tgl_faktur), s.nama_pbf,
		       p.no_faktur, p.total, u.nama
		  FROM purchases p
		  JOIN suppliers s ON s.id = p.supplier_id
		  JOIN users u ON u.id = p.user_id
		  LEFT JOIN batch_receipts br ON br.purchase_id = p.id
		 GROUP BY p.id, s.nama_pbf, p.no_faktur, p.total, u.nama
		 ORDER BY COALESCE(MAX(br.tanggal_terima), p.tgl_faktur) DESC, p.id DESC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil aktivitas penerimaan: %w", err)
	}
	defer rows.Close()
	var hasil []dashboardActivityRaw
	for rows.Next() {
		var a dashboardActivityRaw
		a.Jenis = "PENERIMAAN"
		if err := rows.Scan(&a.Waktu, &a.Nama, &a.NoBatch, &a.Total, &a.Petugas); err != nil {
			return nil, fmt.Errorf("gagal membaca aktivitas penerimaan: %w", err)
		}
		hasil = append(hasil, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca aktivitas penerimaan: %w", err)
	}
	return hasil, nil
}

func (r *DashboardRepo) activitiesSale(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.tanggal, u.nama, s.total
		  FROM sales s
		  JOIN users u ON u.id = s.user_id
		 ORDER BY s.tanggal DESC, s.id DESC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil aktivitas penjualan: %w", err)
	}
	defer rows.Close()
	var hasil []dashboardActivityRaw
	for rows.Next() {
		var a dashboardActivityRaw
		a.Jenis = "PENJUALAN"
		if err := rows.Scan(&a.Waktu, &a.Petugas, &a.Total); err != nil {
			return nil, fmt.Errorf("gagal membaca aktivitas penjualan: %w", err)
		}
		hasil = append(hasil, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca aktivitas penjualan: %w", err)
	}
	return hasil, nil
}

func (r *DashboardRepo) activitiesReturn(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT r.tanggal, m.nama, r.qty_dasar, m.satuan_dasar,
		       COALESCE(r.alasan, ''), r.status_kelayakan, u.nama
		  FROM returns r
		  JOIN users u ON u.id = r.user_id
		  JOIN sale_item_batches sib ON sib.id = r.sale_item_batch_id
		  JOIN sale_items si ON si.id = sib.sale_item_id
		  JOIN medicine_units mu ON mu.id = si.unit_id
		  JOIN medicines m ON m.id = mu.medicine_id
		 ORDER BY r.tanggal DESC, r.id DESC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil aktivitas retur: %w", err)
	}
	defer rows.Close()
	var hasil []dashboardActivityRaw
	for rows.Next() {
		var a dashboardActivityRaw
		var status string
		a.Jenis = "RETUR"
		if err := rows.Scan(&a.Waktu, &a.Nama, &a.Qty, &a.Satuan, &a.Keterangan, &status, &a.Petugas); err != nil {
			return nil, fmt.Errorf("gagal membaca aktivitas retur: %w", err)
		}
		a.NoBatch = status
		hasil = append(hasil, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca aktivitas retur: %w", err)
	}
	return hasil, nil
}

func (r *DashboardRepo) activitiesOpname(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT so.tanggal, m.nama, so.qty_sistem, so.qty_fisik, m.satuan_dasar, u.nama
		  FROM stock_opnames so
		  JOIN users u ON u.id = so.user_id
		  JOIN batches b ON b.id = so.batch_id
		  JOIN medicines m ON m.id = b.medicine_id
		 ORDER BY so.tanggal DESC, so.id DESC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil aktivitas opname: %w", err)
	}
	defer rows.Close()
	var hasil []dashboardActivityRaw
	for rows.Next() {
		var a dashboardActivityRaw
		var sistem, fisik float64
		a.Jenis = "OPNAME"
		if err := rows.Scan(&a.Waktu, &a.Nama, &sistem, &fisik, &a.Satuan, &a.Petugas); err != nil {
			return nil, fmt.Errorf("gagal membaca aktivitas opname: %w", err)
		}
		a.Qty = fisik - sistem
		a.Total = sistem
		hasil = append(hasil, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca aktivitas opname: %w", err)
	}
	return hasil, nil
}

func (r *DashboardRepo) activitiesDisposal(ctx context.Context, limit int) ([]dashboardActivityRaw, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT d.tanggal, m.nama, d.jenis, d.alasan, d.qty_dasar, m.satuan_dasar, u.nama
		  FROM batch_disposals d
		  JOIN batch_receipts r ON r.id = d.batch_receipt_id
		  JOIN batches b ON b.id = r.batch_id
		  JOIN medicines m ON m.id = b.medicine_id
		  JOIN users u ON u.id = d.user_id
		 ORDER BY d.tanggal DESC, d.id DESC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil aktivitas tindak lanjut: %w", err)
	}
	defer rows.Close()
	var hasil []dashboardActivityRaw
	for rows.Next() {
		var a dashboardActivityRaw
		a.Jenis = "TINDAK_LANJUT"
		if err := rows.Scan(&a.Waktu, &a.Nama, &a.NoBatch, &a.Keterangan, &a.Qty, &a.Satuan, &a.Petugas); err != nil {
			return nil, fmt.Errorf("gagal membaca aktivitas tindak lanjut: %w", err)
		}
		hasil = append(hasil, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca aktivitas tindak lanjut: %w", err)
	}
	return hasil, nil
}

// OpnameTerakhir mengambil ringkasan opname pada tanggal terakhir yang tercatat.
func (r *DashboardRepo) OpnameTerakhir(ctx context.Context) (*dashboardOpnameRaw, error) {
	var o dashboardOpnameRaw
	err := r.DB.QueryRowContext(ctx, `
		SELECT so.tanggal, u.nama, COALESCE(so.catatan, '')
		  FROM stock_opnames so
		  JOIN users u ON u.id = so.user_id
		 ORDER BY so.tanggal DESC, so.id DESC
		 LIMIT 1`).Scan(&o.Tanggal, &o.Pelaksana, &o.Catatan)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil opname terakhir: %w", err)
	}

	if err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT so.batch_id), COALESCE(SUM(so.qty_sistem), 0),
		       COALESCE(SUM(so.qty_fisik), 0)
		  FROM stock_opnames so
		 WHERE DATE(so.tanggal) = DATE(?)`, o.Tanggal,
	).Scan(&o.JumlahBatch, &o.QtySistem, &o.QtyFisik); err != nil {
		return nil, fmt.Errorf("gagal menghitung opname terakhir: %w", err)
	}
	if err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*)
		  FROM stock_opname_details d
		  JOIN stock_opnames so ON so.id = d.stock_opname_id
		 WHERE DATE(so.tanggal) = DATE(?)`, o.Tanggal,
	).Scan(&o.JumlahLapisan); err != nil {
		return nil, fmt.Errorf("gagal menghitung lapisan opname: %w", err)
	}
	o.Selisih = o.QtyFisik - o.QtySistem
	return &o, nil
}

// PendingReturns menghitung dan mengambil retur yang menunggu pemeriksaan Owner.
func (r *DashboardRepo) PendingReturns(ctx context.Context) (int, []dashboardPendingReturn, error) {
	var total int
	if err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM returns WHERE status_kelayakan = 'MENUNGGU_PEMERIKSAAN'`,
	).Scan(&total); err != nil {
		return 0, nil, fmt.Errorf("gagal menghitung retur menunggu: %w", err)
	}

	rows, err := r.DB.QueryContext(ctx, `
		SELECT m.nama, r.qty_dasar, m.satuan_dasar
		  FROM returns r
		  JOIN sale_item_batches sib ON sib.id = r.sale_item_batch_id
		  JOIN sale_items si ON si.id = sib.sale_item_id
		  JOIN medicine_units mu ON mu.id = si.unit_id
		  JOIN medicines m ON m.id = mu.medicine_id
		 WHERE r.status_kelayakan = 'MENUNGGU_PEMERIKSAAN'
		 ORDER BY r.tanggal DESC, r.id DESC
		 LIMIT 2`)
	if err != nil {
		return 0, nil, fmt.Errorf("gagal mengambil retur menunggu: %w", err)
	}
	defer rows.Close()

	var hasil []dashboardPendingReturn
	for rows.Next() {
		var item dashboardPendingReturn
		if err := rows.Scan(&item.Nama, &item.Qty, &item.Satuan); err != nil {
			return 0, nil, fmt.Errorf("gagal membaca retur menunggu: %w", err)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("gagal membaca retur menunggu: %w", err)
	}
	return total, hasil, nil
}
