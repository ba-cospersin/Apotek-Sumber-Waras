package owner

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// laporanPath adalah URL halaman laporan (kontrak dengan router dan sidebar).
const laporanPath = "/laporan"

// LaporanHandler menangani halaman laporan. Tidak menjalankan SQL dan tidak berisi aturan bisnis.
type LaporanHandler struct {
	Svc    *LaporanService
	Render PageRenderer
}

func NewLaporanHandler(svc *LaporanService, render PageRenderer) *LaporanHandler {
	return &LaporanHandler{Svc: svc, Render: render}
}

// RegisterRoutes mendaftarkan GET /laporan. Wajib login dan hanya OWNER.
// Pola "GET /laporan" lebih spesifik daripada route halaman umum di router.go,
// sehingga handler ini yang dipakai.
func (h *LaporanHandler) RegisterRoutes(mux *http.ServeMux, authMw *middleware.Auth) {
	mux.Handle("GET "+laporanPath,
		authMw.RequireLogin(middleware.RequireRole(model.RoleOwner)(http.HandlerFunc(h.Index))))
}

// Index menangani GET /laporan?tab=&q=&status=&sumber=&dari=&sampai=&page=
func (h *LaporanHandler) Index(w http.ResponseWriter, r *http.Request) {
	qv := r.URL.Query()
	page, _ := strconv.Atoi(qv.Get("page"))

	f := LaporanFilter{
		Tab:    qv.Get("tab"),
		Q:      qv.Get("q"),
		Status: qv.Get("status"),
		Sumber: qv.Get("sumber"),
		Dari:   qv.Get("dari"),
		Sampai: qv.Get("sampai"),
		Page:   page,
	}

	data, err := h.Svc.Susun(r.Context(), f)
	if err != nil {
		if errors.Is(err, ErrLaporanValidasi) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("report: gagal menyusun laporan: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	h.Render(w, r, http.StatusOK, data)
}
