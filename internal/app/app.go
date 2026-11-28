package app

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/auth"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/cashier"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/owner"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/router"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/view"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/warehouse"
)

// Application merupakan hasil inisialisasi seluruh komponen utama aplikasi.
// Koneksi database dibuat satu kali di cmd/server, lalu digunakan bersama
// oleh router dan modul yang nantinya dihubungkan.
type Application struct {
	Handler http.Handler
}

// New menyiapkan renderer dan router aplikasi.
// Dependency bisnis (repository, service, dan handler fitur) dapat ditambahkan
// di sini ketika masing-masing modul sudah selesai diimplementasikan.
func New(db *sql.DB) (*Application, error) {
	if db == nil {
		return nil, errors.New("koneksi database tidak boleh nil")
	}

	renderer, err := view.NewRenderer()
	if err != nil {
		return nil, err
	}

	authSvc := &auth.Service{Repo: &auth.Repo{DB: db}}
	authMw := middleware.NewAuth(authSvc, false) // false: localhost memakai http
	authHandler := auth.NewHandler(authSvc, authMw, renderer)

	mux := router.New(db, renderer, authHandler, authMw)

	// Modul Owner: dashboard ringkasan stok, penjualan, dan opname.
	dashboardSvc := &owner.DashboardService{Repo: &owner.DashboardRepo{DB: db}}
	owner.NewDashboardHandler(dashboardSvc, router.PageRenderer(renderer, "dashboard")).
		RegisterRoutes(mux, authMw)

	// Modul Owner: manajemen pengguna (khusus OWNER).
	userSvc := &owner.UserService{Repo: &owner.UserRepo{DB: db}}
	owner.NewUserHandler(userSvc, router.PageRenderer(renderer, "manajemen_pengguna")).
		RegisterRoutes(mux, authMw)

	// Modul Owner: data master obat, satuan, harga jual, dan PBF (khusus OWNER).
	medicineRepo := &owner.MedicineRepo{DB: db}
	owner.NewDataMasterHandler(
		&owner.MedicineService{Repo: medicineRepo},
		&owner.UnitService{Repo: &owner.UnitRepo{DB: db}, Medicines: medicineRepo},
		&owner.SupplierService{Repo: &owner.SupplierRepo{DB: db}},
		router.PageRenderer(renderer, "data_master"),
	).RegisterRoutes(mux, authMw)

	// Modul Petugas Gudang memakai connection pool yang sama dengan auth.
	warehouseHandler := warehouse.NewHandler(
		warehouse.NewService(warehouse.NewRepository(db)),
	)
	warehouseHandler.RegisterRoutes(mux, authMw)

	// Modul kasir: penjualan, retur konsumen, dan laporan laba.
	cashierSvc := cashier.NewService(cashier.NewRepository(db), cashier.StokKasir{})
	cashier.NewHandler(cashierSvc).RegisterRoutes(mux, authMw)

	// Modul laporan (khusus OWNER). Perhitungan laba memakai service kasir
	// agar angkanya sama dengan endpoint /laporan/laba.
	owner.NewLaporanHandler(
		&owner.LaporanService{Repo: &owner.LaporanRepo{DB: db}, Laba: cashierSvc},
		router.PageRenderer(renderer, "laporan"),
	).RegisterRoutes(mux, authMw)

	return &Application{
		Handler: mux,
	}, nil
}
