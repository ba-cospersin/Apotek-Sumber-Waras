package owner

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const dataMasterPath = "/data-master"

// Nilai tab pada query ?tab=.
const (
	tabObat   = "obat"
	tabSatuan = "satuan"
	tabPBF    = "pbf"
)

// Nilai FormMode: dialog yang perlu dibuka lagi setelah aksi gagal.
const (
	modeObatTambah   = "obat-tambah"
	modeObatUbah     = "obat-ubah"
	modeSatuanTambah = "satuan-tambah"
	modeSatuanUbah   = "satuan-ubah"
	modePBFTambah    = "pbf-tambah"
	modePBFUbah      = "pbf-ubah"
)

// Isian form yang dikembalikan ke halaman saat aksi gagal.
type (
	ObatForm struct {
		Kode, Nama, Kategori, SatuanDasar, StokMinimum, HargaJual string
	}
	SatuanForm struct {
		NamaSatuan, IsiPerSatuanDasar, HargaJual string
	}
	PBFForm struct {
		NamaPBF, Alamat, Kontak string
	}
)

// DataMasterPage adalah data yang dikirim ke template sebagai .Data.
type DataMasterPage struct {
	Tab        string // "obat" | "satuan" | "pbf"
	Medicines  []MedicineRow
	Categories []string
	SelectedID int64         // obat yang dipilih pada tab satuan
	Selected   *MedicineRow  // nil bila belum ada obat
	Units      []UnitRow     // satuan milik obat terpilih
	Suppliers  []SupplierRow // daftar PBF

	Notice string // pesan sukses (dari ?ok=kode)
	Error  string // pesan gagal

	FormMode string // dialog yang perlu dibuka lagi
	EditID   int64  // id data yang sedang diubah

	ObatForm   ObatForm
	SatuanForm SatuanForm
	PBFForm    PBFForm
}

// Kode pesan sukses pada query ?ok=. Pesan dipetakan di server agar teks
// tidak bisa dipalsukan lewat URL.
var dataMasterNotices = map[string]string{
	"obat-dibuat":          "Obat berhasil ditambahkan.",
	"obat-diubah":          "Data obat berhasil diubah.",
	"obat-diaktifkan":      "Obat berhasil diaktifkan.",
	"obat-dinonaktifkan":   "Obat berhasil dinonaktifkan.",
	"satuan-dibuat":        "Satuan berhasil ditambahkan.",
	"satuan-diubah":        "Satuan berhasil diubah.",
	"satuan-diaktifkan":    "Satuan berhasil diaktifkan.",
	"satuan-dinonaktifkan": "Satuan berhasil dinonaktifkan.",
	"pbf-dibuat":           "PBF berhasil ditambahkan.",
	"pbf-diubah":           "Data PBF berhasil diubah.",
}

// DataMasterHandler melayani halaman data master (obat, satuan, PBF).
type DataMasterHandler struct {
	Medicines *MedicineService
	Units     *UnitService
	Suppliers *SupplierService
	Render    PageRenderer
}

func NewDataMasterHandler(m *MedicineService, u *UnitService, s *SupplierService, render PageRenderer) *DataMasterHandler {
	return &DataMasterHandler{Medicines: m, Units: u, Suppliers: s, Render: render}
}

// Get mengambil satu satuan (dipakai handler untuk mengetahui obat induknya).
func (s *UnitService) Get(ctx context.Context, id int64) (UnitRow, error) {
	return s.Repo.GetByID(ctx, s.Repo.DB, id)
}

// ---------------------------------------------------------------- halaman

// Index menampilkan halaman (GET /data-master?tab=...&obat=...).
func (h *DataMasterHandler) Index(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	h.show(w, r, http.StatusOK, DataMasterPage{
		Tab:    normalizeTab(q.Get("tab")),
		Notice: dataMasterNotices[q.Get("ok")],
	})
}

// ------------------------------------------------------------------- obat

// CreateMedicine menambah obat (POST /data-master/obat).
func (h *DataMasterHandler) CreateMedicine(w http.ResponseWriter, r *http.Request) {
	if !parseFormOrFail(w, r) {
		return
	}
	form := ObatForm{
		Kode:        r.PostFormValue("kode"),
		Nama:        r.PostFormValue("nama"),
		Kategori:    r.PostFormValue("kategori"),
		SatuanDasar: r.PostFormValue("satuan_dasar"),
		StokMinimum: r.PostFormValue("stok_minimum"),
		HargaJual:   r.PostFormValue("harga_jual"),
	}

	_, err := h.Medicines.Create(r.Context(), CreateMedicineInput{
		Kode: form.Kode, Nama: form.Nama, Kategori: form.Kategori,
		SatuanDasar: form.SatuanDasar, StokMinimum: form.StokMinimum, HargaJual: form.HargaJual,
	})
	if err != nil {
		h.showError(w, r, "tambah obat", err, DataMasterPage{Tab: tabObat, FormMode: modeObatTambah, ObatForm: form})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabObat, 0, "obat-dibuat"), http.StatusSeeOther)
}

// UpdateMedicine mengubah nama, kategori, dan stok minimum
// (POST /data-master/obat/{id}/edit).
func (h *DataMasterHandler) UpdateMedicine(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	form := ObatForm{
		Nama:        r.PostFormValue("nama"),
		Kategori:    r.PostFormValue("kategori"),
		StokMinimum: r.PostFormValue("stok_minimum"),
	}

	err := h.Medicines.Update(r.Context(), id, UpdateMedicineInput{
		Nama: form.Nama, Kategori: form.Kategori, StokMinimum: form.StokMinimum,
	})
	if err != nil {
		h.showError(w, r, "ubah obat", err, DataMasterPage{Tab: tabObat, FormMode: modeObatUbah, EditID: id, ObatForm: form})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabObat, 0, "obat-diubah"), http.StatusSeeOther)
}

// SetMedicineStatus mengaktifkan atau menonaktifkan obat
// (POST /data-master/obat/{id}/status, field aktif = true atau false).
func (h *DataMasterHandler) SetMedicineStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	active, err := strconv.ParseBool(r.PostFormValue("aktif"))
	if err != nil {
		h.show(w, r, http.StatusBadRequest, DataMasterPage{Tab: tabObat, Error: "Status tidak valid."})
		return
	}

	if err := h.Medicines.SetActive(r.Context(), id, active); err != nil {
		h.showError(w, r, "ubah status obat", err, DataMasterPage{Tab: tabObat})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabObat, 0, "obat-"+statusCode(active)), http.StatusSeeOther)
}

// ----------------------------------------------------------------- satuan

// CreateUnit menambah satuan jual pada obat (POST /data-master/obat/{id}/satuan).
func (h *DataMasterHandler) CreateUnit(w http.ResponseWriter, r *http.Request) {
	medicineID, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	form := SatuanForm{
		NamaSatuan:        r.PostFormValue("nama_satuan"),
		IsiPerSatuanDasar: r.PostFormValue("isi_per_satuan_dasar"),
		HargaJual:         r.PostFormValue("harga_jual"),
	}

	_, err := h.Units.Create(r.Context(), medicineID, CreateUnitInput{
		NamaSatuan: form.NamaSatuan, IsiPerSatuanDasar: form.IsiPerSatuanDasar, HargaJual: form.HargaJual,
	})
	if err != nil {
		h.showError(w, r, "tambah satuan", err, DataMasterPage{
			Tab: tabSatuan, SelectedID: medicineID, FormMode: modeSatuanTambah, SatuanForm: form,
		})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabSatuan, medicineID, "satuan-dibuat"), http.StatusSeeOther)
}

// UpdateUnit mengubah isi dan harga satuan (POST /data-master/satuan/{id}/edit).
func (h *DataMasterHandler) UpdateUnit(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	unit, err := h.Units.Get(r.Context(), id)
	if err != nil {
		h.showError(w, r, "ambil satuan", err, DataMasterPage{Tab: tabSatuan})
		return
	}
	form := SatuanForm{
		IsiPerSatuanDasar: r.PostFormValue("isi_per_satuan_dasar"),
		HargaJual:         r.PostFormValue("harga_jual"),
	}

	err = h.Units.Update(r.Context(), id, UpdateUnitInput{
		IsiPerSatuanDasar: form.IsiPerSatuanDasar, HargaJual: form.HargaJual,
	})
	if err != nil {
		h.showError(w, r, "ubah satuan", err, DataMasterPage{
			Tab: tabSatuan, SelectedID: unit.MedicineID, FormMode: modeSatuanUbah, EditID: id, SatuanForm: form,
		})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabSatuan, unit.MedicineID, "satuan-diubah"), http.StatusSeeOther)
}

// SetUnitStatus mengaktifkan atau menonaktifkan satuan
// (POST /data-master/satuan/{id}/status, field aktif = true atau false).
func (h *DataMasterHandler) SetUnitStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	unit, err := h.Units.Get(r.Context(), id)
	if err != nil {
		h.showError(w, r, "ambil satuan", err, DataMasterPage{Tab: tabSatuan})
		return
	}
	active, err := strconv.ParseBool(r.PostFormValue("aktif"))
	if err != nil {
		h.show(w, r, http.StatusBadRequest, DataMasterPage{Tab: tabSatuan, SelectedID: unit.MedicineID, Error: "Status tidak valid."})
		return
	}

	if err := h.Units.SetActive(r.Context(), id, active); err != nil {
		h.showError(w, r, "ubah status satuan", err, DataMasterPage{Tab: tabSatuan, SelectedID: unit.MedicineID})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabSatuan, unit.MedicineID, "satuan-"+statusCode(active)), http.StatusSeeOther)
}

// -------------------------------------------------------------------- PBF

// CreateSupplier menambah PBF (POST /data-master/pbf).
func (h *DataMasterHandler) CreateSupplier(w http.ResponseWriter, r *http.Request) {
	if !parseFormOrFail(w, r) {
		return
	}
	form := PBFForm{
		NamaPBF: r.PostFormValue("nama_pbf"),
		Alamat:  r.PostFormValue("alamat"),
		Kontak:  r.PostFormValue("kontak"),
	}

	_, err := h.Suppliers.Create(r.Context(), SupplierInput{NamaPBF: form.NamaPBF, Alamat: form.Alamat, Kontak: form.Kontak})
	if err != nil {
		h.showError(w, r, "tambah PBF", err, DataMasterPage{Tab: tabPBF, FormMode: modePBFTambah, PBFForm: form})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabPBF, 0, "pbf-dibuat"), http.StatusSeeOther)
}

// UpdateSupplier mengubah data PBF (POST /data-master/pbf/{id}/edit).
func (h *DataMasterHandler) UpdateSupplier(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !parseFormOrFail(w, r) {
		return
	}
	form := PBFForm{
		NamaPBF: r.PostFormValue("nama_pbf"),
		Alamat:  r.PostFormValue("alamat"),
		Kontak:  r.PostFormValue("kontak"),
	}

	err := h.Suppliers.Update(r.Context(), id, SupplierInput{NamaPBF: form.NamaPBF, Alamat: form.Alamat, Kontak: form.Kontak})
	if err != nil {
		h.showError(w, r, "ubah PBF", err, DataMasterPage{Tab: tabPBF, FormMode: modePBFUbah, EditID: id, PBFForm: form})
		return
	}
	http.Redirect(w, r, dataMasterURL(tabPBF, 0, "pbf-diubah"), http.StatusSeeOther)
}

// ---------------------------------------------------------------- helper

// show melengkapi data halaman (obat, kategori, satuan, PBF) lalu merender.
func (h *DataMasterHandler) show(w http.ResponseWriter, r *http.Request, status int, page DataMasterPage) {
	ctx := r.Context()
	if page.Tab == "" {
		page.Tab = tabObat
	}

	medicines, err := h.Medicines.List(ctx)
	if err != nil {
		h.fail(w, "daftar obat", err)
		return
	}
	page.Medicines = medicines

	if page.Categories, err = h.Medicines.Categories(ctx); err != nil {
		h.fail(w, "daftar kategori", err)
		return
	}
	if page.Suppliers, err = h.Suppliers.List(ctx); err != nil {
		h.fail(w, "daftar PBF", err)
		return
	}

	// Obat terpilih untuk tab satuan: dari form/redirect, lalu ?obat=, lalu obat pertama.
	if page.SelectedID == 0 {
		if id, err := strconv.ParseInt(r.URL.Query().Get("obat"), 10, 64); err == nil && id > 0 {
			page.SelectedID = id
		}
	}
	for i := range page.Medicines {
		if page.Medicines[i].ID == page.SelectedID {
			page.Selected = &page.Medicines[i]
			break
		}
	}
	if page.Selected == nil && len(page.Medicines) > 0 {
		page.Selected = &page.Medicines[0]
		page.SelectedID = page.Medicines[0].ID
	}

	if page.Selected != nil {
		if page.Units, err = h.Units.ListByMedicine(ctx, page.Selected.ID); err != nil {
			h.fail(w, "daftar satuan", err)
			return
		}
	}

	h.Render(w, r, status, page)
}

// showError menerjemahkan error service, mencatat error server, lalu
// merender ulang halaman beserta isian form.
func (h *DataMasterHandler) showError(w http.ResponseWriter, r *http.Request, aksi string, err error, page DataMasterPage) {
	status, msg := dataMasterErrorStatus(err)
	if status == http.StatusInternalServerError {
		log.Printf("%s: %v", aksi, err)
	}
	page.Error = msg
	h.show(w, r, status, page)
}

func (h *DataMasterHandler) fail(w http.ResponseWriter, aksi string, err error) {
	log.Printf("%s: %v", aksi, err)
	http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
}

// dataMasterErrorStatus menerjemahkan error service menjadi status HTTP dan
// pesan yang aman ditampilkan. Error tak dikenal tidak dibocorkan ke pengguna.
func dataMasterErrorStatus(err error) (int, string) {
	var ve *ValidasiError
	switch {
	case errors.As(err, &ve):
		return http.StatusUnprocessableEntity, ve.Pesan
	case errors.Is(err, ErrKodeObatTerpakai):
		return http.StatusConflict, upperFirst(ErrKodeObatTerpakai.Error())
	case errors.Is(err, ErrNamaPBFTerpakai):
		return http.StatusConflict, upperFirst(ErrNamaPBFTerpakai.Error())
	case errors.Is(err, ErrSatuanTerpakai):
		return http.StatusConflict, upperFirst(ErrSatuanTerpakai.Error())
	case errors.Is(err, ErrSatuanDasarTetapAktif):
		return http.StatusConflict, upperFirst(ErrSatuanDasarTetapAktif.Error())
	case errors.Is(err, ErrObatTidakDitemukan):
		return http.StatusNotFound, upperFirst(ErrObatTidakDitemukan.Error())
	case errors.Is(err, ErrPBFTidakDitemukan):
		return http.StatusNotFound, upperFirst(ErrPBFTidakDitemukan.Error())
	case errors.Is(err, ErrSatuanTidakDitemukan):
		return http.StatusNotFound, upperFirst(ErrSatuanTidakDitemukan.Error())
	default:
		return http.StatusInternalServerError, "Terjadi kesalahan pada server."
	}
}

// normalizeTab hanya menerima tab yang dikenal; selain itu kembali ke obat.
func normalizeTab(s string) string {
	switch s {
	case tabSatuan, tabPBF:
		return s
	default:
		return tabObat
	}
}

// dataMasterURL menyusun URL redirect setelah aksi berhasil.
func dataMasterURL(tab string, medicineID int64, notice string) string {
	v := url.Values{}
	v.Set("tab", tab)
	if medicineID > 0 {
		v.Set("obat", strconv.FormatInt(medicineID, 10))
	}
	v.Set("ok", notice)
	return dataMasterPath + "?" + v.Encode()
}

func statusCode(active bool) string {
	if active {
		return "diaktifkan"
	}
	return "dinonaktifkan"
}

func parseFormOrFail(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Permintaan tidak valid", http.StatusBadRequest)
		return false
	}
	return true
}

func parsePathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func upperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
