package owner

// DashboardPage adalah data yang dikirim ke template dashboard sebagai .Data.
type DashboardPage struct {
	TanggalPanjang string

	KPI         DashboardKPI
	Chart       DashboardChart
	Composition DashboardComposition

	AlertCount  int
	Alerts      []DashboardAlert
	NearBatches []DashboardBatch
	Activities  []DashboardActivity
	Opname      DashboardOpname
}

// DashboardKPI adalah nilai kartu ringkasan di bagian atas dashboard.
type DashboardKPI struct {
	StokBolehDijual      string
	StokBolehStatus      string
	StokBolehClass       string
	StokMinimum          int
	StokMinimumStatus    string
	StokMinimumClass     string
	BatchMendekati       int
	BatchMendekatiStatus string
	BatchMendekatiClass  string
	BatchDiblokir        int
	BatchDiblokirStatus  string
	BatchDiblokirClass   string
	LabaKotor            string
	LabaGrowth           string
	LabaGrowthClass      string
	Kerugian             string
}

// DashboardChart adalah data grafik penjualan dan laba kotor tujuh hari.
type DashboardChart struct {
	Period         string
	Bars           []DashboardChartBar
	Points         string
	PointList      []DashboardChartPoint
	Labels         []DashboardChartLabel
	TotalPenjualan string
	TotalLaba      string
	Margin         string
}

type DashboardChartBar struct {
	X     int
	Y     int
	H     int
	Today bool
}

type DashboardChartPoint struct {
	X     int
	Y     int
	R     int
	Today bool
}

type DashboardChartLabel struct {
	Text  string
	Today bool
}

// DashboardComposition adalah komposisi kuantitas stok per status jual.
type DashboardComposition struct {
	SellValue    string
	SellWidth    string
	SellPct      string
	NearValue    string
	NearWidth    string
	NearPct      string
	BlockedValue string
	BlockedWidth string
	BlockedPct   string
	ExpiredValue string
	ExpiredWidth string
	ExpiredPct   string
	Total        string
	TotalPct     string
}

// DashboardAlert adalah satu baris peringatan yang perlu ditindaklanjuti.
type DashboardAlert struct {
	Title      string
	Sub        string
	BadgeText  string
	BadgeClass string
	Detail     string
	Link       string
}

// DashboardBatch adalah satu baris batch bermasalah / mendekati kedaluwarsa.
type DashboardBatch struct {
	Nama        string
	NoBatch     string
	Stok        string
	ED          string
	EDClass     string
	Status      string
	StatusClass string
}

// DashboardActivity adalah satu baris log aktivitas terbaru.
type DashboardActivity struct {
	Icon      string
	IconClass string
	Title     string
	Time      string
	Detail    string
	Actor     string
}

// DashboardOpname adalah ringkasan hasil stock opname terakhir.
type DashboardOpname struct {
	Ada           bool
	Tanggal       string
	Pelaksana     string
	JumlahBatch   string
	JumlahLapisan string
	Selisih       string
	SelisihClass  string
	Status        string
	StatusClass   string
	Catatan       string
	Jadwal        string
}
