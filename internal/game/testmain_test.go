package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/store"
)

// TestMain keeps every test away from the real state file in the developer's home directory.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sta-game-test-*")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv(store.EnvPath, filepath.Join(dir, store.FileName)); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
