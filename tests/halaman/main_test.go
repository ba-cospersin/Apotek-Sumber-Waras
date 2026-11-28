package halaman

import (
	"os"
	"testing"

	"github.com/ba-cospersin/Apotek-Sumber-Waras/tests/support"
)

func TestMain(m *testing.M) {
	support.ChdirRoot()
	os.Exit(m.Run())
}
