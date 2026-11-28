// Package support berisi helper bersama untuk tes black-box dan tes sistem.
// Paket ini bukan bagian dari kode aplikasi; hanya dipakai oleh folder tests/.
package support

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/app"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/config"
	"github.com/ba-cospersin/Apotek-Sumber-Waras/internal/database"
)

const LayoutTanggal = "2006-01-02"

// uniqueSuffix menggabungkan waktu dan byte acak agar unik antar-paket
// yang berjalan paralel.
func uniqueSuffix() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%d%s", time.Now().UnixNano(), hex.EncodeToString(b))
}

var (
	chdirOnce sync.Once
	rootDir   string
)

// ChdirRoot memindahkan working directory ke akar proyek agar template dan
// aset web dapat dimuat seperti saat server dijalankan.
func ChdirRoot() {
	chdirOnce.Do(func() {
		_, sourceFile, _, ok := runtime.Caller(0)
		if !ok {
			panic("tidak dapat menentukan lokasi berkas support")
		}
		rootDir = filepath.Dir(filepath.Dir(filepath.Dir(sourceFile)))
		if err := os.Chdir(rootDir); err != nil {
			panic("gagal pindah ke akar proyek: " + err.Error())
		}
	})
}

// OpenDB membuka database uji. Tes dilewati jika ASW_INTEGRASI bukan 1
// (ASW = Apotek Sumber Waras) atau nama database tidak berakhiran _test.
func OpenDB(t *testing.T) *sql.DB {
	t.Helper()

	if os.Getenv("ASW_INTEGRASI") != "1" {
		t.Skip("tes database dilewati (set ASW_INTEGRASI=1; ASW = Apotek Sumber Waras, dan DB_NAME berakhiran _test)")
	}

	ChdirRoot()
	_ = godotenv.Load(filepath.Join(rootDir, ".env"))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("gagal membaca konfigurasi: %v", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatalf("DB_NAME %q harus berakhiran _test supaya data asli aman", cfg.DBName)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("gagal terhubung ke database uji: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// Server adalah aplikasi lengkap yang berjalan di HTTP test server.
type Server struct {
	DB   *sql.DB
	HTTP *httptest.Server
}

func NewServer(t *testing.T) *Server {
	t.Helper()

	db := OpenDB(t)
	application, err := app.New(db)
	if err != nil {
		t.Fatalf("app.New() error = %v", err)
	}

	server := httptest.NewServer(application.Handler)
	t.Cleanup(server.Close)
	return &Server{DB: db, HTTP: server}
}

// Client adalah klien HTTP dengan cookie jar untuk satu sesi login.
type Client struct {
	t      *testing.T
	base   string
	client *http.Client
}

func NewClient(t *testing.T, s *Server) *Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New() error = %v", err)
	}

	return &Client{
		t:    t,
		base: s.HTTP.URL,
		client: &http.Client{
			Jar: jar,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) do(req *http.Request) *http.Response {
	c.t.Helper()

	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s gagal: %v", req.Method, req.URL.Path, err)
	}
	c.t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func (c *Client) Get(path string) *http.Response {
	c.t.Helper()

	req, err := http.NewRequest(http.MethodGet, c.base+path, nil)
	if err != nil {
		c.t.Fatalf("buat request GET %s: %v", path, err)
	}
	return c.do(req)
}

func (c *Client) PostForm(path string, values url.Values) *http.Response {
	c.t.Helper()

	req, err := http.NewRequest(http.MethodPost, c.base+path, strings.NewReader(values.Encode()))
	if err != nil {
		c.t.Fatalf("buat request POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(req)
}

func (c *Client) PostJSON(path string, body any) *http.Response {
	c.t.Helper()

	data, err := json.Marshal(body)
	if err != nil {
		c.t.Fatalf("encode JSON %s: %v", path, err)
	}

	req, err := http.NewRequest(http.MethodPost, c.base+path, bytes.NewReader(data))
	if err != nil {
		c.t.Fatalf("buat request POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *Client) Login(identifier, password string) *http.Response {
	c.t.Helper()
	return c.PostForm("/login", url.Values{
		"identifier": {identifier},
		"password":   {password},
	})
}

// Masuk login dan memastikan server mengalihkan ke halaman utama.
func Masuk(t *testing.T, s *Server, identifier, password string) *Client {
	t.Helper()

	c := NewClient(t, s)
	resp := c.Login(identifier, password)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login %s: status %d, seharusnya 303; body: %s",
			identifier, resp.StatusCode, BacaBody(t, resp))
	}
	return c
}

func BacaBody(t *testing.T, resp *http.Response) string {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("baca body respons: %v", err)
	}
	return string(body)
}

func BacaJSON(t *testing.T, resp *http.Response, out any) {
	t.Helper()

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("decode JSON (status %d): %v", resp.StatusCode, err)
	}
}

func HarusStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()

	if resp.StatusCode != want {
		t.Fatalf("%s %s: status %d, seharusnya %d; body: %s",
			resp.Request.Method, resp.Request.URL.Path,
			resp.StatusCode, want, BacaBody(t, resp))
	}
}

func TglKadaluarsa(bulan, hari int) string {
	return time.Now().AddDate(0, bulan, hari).Format(LayoutTanggal)
}

func Sisip(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()

	res, err := db.Exec(query, args...)
	if err != nil {
		t.Fatalf("gagal menyiapkan data uji: %v\nquery: %s", err, query)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func Hitung(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()

	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("query hitung gagal: %v\nquery: %s", err, query)
	}
	return n
}

// Credential adalah akun uji dengan role tertentu.
type Credential struct {
	Username string
	Email    string
	Password string
}

// Actors membuat tiga akun unik (Owner, Kasir, Gudang) supaya tes antar-paket
// tidak saling menghapus session akun demo.
type Actors struct {
	Owner  Credential
	Kasir  Credential
	Gudang Credential
}

func NewActors(t *testing.T, db *sql.DB) *Actors {
	t.Helper()

	password := "Apotek123!"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password uji: %v", err)
	}

	suffix := uniqueSuffix()
	ids := make([]int64, 0, 3)

	buat := func(label, nama, role string) Credential {
		username := label + suffix
		email := username + "@example.test"
		id := Sisip(t, db,
			`INSERT INTO users (nama, username, email, password_hash, role)
			 VALUES (?, ?, ?, ?, ?)`,
			nama, username, email, string(hash), role)
		ids = append(ids, id)
		return Credential{Username: username, Email: email, Password: password}
	}

	actors := &Actors{
		Owner:  buat("owner", "Owner Uji "+suffix, "OWNER"),
		Kasir:  buat("kasir", "Kasir Uji "+suffix, "KASIR"),
		Gudang: buat("gudang", "Gudang Uji "+suffix, "GUDANG"),
	}

	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = db.Exec(`DELETE FROM sessions WHERE user_id = ?`, id)
			_, _ = db.Exec(`DELETE FROM users WHERE id = ?`, id)
		}
	})
	return actors
}

// Fixture adalah satu obat uji beserta PBF, faktur, batch, dan satuannya.
type Fixture struct {
	DB         *sql.DB
	Suffix     string
	Kode       string
	SupplierID int64
	PurchaseID int64
	MedicineID int64
	UnitTablet int64
	UnitStrip  int64
}

func NewFixture(t *testing.T, db *sql.DB) *Fixture {
	t.Helper()

	f := &Fixture{DB: db, Suffix: uniqueSuffix()}
	f.Kode = "UJI" + f.Suffix

	var userID int64
	err := db.QueryRow(
		`SELECT id FROM users WHERE username = 'gudang' AND is_active = 1 LIMIT 1`,
	).Scan(&userID)
	if err != nil {
		t.Fatalf("akun GUDANG tidak ditemukan (jalankan migrate dan seed): %v", err)
	}

	f.SupplierID = Sisip(t, db, `INSERT INTO suppliers (nama_pbf) VALUES (?)`, "PBF Uji "+f.Suffix)
	f.PurchaseID = Sisip(t, db,
		`INSERT INTO purchases (supplier_id, user_id, no_faktur, tgl_faktur, total)
		 VALUES (?, ?, ?, CURDATE(), 0)`,
		f.SupplierID, userID, "FKT-UJI-"+f.Suffix)
	f.MedicineID = Sisip(t, db,
		`INSERT INTO medicines (kode, nama, satuan_dasar, stok_minimum)
		 VALUES (?, ?, 'tablet', 0)`,
		f.Kode, "Obat Uji "+f.Suffix)
	f.UnitTablet = Sisip(t, db,
		`INSERT INTO medicine_units (medicine_id, nama_satuan, isi_per_satuan_dasar, harga_jual)
		 VALUES (?, 'tablet', 1, 1000)`, f.MedicineID)
	f.UnitStrip = Sisip(t, db,
		`INSERT INTO medicine_units (medicine_id, nama_satuan, isi_per_satuan_dasar, harga_jual)
		 VALUES (?, 'strip', 10, 9000)`, f.MedicineID)

	t.Cleanup(func() { f.cleanup(t) })
	return f
}

func (f *Fixture) TambahBatch(
	t *testing.T, label, kedaluwarsa, status string,
	qty, hargaBeli float64,
) (batchID, receiptID int64) {
	t.Helper()

	batchID = Sisip(t, f.DB,
		`INSERT INTO batches (medicine_id, no_batch, tgl_kadaluarsa, status_batch)
		 VALUES (?, ?, ?, ?)`,
		f.MedicineID, "B-"+label+"-"+f.Suffix, kedaluwarsa, status)
	receiptID = Sisip(t, f.DB,
		`INSERT INTO batch_receipts
		    (batch_id, purchase_id, qty_diterima, qty_sisa, harga_beli_per_dasar, tanggal_terima)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		batchID, f.PurchaseID, qty, qty, hargaBeli, time.Now().AddDate(0, 0, -1))
	return batchID, receiptID
}

func (f *Fixture) QtyReceipt(t *testing.T, receiptID int64) float64 {
	t.Helper()

	var qty float64
	if err := f.DB.QueryRow(
		`SELECT qty_sisa FROM batch_receipts WHERE id = ?`, receiptID,
	).Scan(&qty); err != nil {
		t.Fatalf("baca qty_sisa receipt %d: %v", receiptID, err)
	}
	return qty
}

func (f *Fixture) QtyBatch(t *testing.T, batchID int64) float64 {
	t.Helper()

	var qty float64
	if err := f.DB.QueryRow(
		`SELECT COALESCE(SUM(qty_sisa), 0) FROM batch_receipts WHERE batch_id = ?`, batchID,
	).Scan(&qty); err != nil {
		t.Fatalf("baca total stok batch %d: %v", batchID, err)
	}
	return qty
}

func (f *Fixture) cleanup(t *testing.T) {
	var saleIDs []int64
	rows, err := f.DB.Query(
		`SELECT DISTINCT si.sale_id
		   FROM sale_items si
		   JOIN medicine_units u ON u.id = si.unit_id
		  WHERE u.medicine_id = ?`, f.MedicineID)
	if err == nil {
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				saleIDs = append(saleIDs, id)
			}
		}
		rows.Close()
	}

	hapus := func(query string, args ...any) {
		if _, err := f.DB.Exec(query, args...); err != nil {
			t.Logf("cleanup fixture: %v (query: %s)", err, query)
		}
	}

	hapus(`DELETE rt FROM returns rt
	         JOIN sale_item_batches sib ON sib.id = rt.sale_item_batch_id
	         JOIN batch_receipts br ON br.id = sib.batch_receipt_id
	         JOIN batches b ON b.id = br.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE bd FROM batch_disposals bd
	         JOIN batch_receipts br ON br.id = bd.batch_receipt_id
	         JOIN batches b ON b.id = br.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE sod FROM stock_opname_details sod
	         JOIN batch_receipts br ON br.id = sod.batch_receipt_id
	         JOIN batches b ON b.id = br.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE so FROM stock_opnames so
	         JOIN batches b ON b.id = so.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE sib FROM sale_item_batches sib
	         JOIN batch_receipts br ON br.id = sib.batch_receipt_id
	         JOIN batches b ON b.id = br.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE si FROM sale_items si
	         JOIN medicine_units u ON u.id = si.unit_id
	        WHERE u.medicine_id = ?`, f.MedicineID)
	for _, id := range saleIDs {
		hapus(`DELETE FROM sales WHERE id = ?`, id)
	}
	hapus(`DELETE br FROM batch_receipts br
	         JOIN batches b ON b.id = br.batch_id
	        WHERE b.medicine_id = ?`, f.MedicineID)
	hapus(`DELETE FROM batches WHERE medicine_id = ?`, f.MedicineID)
	hapus(`DELETE FROM purchases WHERE supplier_id = ? OR id = ?`, f.SupplierID, f.PurchaseID)
	hapus(`DELETE FROM medicine_units WHERE medicine_id = ?`, f.MedicineID)
	hapus(`DELETE FROM medicines WHERE id = ?`, f.MedicineID)
	hapus(`DELETE FROM suppliers WHERE id = ?`, f.SupplierID)
}
