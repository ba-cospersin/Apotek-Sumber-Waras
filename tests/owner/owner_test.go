package owner_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/tests/support"
)

func TestAlurOwner_HalamanTerisiData(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	owner := support.Masuk(t, s, aktor.Owner.Username, aktor.Owner.Password)

	daftar := []struct {
		path string
		teks string
	}{
		{"/dashboard", "Dashboard Manajemen Stok"},
		{"/laporan?tab=stock", "Stok per Batch"},
		{"/laporan?tab=expiry", "Obat Mendekati Kedaluwarsa"},
		{"/laporan?tab=profit", "Laba Kotor per Transaksi"},
		{"/laporan?tab=loss", "Laporan Kerugian"},
		{"/data-master", "Data Obat"},
		{"/manajemen-pengguna", "Manajemen Pengguna"},
	}

	for _, d := range daftar {
		resp := owner.Get(d.path)
		support.HarusStatus(t, resp, http.StatusOK)
		if body := support.BacaBody(t, resp); !strings.Contains(body, d.teks) {
			t.Errorf("GET %s tidak memuat teks %q", d.path, d.teks)
		}
	}
}

func TestAlurOwner_KelolaDataMasterDanPenolakanDuplikat(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	owner := support.Masuk(t, s, aktor.Owner.Username, aktor.Owner.Password)

	sufiks := fmt.Sprintf("%d", time.Now().UnixNano())
	kode := "T" + sufiks
	nama := "Obat Master " + sufiks
	namaPBF := "PBF Master " + sufiks

	formObat := url.Values{
		"kode":         {kode},
		"nama":         {nama},
		"kategori":     {"Analgesik"},
		"satuan_dasar": {"tablet"},
		"stok_minimum": {"10"},
		"harga_jual":   {"1500"},
	}

	// Sukses: tambah obat beserta satuan dasar otomatis.
	resp := owner.PostForm("/data-master/obat", formObat)
	support.HarusStatus(t, resp, http.StatusSeeOther)

	var medicineID int64
	if err := s.DB.QueryRow(`SELECT id FROM medicines WHERE kode = ?`, kode).Scan(&medicineID); err != nil {
		t.Fatalf("obat hasil tambah tidak ditemukan: %v", err)
	}
	t.Cleanup(func() {
		_, _ = s.DB.Exec(`DELETE FROM medicine_units WHERE medicine_id = ?`, medicineID)
		_, _ = s.DB.Exec(`DELETE FROM medicines WHERE id = ?`, medicineID)
	})
	if n := support.Hitung(t, s.DB,
		`SELECT COUNT(*) FROM medicine_units WHERE medicine_id = ?`, medicineID,
	); n != 1 {
		t.Fatalf("satuan dasar otomatis = %d, seharusnya 1", n)
	}

	// Gagal: kode obat duplikat.
	resp = owner.PostForm("/data-master/obat", formObat)
	support.HarusStatus(t, resp, http.StatusConflict)

	// Sukses: tambah satuan strip.
	resp = owner.PostForm(fmt.Sprintf("/data-master/obat/%d/satuan", medicineID), url.Values{
		"nama_satuan":          {"strip"},
		"isi_per_satuan_dasar": {"10"},
		"harga_jual":           {"14000"},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)
	if n := support.Hitung(t, s.DB,
		`SELECT COUNT(*) FROM medicine_units WHERE medicine_id = ?`, medicineID,
	); n != 2 {
		t.Fatalf("jumlah satuan = %d, seharusnya 2", n)
	}

	// Sukses: tambah PBF.
	formPBF := url.Values{
		"nama_pbf": {namaPBF},
		"alamat":   {"Jl. Uji Sistem"},
		"kontak":   {"0800000000"},
	}
	resp = owner.PostForm("/data-master/pbf", formPBF)
	support.HarusStatus(t, resp, http.StatusSeeOther)

	var supplierID int64
	if err := s.DB.QueryRow(`SELECT id FROM suppliers WHERE nama_pbf = ?`, namaPBF).Scan(&supplierID); err != nil {
		t.Fatalf("PBF hasil tambah tidak ditemukan: %v", err)
	}
	t.Cleanup(func() { _, _ = s.DB.Exec(`DELETE FROM suppliers WHERE id = ?`, supplierID) })

	// Gagal: nama PBF duplikat.
	resp = owner.PostForm("/data-master/pbf", formPBF)
	support.HarusStatus(t, resp, http.StatusConflict)
}

func TestAlurOwner_KelolaAkunResetPasswordDanNonaktif(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)
	owner := support.Masuk(t, s, aktor.Owner.Username, aktor.Owner.Password)

	sufiks := fmt.Sprintf("%d", time.Now().UnixNano())
	username := "uji" + sufiks
	email := username + "@example.test"
	passwordAwal := "Rahasia123!"
	passwordBaru := "Rahasia456!"

	form := url.Values{
		"nama":     {"Kasir Uji " + sufiks},
		"username": {username},
		"email":    {email},
		"role":     {"KASIR"},
		"password": {passwordAwal},
	}

	// Sukses: tambah akun Kasir.
	resp := owner.PostForm("/manajemen-pengguna", form)
	support.HarusStatus(t, resp, http.StatusSeeOther)

	var userID int64
	if err := s.DB.QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&userID); err != nil {
		t.Fatalf("pengguna hasil tambah tidak ditemukan: %v", err)
	}
	t.Cleanup(func() {
		_, _ = s.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
		_, _ = s.DB.Exec(`DELETE FROM users WHERE id = ?`, userID)
	})

	// Gagal: username duplikat.
	duplikat := url.Values{
		"nama":     {"Kasir Duplikat"},
		"username": {username},
		"email":    {"lain" + sufiks + "@example.test"},
		"role":     {"KASIR"},
		"password": {passwordAwal},
	}
	resp = owner.PostForm("/manajemen-pengguna", duplikat)
	support.HarusStatus(t, resp, http.StatusConflict)

	// Sukses: akun baru dapat login.
	baru := support.NewClient(t, s)
	if resp := baru.Login(username, passwordAwal); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login pengguna baru: status %d, seharusnya 303", resp.StatusCode)
	}

	// Sukses: Owner reset password.
	resp = owner.PostForm(fmt.Sprintf("/manajemen-pengguna/%d/edit", userID), url.Values{
		"nama":     {"Kasir Uji " + sufiks},
		"email":    {email},
		"role":     {"KASIR"},
		"password": {passwordBaru},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)

	// Sesi lama harus langsung berakhir.
	resp = baru.Get("/kasir")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("sesi lama setelah reset: status %d, location %q, seharusnya 303 ke /login",
			resp.StatusCode, resp.Header.Get("Location"))
	}

	// Gagal: password lama; sukses: password baru.
	lama := support.NewClient(t, s)
	if resp := lama.Login(username, passwordAwal); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("password lama: status %d, seharusnya 401", resp.StatusCode)
	}
	baruLagi := support.NewClient(t, s)
	if resp := baruLagi.Login(username, passwordBaru); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("password baru: status %d, seharusnya 303", resp.StatusCode)
	}

	// Sukses: nonaktifkan akun; gagal: login berikutnya.
	resp = owner.PostForm(fmt.Sprintf("/manajemen-pengguna/%d/status", userID), url.Values{
		"aktif": {"false"},
	})
	support.HarusStatus(t, resp, http.StatusSeeOther)

	nonaktif := support.NewClient(t, s)
	if resp := nonaktif.Login(username, passwordBaru); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login akun nonaktif: status %d, seharusnya 401", resp.StatusCode)
	}
}
