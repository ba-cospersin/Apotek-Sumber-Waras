package owner

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/middleware"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
)

const usersPath = "/manajemen-pengguna"

// PageRenderer merender halaman manajemen pengguna dengan layout aplikasi.
// Fungsi ini disediakan router, sehingga handler tidak perlu mengetahui
// detail layout (header, sidebar, tanggal, dan sebagainya).
type PageRenderer func(w http.ResponseWriter, r *http.Request, status int, data any)

// UserForm adalah isian form yang dikembalikan ke halaman saat aksi gagal.
// Password sengaja tidak pernah dikembalikan.
type UserForm struct {
	Nama     string
	Username string
	Email    string
	Role     string
}

// UsersPage adalah data yang dikirim ke template sebagai .Data.
type UsersPage struct {
	Users         []UserRow
	Search        string   // nilai q saat ini
	RoleFilter    string   // nilai role saat ini (kosong = semua)
	Roles         []string // pilihan role: OWNER, KASIR, GUDANG
	CurrentUserID int64    // untuk menonaktifkan toggle akun sendiri di UI
	Notice        string   // pesan sukses (dari ?ok=kode)
	Error         string   // pesan gagal
	FormMode      string   // "tambah" | "ubah" | "" (dialog yang perlu dibuka lagi)
	EditID        int64    // id pengguna yang sedang diubah (FormMode "ubah")
	Form          UserForm // isian yang dikembalikan
}

// Kode pesan sukses pada query ?ok=. Pesan dipetakan di server agar teks
// tidak bisa dipalsukan lewat URL.
var noticeMessages = map[string]string{
	"dibuat":          "Pengguna berhasil ditambahkan.",
	"diubah":          "Data pengguna berhasil diubah.",
	"password-diubah": "Password pengguna berhasil diperbarui. Pengguna harus login ulang.",
	"diaktifkan":      "Akun berhasil diaktifkan.",
	"dinonaktifkan":   "Akun berhasil dinonaktifkan.",
}

type UserHandler struct {
	Svc    *UserService
	Render PageRenderer
}

func NewUserHandler(svc *UserService, render PageRenderer) *UserHandler {
	return &UserHandler{Svc: svc, Render: render}
}

// Index menampilkan daftar pengguna (GET /manajemen-pengguna).
func (h *UserHandler) Index(w http.ResponseWriter, r *http.Request) {
	page := UsersPage{Notice: noticeMessages[r.URL.Query().Get("ok")]}
	h.show(w, r, http.StatusOK, page)
}

// Create membuat akun baru (POST /manajemen-pengguna).
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Permintaan tidak valid", http.StatusBadRequest)
		return
	}

	form := UserForm{
		Nama:     r.PostFormValue("nama"),
		Username: r.PostFormValue("username"),
		Email:    r.PostFormValue("email"),
		Role:     r.PostFormValue("role"),
	}

	_, err := h.Svc.Create(r.Context(), CreateUserInput{
		Nama:     form.Nama,
		Username: form.Username,
		Email:    form.Email,
		Role:     form.Role,
		Password: r.PostFormValue("password"),
	})
	if err != nil {
		status, msg := userErrorStatus(err)
		h.logIfServerError(status, "tambah pengguna", err)
		h.show(w, r, status, UsersPage{Error: msg, FormMode: "tambah", Form: form})
		return
	}

	http.Redirect(w, r, usersPath+"?ok=dibuat", http.StatusSeeOther)
}

// Update mengubah nama, email, dan role (POST /manajemen-pengguna/{id}/edit).
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Permintaan tidak valid", http.StatusBadRequest)
		return
	}

	form := UserForm{
		Nama:  r.PostFormValue("nama"),
		Email: r.PostFormValue("email"),
		Role:  r.PostFormValue("role"),
	}
	password := r.PostFormValue("password")

	err := h.Svc.Update(r.Context(), id, UpdateUserInput{
		Nama: form.Nama, Email: form.Email, Role: form.Role,
		Password: password,
	})
	if err != nil {
		status, msg := userErrorStatus(err)
		h.logIfServerError(status, "ubah pengguna", err)
		h.show(w, r, status, UsersPage{Error: msg, FormMode: "ubah", EditID: id, Form: form})
		return
	}

	notice := "diubah"
	if password != "" {
		notice = "password-diubah"
	}
	http.Redirect(w, r, usersPath+"?ok="+notice, http.StatusSeeOther)
}

// SetStatus mengaktifkan atau menonaktifkan akun
// (POST /manajemen-pengguna/{id}/status, field aktif = true atau false).
func (h *UserHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Permintaan tidak valid", http.StatusBadRequest)
		return
	}

	active, err := strconv.ParseBool(r.PostFormValue("aktif"))
	if err != nil {
		h.show(w, r, http.StatusBadRequest, UsersPage{Error: "Status tidak valid."})
		return
	}

	actor, ok := middleware.CurrentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := h.Svc.SetActive(r.Context(), actor.ID, id, active); err != nil {
		status, msg := userErrorStatus(err)
		h.logIfServerError(status, "ubah status pengguna", err)
		h.show(w, r, status, UsersPage{Error: msg})
		return
	}

	code := "dinonaktifkan"
	if active {
		code = "diaktifkan"
	}
	http.Redirect(w, r, usersPath+"?ok="+code, http.StatusSeeOther)
}

// show melengkapi data halaman (daftar, filter, user saat ini) lalu merender.
func (h *UserHandler) show(w http.ResponseWriter, r *http.Request, status int, page UsersPage) {
	query := r.URL.Query()
	page.Search = query.Get("q")
	page.RoleFilter = query.Get("role")
	page.Roles = []string{model.RoleOwner, model.RoleCashier, model.RoleWarehouse}

	if actor, ok := middleware.CurrentUser(r); ok {
		page.CurrentUserID = actor.ID
	}

	users, err := h.Svc.List(r.Context(), page.Search, page.RoleFilter)
	var ve *ValidasiError
	switch {
	case errors.As(err, &ve):
		// Filter role tidak valid: tampilkan semua, beri tahu pengguna.
		page.Error = ve.Pesan
		page.RoleFilter = ""
		users, err = h.Svc.List(r.Context(), page.Search, "")
	}
	if err != nil {
		log.Printf("daftar pengguna: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	page.Users = users

	h.Render(w, r, status, page)
}

func (h *UserHandler) logIfServerError(status int, aksi string, err error) {
	if status == http.StatusInternalServerError {
		log.Printf("%s: %v", aksi, err)
	}
}

// userErrorStatus menerjemahkan error service menjadi status HTTP dan pesan
// yang aman ditampilkan. Error tak dikenal tidak dibocorkan ke pengguna.
func userErrorStatus(err error) (int, string) {
	var ve *ValidasiError
	switch {
	case errors.As(err, &ve):
		return http.StatusUnprocessableEntity, ve.Pesan
	case errors.Is(err, ErrUsernameTerpakai),
		errors.Is(err, ErrEmailTerpakai),
		errors.Is(err, ErrOwnerTerakhir),
		errors.Is(err, ErrNonaktifkanDiriSendiri):
		return http.StatusConflict, err.Error()
	case errors.Is(err, ErrUserTidakDitemukan):
		return http.StatusNotFound, err.Error()
	default:
		return http.StatusInternalServerError, "Terjadi kesalahan pada server."
	}
}

func parseUserID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
