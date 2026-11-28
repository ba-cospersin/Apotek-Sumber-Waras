package owner

import (
	"log"
	"net/http"
)

// DashboardHandler menangani halaman dashboard Owner.
type DashboardHandler struct {
	Svc    *DashboardService
	Render PageRenderer
}

func NewDashboardHandler(svc *DashboardService, render PageRenderer) *DashboardHandler {
	return &DashboardHandler{Svc: svc, Render: render}
}

// Index menampilkan dashboard dengan data dari database.
func (h *DashboardHandler) Index(w http.ResponseWriter, r *http.Request) {
	page, err := h.Svc.Load(r.Context())
	if err != nil {
		log.Printf("dashboard: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	h.Render(w, r, http.StatusOK, page)
}
