package cli

import (
	"os"
	"testing"
)

// The tests don't write into the cache of the person who runs them.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "oopsdex-cache")
	if err != nil {
		panic(err)
	}
	os.Setenv("OOPSDEX_CACHE_DIR", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
