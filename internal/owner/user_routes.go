package owner

import (
	"net/http"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// RegisterRoutes mendaftarkan route manajemen pengguna. Semua route wajib login
// dan hanya untuk OWNER. Pola yang sama dipakai modul kasir dan gudang.
//
// Route GET lebih spesifik daripada route halaman umum di router.go
// ("/manajemen-pengguna" untuk semua method), sehingga yang dipakai adalah
// handler ini dan bukan halaman demo.
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux, authMw *middleware.Auth) {
	ownerOnly := func(fn http.HandlerFunc) http.Handler {
		return authMw.RequireLogin(middleware.RequireRole(model.RoleOwner)(fn))
	}

	mux.Handle("GET "+usersPath, ownerOnly(h.Index))
	mux.Handle("POST "+usersPath, ownerOnly(h.Create))
	mux.Handle("POST "+usersPath+"/{id}/edit", ownerOnly(h.Update))
	mux.Handle("POST "+usersPath+"/{id}/status", ownerOnly(h.SetStatus))
}
