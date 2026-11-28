package owner

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DashboardService menyusun data dashboard dari repository.
type DashboardService struct {
	Repo *DashboardRepo
	Now  func() time.Time
}

func (s *DashboardService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Load mengambil seluruh data dashboard dan mengubahnya ke bentuk siap render.
func (s *DashboardService) Load(ctx context.Context) (*DashboardPage, error) {
	now := s.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	cutoff := today.AddDate(0, 1, 0)
	start7 := today.AddDate(0, 0, -6)
	end7 := today.AddDate(0, 0, 1)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	prevMonthStart := monthStart.AddDate(0, -1, 0)

	snapshot, err := s.Repo.Snapshot(ctx, today, cutoff)
	if err != nil {
		return nil, err
	}
	lowStock, err := s.Repo.LowStock(ctx, cutoff)
	if err != nil {
		return nil, err
	}
	problems, err := s.Repo.Problems(ctx, today, cutoff)
	if err != nil {
		return nil, err
	}
	daily, err := s.Repo.DailySales(ctx, start7, end7)
	if err != nil {
		return nil, err
	}
	labaBulanIni, err := s.Repo.LabaPeriode(ctx, monthStart, end7)
	if err != nil {
		return nil, err
	}
	labaBulanLalu, err := s.Repo.LabaPeriode(ctx, prevMonthStart, monthStart)
	if err != nil {
		return nil, err
	}
	kerugian, err := s.Repo.KerugianPeriode(ctx, monthStart, end7)
	if err != nil {
		return nil, err
	}
	activitiesRaw, err := s.Repo.Activities(ctx, 8)
	if err != nil {
		return nil, err
	}
	opnameRaw, err := s.Repo.OpnameTerakhir(ctx)
	if err != nil {
		return nil, err
	}
	pendingCount, pendingReturns, err := s.Repo.PendingReturns(ctx)
	if err != nil {
		return nil, err
	}

	page := &DashboardPage{
		TanggalPanjang: formatTanggalPanjang(today),
		KPI:            buildDashboardKPI(snapshot, lowStock, labaBulanIni, labaBulanLalu, kerugian),
		Chart:          buildDashboardChart(daily, start7, today),
		Composition:    buildDashboardComposition(snapshot),
		NearBatches:    buildDashboardBatches(problems, today, 5),
		Activities:     buildDashboardActivities(activitiesRaw, now, 4),
	}
	page.Alerts = buildDashboardAlerts(problems, lowStock, pendingReturns, today, 5)
	page.AlertCount = snapshot.NearCount + snapshot.ExpiredCount + snapshot.BlockedCount + len(lowStock) + pendingCount
	page.Opname = buildDashboardOpname(opnameRaw)
	return page, nil
}

func buildDashboardKPI(snapshot *dashboardSnapshot, low []dashboardLowStock, laba, labaLalu, kerugian float64) DashboardKPI {
	kpi := DashboardKPI{
		StokBolehDijual:      formatAngka(snapshot.SellQty),
		StokMinimum:          len(low),
		BatchMendekati:       snapshot.NearCount,
		BatchDiblokir:        snapshot.BlockedCount,
		LabaKotor:            formatRupiahDashboard(laba),
		Kerugian:             formatRupiahDashboard(kerugian),
		StokBolehClass:       "safe",
		StokBolehStatus:      "Aman",
		StokMinimumClass:     "safe",
		StokMinimumStatus:    "Aman",
		BatchMendekatiClass:  "safe",
		BatchMendekatiStatus: "Tidak ada batch",
		BatchDiblokirClass:   "safe",
		BatchDiblokirStatus:  "Tidak ada",
	}
	if snapshot.SellQty <= 0 {
		kpi.StokBolehClass = "warning"
		kpi.StokBolehStatus = "Kosong"
	}
	if len(low) > 0 {
		kpi.StokMinimumClass = "warning"
		kpi.StokMinimumStatus = "Perlu Restock"
	}
	if snapshot.NearCount > 0 {
		kpi.BatchMendekatiClass = "warning"
		kpi.BatchMendekatiStatus = fmt.Sprintf("%d batch perlu dipantau", snapshot.NearCount)
	}
	if snapshot.BlockedCount > 0 {
		kpi.BatchDiblokirClass = "danger"
		kpi.BatchDiblokirStatus = "Karantina"
	}
	if labaLalu != 0 {
		growth := (laba - labaLalu) / labaLalu * 100
		if growth >= 0 {
			kpi.LabaGrowth = "↑ +" + formatPersen(growth) + " dari bln lalu"
			kpi.LabaGrowthClass = "positive"
		} else {
			kpi.LabaGrowth = "↓ " + formatPersen(growth) + " dari bln lalu"
			kpi.LabaGrowthClass = "negative"
		}
	} else {
		kpi.LabaGrowth = "Belum ada data bulan lalu"
	}
	return kpi
}

func buildDashboardComposition(snapshot *dashboardSnapshot) DashboardComposition {
	total := snapshot.SellQty + snapshot.NearQty + snapshot.BlockedQty + snapshot.ExpiredQty
	pct := func(v float64) float64 {
		if total <= 0 {
			return 0
		}
		return v / total * 100
	}
	totalPct := "0%"
	if total > 0 {
		totalPct = "100%"
	}
	return DashboardComposition{
		SellValue:    formatAngka(snapshot.SellQty),
		SellWidth:    formatWidth(pct(snapshot.SellQty)),
		SellPct:      formatPersen(pct(snapshot.SellQty)),
		NearValue:    formatAngka(snapshot.NearQty),
		NearWidth:    formatWidth(pct(snapshot.NearQty)),
		NearPct:      formatPersen(pct(snapshot.NearQty)),
		BlockedValue: formatAngka(snapshot.BlockedQty),
		BlockedWidth: formatWidth(pct(snapshot.BlockedQty)),
		BlockedPct:   formatPersen(pct(snapshot.BlockedQty)),
		ExpiredValue: formatAngka(snapshot.ExpiredQty),
		ExpiredWidth: formatWidth(pct(snapshot.ExpiredQty)),
		ExpiredPct:   formatPersen(pct(snapshot.ExpiredQty)),
		Total:        formatAngka(total),
		TotalPct:     totalPct,
	}
}

func buildDashboardChart(daily []dashboardDaily, start, today time.Time) DashboardChart {
	byDate := make(map[string]dashboardDaily, len(daily))
	for _, item := range daily {
		byDate[item.Tanggal.Format("2006-01-02")] = item
	}

	values := make([]dashboardDaily, 0, 7)
	maxSale, maxLaba := 0.0, 0.0
	for i := 0; i < 7; i++ {
		d := start.AddDate(0, 0, i)
		item := byDate[d.Format("2006-01-02")]
		item.Tanggal = d
		values = append(values, item)
		if item.Penjualan > maxSale {
			maxSale = item.Penjualan
		}
		if item.Laba > maxLaba {
			maxLaba = item.Laba
		}
	}

	chart := DashboardChart{Period: formatTanggalPendek(start) + " – " + formatTanggalPendek(today)}
	var totalPenjualan, totalLaba float64
	points := make([]string, 0, 7)
	for i, item := range values {
		x := 22 + i*88
		barH := 0
		if maxSale > 0 && item.Penjualan > 0 {
			barH = int(math.Round(219 * item.Penjualan / maxSale))
			if barH < 4 {
				barH = 4
			}
		}
		pointY := 188
		if maxLaba > 0 {
			pointY = 188 - int(math.Round(180*item.Laba/maxLaba))
		}
		isToday := sameDate(item.Tanggal, today)
		chart.Bars = append(chart.Bars, DashboardChartBar{X: x, Y: 227 - barH, H: barH, Today: isToday})
		chart.PointList = append(chart.PointList, DashboardChartPoint{X: x + 19, Y: pointY, R: 4, Today: isToday})
		if isToday {
			chart.PointList[len(chart.PointList)-1].R = 5
		}
		points = append(points, fmt.Sprintf("%d,%d", x+19, pointY))
		label := formatTanggalChart(item.Tanggal)
		if isToday {
			label = "Hari Ini"
		}
		chart.Labels = append(chart.Labels, DashboardChartLabel{Text: label, Today: isToday})
		totalPenjualan += item.Penjualan
		totalLaba += item.Laba
	}
	chart.Points = strings.Join(points, " ")
	chart.TotalPenjualan = formatRupiahDashboard(totalPenjualan)
	chart.TotalLaba = formatRupiahDashboard(totalLaba)
	if totalPenjualan > 0 {
		chart.Margin = formatPersen(totalLaba / totalPenjualan * 100)
	} else {
		chart.Margin = "0%"
	}
	return chart
}

func buildDashboardBatches(problems []dashboardProblem, today time.Time, limit int) []DashboardBatch {
	if len(problems) > limit {
		problems = problems[:limit]
	}
	hasil := make([]DashboardBatch, 0, len(problems))
	for _, item := range problems {
		status, class := "Mendekati batas jual", "warning"
		edClass := "amber-text"
		if item.StatusBatch == "DIBLOKIR" {
			status, class, edClass = "Diblokir", "danger", "red-text"
		} else if !item.Kadaluarsa.After(today) {
			status, class, edClass = "Kedaluwarsa", "danger", "red-text"
		}
		hasil = append(hasil, DashboardBatch{
			Nama:        item.Nama,
			NoBatch:     item.NoBatch,
			Stok:        formatAngka(item.Qty) + " " + item.Satuan,
			ED:          formatTanggalPendek(item.Kadaluarsa),
			EDClass:     edClass,
			Status:      status,
			StatusClass: class,
		})
	}
	return hasil
}

func buildDashboardAlerts(problems []dashboardProblem, low []dashboardLowStock, returns []dashboardPendingReturn, today time.Time, limit int) []DashboardAlert {
	alerts := make([]DashboardAlert, 0, len(problems)+len(low)+len(returns))
	for _, item := range problems {
		switch {
		case item.StatusBatch == "DIBLOKIR":
			detail := item.AlasanBlokir
			if detail == "" {
				detail = "Stok dikarantina"
			}
			alerts = append(alerts, DashboardAlert{
				Title: item.Nama, Sub: "Batch: " + item.NoBatch,
				BadgeText: "Batch Diblokir", BadgeClass: "red-text",
				Detail: detail, Link: "/kedaluwarsa",
			})
		case !item.Kadaluarsa.After(today):
			alerts = append(alerts, DashboardAlert{
				Title: item.Nama, Sub: "Batch: " + item.NoBatch,
				BadgeText: "Kedaluwarsa", BadgeClass: "red-text",
				Detail: "Lewat " + strconv.Itoa(daysBetween(item.Kadaluarsa, today)) + " hari – tidak boleh dijual",
				Link:   "/kedaluwarsa",
			})
		default:
			alerts = append(alerts, DashboardAlert{
				Title: item.Nama, Sub: "Batch: " + item.NoBatch,
				BadgeText:  "Hampir ED (" + formatTanggalPendek(item.Kadaluarsa) + ")",
				BadgeClass: "amber-text",
				Detail:     strconv.Itoa(daysBetween(today, item.Kadaluarsa)) + " hari tersisa – FEFO",
				Link:       "/cek-stok",
			})
		}
	}
	for _, item := range low {
		alerts = append(alerts, DashboardAlert{
			Title: item.Nama, Sub: item.Kode,
			BadgeText: "Stok Minimum", BadgeClass: "amber-text",
			Detail: "Sisa " + formatAngka(item.Stok) + " " + item.Satuan + ", Min. " + formatAngka(item.Minimum) + " " + item.Satuan,
			Link:   "/data-master",
		})
	}
	for _, item := range returns {
		alerts = append(alerts, DashboardAlert{
			Title: "Retur: " + item.Nama, Sub: "Menunggu pemeriksaan",
			BadgeText: "Retur Menunggu", BadgeClass: "amber-text",
			Detail: formatAngka(item.Qty) + " " + item.Satuan + " perlu dinilai kelayakannya",
			Link:   "/retur",
		})
	}
	if len(alerts) > limit {
		alerts = alerts[:limit]
	}
	return alerts
}

func buildDashboardActivities(items []dashboardActivityRaw, now time.Time, limit int) []DashboardActivity {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Waktu.After(items[j].Waktu) })
	if len(items) > limit {
		items = items[:limit]
	}
	hasil := make([]DashboardActivity, 0, len(items))
	for _, item := range items {
		activity := DashboardActivity{Time: waktuRelatif(item.Waktu, now), Actor: "Petugas: " + item.Petugas}
		switch item.Jenis {
		case "PENERIMAAN":
			activity.Icon, activity.IconClass = "▣", "coral"
			activity.Title = "Penerimaan PBF: " + item.Nama
			activity.Detail = "Faktur #" + item.NoBatch + " • Total " + formatRupiahDashboard(item.Total)
			activity.Actor = "Petugas: " + item.Petugas
		case "PENJUALAN":
			activity.Icon, activity.IconClass = "▤", "green"
			activity.Title = "Penjualan via Kasir"
			activity.Detail = "Transaksi kasir • Total " + formatRupiahDashboard(item.Total)
			activity.Actor = "Kasir: " + item.Petugas
		case "RETUR":
			activity.Icon, activity.IconClass = "♧", "amber"
			activity.Title = "Retur Konsumen: " + item.Nama
			activity.Detail = formatAngka(item.Qty) + " " + item.Satuan + " • " + labelStatusRetur(item.NoBatch)
			activity.Actor = "Petugas: " + item.Petugas
		case "OPNAME":
			activity.Icon, activity.IconClass = "☑", "peach"
			activity.Title = "Stock Opname: " + item.Nama
			activity.Detail = "Sistem " + formatAngka(item.Total) + " • Selisih " + formatAngka(item.Qty) + " " + item.Satuan
			activity.Actor = "Petugas: " + item.Petugas
		case "TINDAK_LANJUT":
			activity.Icon, activity.IconClass = "↺", "red"
			activity.Title = "Tindak Lanjut: " + item.Nama
			activity.Detail = labelJenisTindakLanjut(item.NoBatch) + " • " + formatAngka(item.Qty) + " " + item.Satuan + " • " + item.Keterangan
			activity.Actor = "Petugas: " + item.Petugas
		}
		hasil = append(hasil, activity)
	}
	return hasil
}

func buildDashboardOpname(o *dashboardOpnameRaw) DashboardOpname {
	if o == nil {
		return DashboardOpname{
			Ada: false, Tanggal: "Belum ada", Pelaksana: "-",
			JumlahBatch: "-", JumlahLapisan: "-",
			Selisih: "-", Status: "Belum ada opname", Catatan: "Belum ada catatan pemeriksaan.", Jadwal: "Belum dijadwalkan",
		}
	}
	accuracy := 100.0
	if o.QtySistem > 0 {
		accuracy = 100 - math.Abs(o.Selisih)/o.QtySistem*100
	}
	selisihClass, statusClass, status := "positive", "positive", "Selesai & Sesuai"
	if math.Abs(o.Selisih) > 0.0005 {
		selisihClass, statusClass, status = "negative", "negative", "Selesai dengan selisih"
	}
	catatan := o.Catatan
	if catatan == "" {
		catatan = "Tidak ada catatan pemeriksaan."
	}
	return DashboardOpname{
		Ada:           true,
		Tanggal:       formatTanggalWaktu(o.Tanggal),
		Pelaksana:     o.Pelaksana,
		JumlahBatch:   strconv.Itoa(o.JumlahBatch) + " batch",
		JumlahLapisan: strconv.Itoa(o.JumlahLapisan) + " lapisan",
		Selisih:       formatAngka(o.Selisih) + " unit (Akurat " + formatPersen(accuracy) + ")",
		SelisihClass:  selisihClass,
		Status:        status,
		StatusClass:   statusClass,
		Catatan:       catatan,
		Jadwal:        "Belum dijadwalkan",
	}
}

func labelJenisTindakLanjut(jenis string) string {
	if jenis == "RETUR_PBF" {
		return "Retur PBF"
	}
	return "Pemusnahan"
}

func labelStatusRetur(status string) string {
	switch status {
	case "MENUNGGU_PEMERIKSAAN":
		return "Menunggu pemeriksaan"
	case "LAYAK_JUAL":
		return "Layak jual"
	case "TIDAK_LAYAK_JUAL":
		return "Tidak layak jual"
	default:
		return status
	}
}

func sameDate(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func daysBetween(from, to time.Time) int {
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, to.Location())
	return int(to.Sub(from).Hours() / 24)
}

var bulanPanjang = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
var bulanPendek = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func formatTanggalPanjang(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), bulanPanjang[int(t.Month())-1], t.Year())
}

func formatTanggalPendek(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), bulanPendek[int(t.Month())-1], t.Year())
}

func formatTanggalChart(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Day(), bulanPendek[int(t.Month())-1])
}

func formatTanggalWaktu(t time.Time) string {
	return fmt.Sprintf("%d %s %d, %02d.%02d", t.Day(), bulanPanjang[int(t.Month())-1], t.Year(), t.Hour(), t.Minute())
}

func formatAngka(v float64) string {
	rounded := math.Round(v*1000) / 1000
	if math.Abs(rounded-math.Round(rounded)) < 0.000001 {
		return formatRibuan(strconv.FormatInt(int64(math.Round(rounded)), 10))
	}
	s := strconv.FormatFloat(rounded, 'f', 3, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	parts := strings.SplitN(s, ".", 2)
	parts[0] = formatRibuan(parts[0])
	return strings.Join(parts, ",")
}

func formatRupiahDashboard(v float64) string {
	rounded := int64(math.Round(v))
	neg := rounded < 0
	if neg {
		rounded = -rounded
	}
	s := "Rp" + formatRibuan(strconv.FormatInt(rounded, 10))
	if neg {
		s = "-" + s
	}
	return s
}

func formatRibuan(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return sign + s
}

func formatPersen(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1) + "%"
}

func formatWidth(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func waktuRelatif(t, now time.Time) string {
	if t.IsZero() {
		return "-"
	}
	diff := now.Sub(t)
	if diff < time.Minute {
		return "baru saja"
	}
	if diff < time.Hour {
		return strconv.Itoa(int(diff.Minutes())) + " menit lalu"
	}
	if diff < 24*time.Hour {
		return strconv.Itoa(int(diff.Hours())) + " jam lalu"
	}
	if diff < 7*24*time.Hour {
		return strconv.Itoa(int(diff.Hours()/24)) + " hari lalu"
	}
	return formatTanggalPendek(t)
}
