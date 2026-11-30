package main

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/printserver/printserver/pkg/logger"
)

func TestReadBridgeToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bridge-token")
	if err := os.WriteFile(path, []byte("abc123def456\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &app{bridgeTokPath: path, log: logger.Default()}
	if got := a.readBridgeToken(); got != "abc123def456" {
		t.Fatalf("token read = %q, want %q", got, "abc123def456")
	}

	a.bridgeTokPath = filepath.Join(t.TempDir(), "missing")
	if got := a.readBridgeToken(); got != "" {
		t.Fatalf("missing token = %q, want empty", got)
	}
}

func TestBridgePageShowsToken(t *testing.T) {
	tmpl, err := template.ParseFS(tplFS, "templates/base.html", "templates/bridge.html")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	data := pageData{CSRF: "c", BridgeOpen: true, BridgeToken: "abc123def456"}
	if err := tmpl.ExecuteTemplate(&out, "content", data); err != nil {
		t.Fatal(err)
	}
	body := out.String()
	for _, want := range []string{"abc123def456", "readonly", "Copy", "Only senders with the token can print"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q on the Printing page", want)
		}
	}
}
