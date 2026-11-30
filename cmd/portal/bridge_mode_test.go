package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBridgeOpenFrom(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "bridge-token-mode")
	if !bridgeOpenFrom(marker) {
		t.Fatal("without the marker file printing must be open")
	}
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if bridgeOpenFrom(marker) {
		t.Fatal("with the marker file printing must require a token")
	}
}
