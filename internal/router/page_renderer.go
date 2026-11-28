package router

import (
	"net/http"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/view"
)

// PageRenderer mengembalikan fungsi yang merender satu halaman dengan layout
// aplikasi (header, sidebar, tanggal, user session). Dipakai handler modul
// yang membawa data sendiri lewat PageData.Data, misalnya manajemen pengguna.
func PageRenderer(renderer *view.Renderer, pageName string) func(w http.ResponseWriter, r *http.Request, status int, data any) {
	var cfg pageConfig
	found := false
	for _, c := range pageConfigs {
		if c.name == pageName {
			cfg, found = c, true
			break
		}
	}

	return func(w http.ResponseWriter, r *http.Request, status int, data any) {
		if !found {
			http.NotFound(w, r)
			return
		}
		pd := buildPageData(cfg, r)
		pd.Data = data
		renderer.RenderPage(w, status, cfg.name, pd)
	}
}

// buildPageData menyusun data bersama halaman. Logikanya sama dengan handler
// halaman umum di router.go: identitas dari session bila ada, bila tidak
// memakai identitas demo.
func buildPageData(cfg pageConfig, r *http.Request) view.PageData {
	user, roleLabel, avatar := previewUser(cfg.defaultRole)
	homeRole := cfg.defaultRole
	if sessionUser, ok := middleware.CurrentUser(r); ok {
		user = sessionUser
		roleLabel = view.RoleLabel(sessionUser.Role)
		avatar = view.AvatarText(sessionUser.Nama)
		homeRole = sessionUser.Role
	}

	return view.PageData{
		Title:       cfg.title,
		Subtitle:    cfg.subtitle,
		PageCSS:     cfg.css,
		PageJS:      cfg.js,
		ActivePage:  cfg.active,
		CurrentDate: currentDateIndonesia(),
		RoleLabel:   roleLabel,
		AvatarText:  avatar,
		HomeURL:     previewHomeURL(homeRole),
		User:        user,
		Routes:      allRoutes(),
	}
}
