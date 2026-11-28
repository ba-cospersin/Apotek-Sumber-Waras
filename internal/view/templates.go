package view

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

// Renderer memuat dan merender template HTML aplikasi.
type Renderer struct {
	login   *template.Template
	profile *template.Template
	pages   map[string]*template.Template
}

// LoginData adalah data yang ditampilkan pada halaman login.
// Kontrak ini dipertahankan agar internal/auth tidak perlu diubah.
type LoginData struct {
	Error      string
	Identifier string
}

// PageData adalah data bersama yang dikirim ke layout, partial, dan halaman.
type PageData struct {
	Title       string
	Subtitle    string
	PageCSS     string
	PageJS      string
	ActivePage  string
	CurrentDate string
	RoleLabel   string
	AvatarText  string
	HomeURL     string
	User        model.User
	Routes      map[string]string
	Data        any
}

// DashboardData dipertahankan untuk kompatibilitas dengan pemanggil lama.
type DashboardData struct {
	Title        string
	PageCSS      string
	ActivePage   string
	DashboardURL string
	CurrentDate  string
	User         model.User
}

var pageFiles = map[string]string{
	"dashboard":          "web/templates/dashboard.html",
	"kasir":              "web/templates/kasir.html",
	"penerimaan":         "web/templates/penerimaan.html",
	"cek_stok":           "web/templates/cek_stok.html",
	"retur":              "web/templates/retur.html",
	"stock_opname":       "web/templates/stock_opname.html",
	"kedaluwarsa":        "web/templates/kedaluwarsa.html",
	"laporan":            "web/templates/laporan.html",
	"data_master":        "web/templates/data_master.html",
	"manajemen_pengguna": "web/templates/manajemen_pengguna.html",
	"struk_penjualan":    "web/templates/cashier/struk_penjualan.html",
}

// NewRenderer memuat setiap halaman bersama layout dan partial yang dipakai ulang.
// Jalankan server dari root repository agar path web/templates ditemukan.
func NewRenderer() (*Renderer, error) {
	loginTemplate, err := template.ParseFiles("web/templates/auth/login.html")
	if err != nil {
		return nil, fmt.Errorf("gagal memuat template login: %w", err)
	}

	profileTemplate, err := template.ParseFiles("web/templates/profil.html")
	if err != nil {
		return nil, fmt.Errorf("gagal memuat template profil: %w", err)
	}

	commonFiles := []string{
		"web/templates/layouts/base.html",
		"web/templates/partials/header.html",
		"web/templates/partials/sidebar.html",
	}

	pages := make(map[string]*template.Template, len(pageFiles))
	for name, pageFile := range pageFiles {
		files := append(append([]string{}, commonFiles...), pageFile)
		pageTemplate, parseErr := template.ParseFiles(files...)
		if parseErr != nil {
			return nil, fmt.Errorf("gagal memuat template halaman %q: %w", name, parseErr)
		}
		pages[name] = pageTemplate
	}

	return &Renderer{login: loginTemplate, profile: profileTemplate, pages: pages}, nil
}

// RenderLogin merender halaman login dengan status HTTP yang ditentukan.
func (rd *Renderer) RenderLogin(w http.ResponseWriter, status int, data LoginData) {
	var output bytes.Buffer
	if err := rd.login.ExecuteTemplate(&output, "login.html", data); err != nil {
		http.Error(w, "Terjadi kesalahan saat menampilkan halaman", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = output.WriteTo(w)
}

// RenderProfile merender halaman profil standalone tanpa layout aplikasi.
func (rd *Renderer) RenderProfile(w http.ResponseWriter, status int, data PageData) {
	var output bytes.Buffer
	if err := rd.profile.ExecuteTemplate(&output, "profil.html", data); err != nil {
		http.Error(w, "Terjadi kesalahan saat menampilkan halaman", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = output.WriteTo(w)
}

// RoleLabel memetakan role database ke label yang ditampilkan di UI.
func RoleLabel(role string) string {
	switch role {
	case model.RoleCashier:
		return "Kasir"
	case model.RoleWarehouse:
		return "Petugas Gudang"
	default:
		return "Owner"
	}
}

// AvatarText mengambil huruf pertama nama pengguna untuk avatar.
func AvatarText(nama string) string {
	for _, r := range strings.TrimSpace(nama) {
		if r != ' ' {
			return strings.ToUpper(string(r))
		}
	}
	return "?"
}

// RenderPage merender salah satu halaman dengan layout utama yang sama.
func (rd *Renderer) RenderPage(w http.ResponseWriter, status int, pageName string, data PageData) {
	pageTemplate, ok := rd.pages[pageName]
	if !ok {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	var output bytes.Buffer
	if err := pageTemplate.ExecuteTemplate(&output, "base", data); err != nil {
		http.Error(w, "Terjadi kesalahan saat menampilkan halaman", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = output.WriteTo(w)
}

// RenderDashboard dipertahankan sebagai wrapper agar integrasi lama tidak langsung rusak.
func (rd *Renderer) RenderDashboard(w http.ResponseWriter, status int, data DashboardData) {
	routes := map[string]string{
		"dashboard":          "/dashboard",
		"kasir":              "/kasir",
		"penerimaan":         "/penerimaan",
		"cek_stok":           "/cek-stok",
		"retur":              "/retur",
		"stock_opname":       "/stock-opname",
		"kedaluwarsa":        "/kedaluwarsa",
		"laporan":            "/laporan",
		"data_master":        "/data-master",
		"manajemen_pengguna": "/manajemen-pengguna",
		"struk_penjualan":    "/struk-penjualan",
	}
	homeURL := data.DashboardURL
	if homeURL == "" {
		homeURL = routes["dashboard"]
	}
	rd.RenderPage(w, status, "dashboard", PageData{
		Title:       data.Title,
		PageCSS:     data.PageCSS,
		ActivePage:  data.ActivePage,
		CurrentDate: data.CurrentDate,
		RoleLabel:   "Owner",
		AvatarText:  "H",
		HomeURL:     homeURL,
		User:        data.User,
		Routes:      routes,
	})
}
