package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/model"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/owner"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/view"
)

func renderDataMaster(t *testing.T, page owner.DataMasterPage) (int, string) {
	t.Helper()

	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	rec := httptest.NewRecorder()
	renderer.RenderPage(rec, http.StatusOK, "data_master", view.PageData{
		Title:      "Data Master",
		ActivePage: "data_master",
		User:       model.User{ID: 1, Nama: "Owner Demo", Role: model.RoleOwner, IsActive: true},
		RoleLabel:  "Owner",
		Routes:     map[string]string{"data_master": "/data-master"},
		Data:       page,
	})
	return rec.Code, rec.Body.String()
}

func sampleDataMasterPage() owner.DataMasterPage {
	med := owner.MedicineRow{ID: 1, Kode: "OBT-001", Nama: "Paracetamol 500mg", Kategori: "Obat Bebas",
		SatuanDasar: "Tablet", StokMinimum: "100.000", IsActive: true}
	return owner.DataMasterPage{
		Tab:        "obat",
		Medicines:  []owner.MedicineRow{med},
		Categories: []string{"Obat Bebas"},
		SelectedID: 1,
		Selected:   &med,
		Units: []owner.UnitRow{
			{ID: 10, MedicineID: 1, NamaSatuan: "Box", IsiPerSatuanDasar: "100.000", HargaJual: "45000.00", IsActive: true, SatuanDasar: "Tablet"},
			{ID: 11, MedicineID: 1, NamaSatuan: "Tablet", IsiPerSatuanDasar: "1.000", HargaJual: "600.00", IsActive: true, IsBase: true, SatuanDasar: "Tablet"},
		},
		Suppliers: []owner.SupplierRow{{ID: 1, NamaPBF: "PT Kimia Farma Trading", Alamat: "Jl. Budi Utomo No. 1", Kontak: "(021) 384-5678", JumlahFaktur: 18}},
	}
}

func TestDataMasterTemplateRendersData(t *testing.T) {
	code, body := renderDataMaster(t, sampleDataMasterPage())
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", code, body)
	}
	for _, want := range []string{
		"OBT-001", "Paracetamol 500mg", "100 Tablet", // obat
		"Rp45.000", "100 Tablet", "satuan dasar", // satuan
		"PT Kimia Farma Trading", "18<br>Faktur", // PBF
		`action="/data-master/obat"`, `action="/data-master/obat/1/edit"`, `action="/data-master/obat/1/satuan"`,
		`action="/data-master/satuan/10/edit"`, `action="/data-master/pbf"`, `action="/data-master/pbf/1/edit"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("halaman tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "(demo)") {
		t.Error("halaman masih memuat teks demo")
	}
}

func TestDataMasterTemplateEscapesInput(t *testing.T) {
	page := sampleDataMasterPage()
	page.Medicines[0].Nama = `<script>alert(1)</script>`
	page.Selected = &page.Medicines[0]

	_, body := renderDataMaster(t, page)
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("nama obat tidak di-escape")
	}
}

func TestDataMasterTemplateReopensDialogOnError(t *testing.T) {
	page := sampleDataMasterPage()
	page.Error = "Kode obat sudah terdaftar"
	page.FormMode = "obat-tambah"
	page.ObatForm = owner.ObatForm{Kode: "OBT-001", Nama: "Duplikat"}

	_, body := renderDataMaster(t, page)
	if !strings.Contains(body, `data-dialog="medicine-dialog"`) {
		t.Error("dialog tambah obat tidak dibuka ulang")
	}
	if !strings.Contains(body, "Kode obat sudah terdaftar") {
		t.Error("pesan error tidak tampil")
	}
	if !strings.Contains(body, `value="Duplikat"`) {
		t.Error("isian form tidak dikembalikan")
	}
}

func TestDataMasterTemplateSelectsTab(t *testing.T) {
	page := sampleDataMasterPage()
	page.Tab = "pbf"

	_, body := renderDataMaster(t, page)
	if !strings.Contains(body, `data-master-panel="pbf" role="tabpanel" >`) {
		t.Error("panel PBF seharusnya tidak hidden")
	}
	if !strings.Contains(body, `data-master-panel="obat" role="tabpanel" hidden>`) {
		t.Error("panel obat seharusnya hidden")
	}
}

func TestDataMasterTemplateWithoutData(t *testing.T) {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	rec := httptest.NewRecorder()
	renderer.RenderPage(rec, http.StatusOK, "data_master", view.PageData{
		Title: "Data Master", User: model.User{Role: model.RoleOwner}, Routes: map[string]string{},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
