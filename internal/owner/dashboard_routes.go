package owner

import (
	"net/http"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// RegisterRoutes mendaftarkan route dashboard Owner. Route GET yang lebih
// spesifik mengalahkan route halaman umum di router.go.
func (h *DashboardHandler) RegisterRoutes(mux *http.ServeMux, authMw *middleware.Auth) {
	ownerOnly := func(fn http.HandlerFunc) http.Handler {
		return authMw.RequireLogin(middleware.RequireRole(model.RoleOwner)(fn))
	}
	mux.Handle("GET /dashboard", ownerOnly(h.Index))
}
