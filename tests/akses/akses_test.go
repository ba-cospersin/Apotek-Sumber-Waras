package akses_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/tests/support"
)

// TestAkses_HalamanSesuaiRole memeriksa matriks akses 12 halaman untuk
// Owner, Kasir, dan Gudang menggunakan login dan session sungguhan.
func TestAkses_HalamanSesuaiRole(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)

	type halaman struct {
		path   string
		status [3]int // owner, kasir, gudang
	}

	daftar := []halaman{
		{"/dashboard", [3]int{http.StatusOK, http.StatusForbidden, http.StatusForbidden}},
		{"/kasir", [3]int{http.StatusOK, http.StatusOK, http.StatusForbidden}},
		{"/penerimaan", [3]int{http.StatusOK, http.StatusForbidden, http.StatusOK}},
		{"/cek-stok", [3]int{http.StatusOK, http.StatusForbidden, http.StatusOK}},
		{"/retur", [3]int{http.StatusOK, http.StatusOK, http.StatusForbidden}},
		{"/stock-opname", [3]int{http.StatusOK, http.StatusForbidden, http.StatusOK}},
		{"/kedaluwarsa", [3]int{http.StatusOK, http.StatusForbidden, http.StatusOK}},
		{"/laporan", [3]int{http.StatusOK, http.StatusForbidden, http.StatusForbidden}},
		{"/data-master", [3]int{http.StatusOK, http.StatusForbidden, http.StatusForbidden}},
		{"/manajemen-pengguna", [3]int{http.StatusOK, http.StatusForbidden, http.StatusForbidden}},
		{"/profil", [3]int{http.StatusOK, http.StatusOK, http.StatusOK}},
		{"/struk-penjualan?id=1", [3]int{http.StatusOK, http.StatusOK, http.StatusForbidden}},
	}

	role := []struct {
		nama string
		id   string
	}{
		{"owner", aktor.Owner.Username},
		{"kasir", aktor.Kasir.Username},
		{"gudang", aktor.Gudang.Username},
	}

	for i, r := range role {
		r := r
		index := i
		t.Run(r.nama, func(t *testing.T) {
			c := support.Masuk(t, s, r.id, "Apotek123!")

			for _, h := range daftar {
				resp := c.Get(h.path)
				want := h.status[index]
				if resp.StatusCode != want {
					t.Errorf("%s GET %s: status %d, seharusnya %d; body: %s",
						r.nama, h.path, resp.StatusCode, want, support.BacaBody(t, resp))
				}
			}
		})
	}
}

func TestAkses_LoginUsernameEmailDanPenolakan(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)

	for _, identifier := range []string{aktor.Owner.Username, aktor.Owner.Email} {
		c := support.NewClient(t, s)
		resp := c.Login(identifier, aktor.Owner.Password)
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("login %s: status %d, seharusnya 303; body: %s",
				identifier, resp.StatusCode, support.BacaBody(t, resp))
		}
		if loc := resp.Header.Get("Location"); loc != "/dashboard" {
			t.Fatalf("login %s diarahkan ke %q, seharusnya /dashboard", identifier, loc)
		}
	}

	kasir := support.NewClient(t, s)
	resp := kasir.Login(aktor.Kasir.Username, aktor.Kasir.Password)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login kasir: status %d, seharusnya 303", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/kasir" {
		t.Fatalf("login kasir diarahkan ke %q, seharusnya /kasir", loc)
	}

	salah := support.NewClient(t, s)
	if resp := salah.Login(aktor.Owner.Username, "password-salah"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("password salah: status %d, seharusnya 401", resp.StatusCode)
	}
	if resp := salah.Login("tidak-ada", aktor.Owner.Password); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("username tidak ada: status %d, seharusnya 401", resp.StatusCode)
	}
}

func TestAkses_ApiSesuaiRole(t *testing.T) {
	s := support.NewServer(t)
	aktor := support.NewActors(t, s.DB)

	gudang := support.Masuk(t, s, aktor.Gudang.Username, aktor.Gudang.Password)
	for _, path := range []string{"/kasir/obat", "/laporan/laba"} {
		resp := gudang.Get(path)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("gudang GET %s: status %d, seharusnya 403", path, resp.StatusCode)
		}
	}

	kasir := support.Masuk(t, s, aktor.Kasir.Username, aktor.Kasir.Password)
	if resp := kasir.PostJSON("/retur/1/kelayakan", map[string]string{
		"status_kelayakan": "LAYAK_JUAL",
	}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("kasir menetapkan kelayakan: status %d, seharusnya 403", resp.StatusCode)
	}
	if resp := kasir.PostJSON("/data-master/obat", map[string]string{}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("kasir menambah obat: status %d, seharusnya 403", resp.StatusCode)
	}
	if resp := kasir.PostForm("/gudang/penerimaan", url.Values{}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("kasir mencatat penerimaan: status %d, seharusnya 403", resp.StatusCode)
	}

	owner := support.Masuk(t, s, aktor.Owner.Username, aktor.Owner.Password)
	if resp := owner.Get("/kasir/obat"); resp.StatusCode != http.StatusOK {
		t.Errorf("owner GET /kasir/obat: status %d, seharusnya 200", resp.StatusCode)
	}
	if resp := owner.Get("/laporan/laba"); resp.StatusCode != http.StatusOK {
		t.Errorf("owner GET /laporan/laba: status %d, seharusnya 200", resp.StatusCode)
	}
}
