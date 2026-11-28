package owner

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestDataMasterErrorStatus(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"validasi", &ValidasiError{"Nama obat wajib diisi"}, http.StatusUnprocessableEntity, "Nama obat wajib diisi"},
		{"kode terpakai", ErrKodeObatTerpakai, http.StatusConflict, "Kode obat sudah terdaftar"},
		{"nama pbf terpakai", ErrNamaPBFTerpakai, http.StatusConflict, "Nama PBF sudah terdaftar"},
		{"satuan terpakai", ErrSatuanTerpakai, http.StatusConflict, "Nama satuan sudah ada pada obat ini"},
		{"satuan dasar", ErrSatuanDasarTetapAktif, http.StatusConflict, "Satuan dasar tidak dapat dinonaktifkan"},
		{"obat tidak ada", ErrObatTidakDitemukan, http.StatusNotFound, "Obat tidak ditemukan"},
		{"pbf tidak ada", ErrPBFTidakDitemukan, http.StatusNotFound, "PBF tidak ditemukan"},
		{"satuan tidak ada", ErrSatuanTidakDitemukan, http.StatusNotFound, "Satuan tidak ditemukan"},
		{"terbungkus", fmt.Errorf("lapisan: %w", ErrKodeObatTerpakai), http.StatusConflict, "Kode obat sudah terdaftar"},
		{"tak dikenal", errors.New("koneksi putus: dial tcp 10.0.0.1"), http.StatusInternalServerError, "Terjadi kesalahan pada server."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, msg := dataMasterErrorStatus(tt.err)
			if status != tt.wantStatus || msg != tt.wantMsg {
				t.Errorf("dataMasterErrorStatus() = (%d, %q), want (%d, %q)", status, msg, tt.wantStatus, tt.wantMsg)
			}
		})
	}
}

func TestNormalizeTab(t *testing.T) {
	tests := map[string]string{
		"obat": "obat", "satuan": "satuan", "pbf": "pbf",
		"": "obat", "OBAT": "obat", "lain": "obat", "<script>": "obat",
	}
	for in, want := range tests {
		if got := normalizeTab(in); got != want {
			t.Errorf("normalizeTab(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDataMasterURL(t *testing.T) {
	tests := []struct {
		tab    string
		obat   int64
		notice string
		want   string
	}{
		{"obat", 0, "obat-dibuat", "/data-master?ok=obat-dibuat&tab=obat"},
		{"satuan", 7, "satuan-diubah", "/data-master?obat=7&ok=satuan-diubah&tab=satuan"},
		{"pbf", 0, "pbf-diubah", "/data-master?ok=pbf-diubah&tab=pbf"},
	}
	for _, tt := range tests {
		if got := dataMasterURL(tt.tab, tt.obat, tt.notice); got != tt.want {
			t.Errorf("dataMasterURL(%q, %d, %q) = %q, want %q", tt.tab, tt.obat, tt.notice, got, tt.want)
		}
	}
}

func TestEveryRedirectNoticeHasMessage(t *testing.T) {
	codes := []string{
		"obat-dibuat", "obat-diubah", "obat-" + statusCode(true), "obat-" + statusCode(false),
		"satuan-dibuat", "satuan-diubah", "satuan-" + statusCode(true), "satuan-" + statusCode(false),
		"pbf-dibuat", "pbf-diubah",
	}
	for _, code := range codes {
		if dataMasterNotices[code] == "" {
			t.Errorf("kode pesan %q belum punya teks di dataMasterNotices", code)
		}
	}
}

func TestDialogID(t *testing.T) {
	tests := []struct {
		mode string
		edit int64
		want string
	}{
		{modeObatTambah, 0, "medicine-dialog"},
		{modeObatUbah, 12, "medicine-edit-12"},
		{modeSatuanTambah, 0, "unit-dialog"},
		{modeSatuanUbah, 5, "unit-edit-5"},
		{modePBFTambah, 0, "supplier-dialog"},
		{modePBFUbah, 3, "supplier-edit-3"},
		{"", 9, ""},
	}
	for _, tt := range tests {
		page := DataMasterPage{FormMode: tt.mode, EditID: tt.edit}
		if got := page.DialogID(); got != tt.want {
			t.Errorf("DialogID(%q, %d) = %q, want %q", tt.mode, tt.edit, got, tt.want)
		}
	}
}

func TestFormInputHelpers(t *testing.T) {
	m := MedicineRow{StokMinimum: "100.000"}
	if got := m.StokMinimumInput(); got != "100" {
		t.Errorf("StokMinimumInput() = %q, want 100", got)
	}
	u := UnitRow{IsiPerSatuanDasar: "10.000", HargaJual: "5000.00"}
	if u.IsiInput() != "10" || u.HargaInput() != "5000" {
		t.Errorf("IsiInput/HargaInput = %q/%q, want 10/5000", u.IsiInput(), u.HargaInput())
	}
	if got := (UnitRow{HargaJual: "1250.50"}).HargaInput(); got != "1250.5" {
		t.Errorf("HargaInput(1250.50) = %q, want 1250.5", got)
	}
}

func TestSupplierSearchText(t *testing.T) {
	s := SupplierRow{NamaPBF: "PT Kimia Farma", Alamat: "Jl. Budi Utomo", Kontak: "(021) 384"}
	if got, want := s.SearchText(), "pt kimia farma jl. budi utomo (021) 384"; got != want {
		t.Errorf("SearchText() = %q, want %q", got, want)
	}
}

func TestUpperFirst(t *testing.T) {
	tests := map[string]string{"obat tidak ditemukan": "Obat tidak ditemukan", "PBF tidak ditemukan": "PBF tidak ditemukan", "": ""}
	for in, want := range tests {
		if got := upperFirst(in); got != want {
			t.Errorf("upperFirst(%q) = %q, want %q", in, got, want)
		}
	}
}
