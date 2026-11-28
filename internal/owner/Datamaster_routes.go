package owner

import (
	"net/http"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// RegisterRoutes mendaftarkan route data master. Semua route wajib login dan
// hanya untuk OWNER.
//
// Route "GET /data-master" lebih spesifik daripada route halaman umum di
// router.go ("/data-master" untuk semua method), sehingga yang dipakai adalah
// handler ini dan bukan halaman demo.
func (h *DataMasterHandler) RegisterRoutes(mux *http.ServeMux, authMw *middleware.Auth) {
	ownerOnly := func(fn http.HandlerFunc) http.Handler {
		return authMw.RequireLogin(middleware.RequireRole(model.RoleOwner)(fn))
	}

	mux.Handle("GET "+dataMasterPath, ownerOnly(h.Index))

	// Obat
	mux.Handle("POST "+dataMasterPath+"/obat", ownerOnly(h.CreateMedicine))
	mux.Handle("POST "+dataMasterPath+"/obat/{id}/edit", ownerOnly(h.UpdateMedicine))
	mux.Handle("POST "+dataMasterPath+"/obat/{id}/status", ownerOnly(h.SetMedicineStatus))

	// Satuan dan harga jual
	mux.Handle("POST "+dataMasterPath+"/obat/{id}/satuan", ownerOnly(h.CreateUnit))
	mux.Handle("POST "+dataMasterPath+"/satuan/{id}/edit", ownerOnly(h.UpdateUnit))
	mux.Handle("POST "+dataMasterPath+"/satuan/{id}/status", ownerOnly(h.SetUnitStatus))

	// PBF
	mux.Handle("POST "+dataMasterPath+"/pbf", ownerOnly(h.CreateSupplier))
	mux.Handle("POST "+dataMasterPath+"/pbf/{id}/edit", ownerOnly(h.UpdateSupplier))
}
