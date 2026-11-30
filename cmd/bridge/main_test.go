package main

import (
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/printserver/printserver/pkg/auth"
	"github.com/printserver/printserver/pkg/bridgeack"
	"github.com/printserver/printserver/pkg/config"
	"github.com/printserver/printserver/pkg/printer"
)

func TestBridgeTokenModeFrom(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "bridge-token-mode")
	if bridgeTokenModeFrom(marker) {
		t.Fatal("without the marker the bridge must accept any client")
	}
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !bridgeTokenModeFrom(marker) {
		t.Fatal("with the marker the bridge must require the token")
	}
}

// A plain client just opens port 9100 and writes the job. This test follows
// exactly that path, with no handshake, down to the USB file.
func TestHandleOpenModeForwardsJob(t *testing.T) {
	devPath := filepath.Join(t.TempDir(), "lp0")
	if err := os.WriteFile(devPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	p := config.Printer{
		Name:         "Test printer",
		SerialNumber: "SN1",
		TCPPort:      9100,
		Enabled:      true,
	}
	dev := printer.New(devPath, 1)
	slots := make(chan struct{}, 1)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	limiter := auth.NewLimiter(time.Minute, maxPerIPPerMin)

	served := make(chan struct{})
	go func() {
		defer close(served)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		handle(log, conn, dev, slots, p, nil, false, limiter)
	}()

	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	job := []byte("\x1bE*** Test receipt ***\nTotal: 10,00\n\n\x0c\x1bE")
	if _, err := client.Write(job); err != nil {
		t.Fatal(err)
	}
	if err := client.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}

	_ = client.SetReadDeadline(time.Now().Add(5 * time.Second))
	var ack [1]byte
	if _, err := io.ReadFull(client, ack[:]); err != nil {
		t.Fatalf("no acknowledgement from the bridge: %v", err)
	}
	if ack[0] != bridgeack.OK {
		t.Fatalf("ack = %d, want %d", ack[0], bridgeack.OK)
	}

	select {
	case <-served:
	case <-time.After(5 * time.Second):
		t.Fatal("handle did not finish")
	}

	got, err := os.ReadFile(devPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(job) {
		t.Fatalf("USB bytes = %q, want %q", got, job)
	}
}

func TestMaxPerIPPerMinFromEnv(t *testing.T) {
	t.Setenv("PRINTBRIDGE_MAX_PER_MIN", "120")
	if got := maxPerIPPerMinFromEnv(); got != 120 {
		t.Fatalf("limit = %d, want 120", got)
	}

	t.Setenv("PRINTBRIDGE_MAX_PER_MIN", "999999")
	if got := maxPerIPPerMinFromEnv(); got != maxPerIPPerMinCap {
		t.Fatalf("limit was not capped: %d", got)
	}

	t.Setenv("PRINTBRIDGE_MAX_PER_MIN", "invalid")
	if got := maxPerIPPerMinFromEnv(); got != maxPerIPPerMin {
		t.Fatalf("invalid value should use the default, got %d", got)
	}
}

func TestMaxJobFromEnv(t *testing.T) {
	t.Setenv("PRINTBRIDGE_MAX_JOB", "1048576")
	if got := maxJobFromEnv(); got != 1048576 {
		t.Fatalf("limit = %d, want 1048576", got)
	}

	t.Setenv("PRINTBRIDGE_MAX_JOB", "9999999999")
	if got := maxJobFromEnv(); got != maxJobCap {
		t.Fatalf("limit was not capped: %d", got)
	}

	t.Setenv("PRINTBRIDGE_MAX_JOB", "invalid")
	if got := maxJobFromEnv(); got != maxJob {
		t.Fatalf("invalid value should use the default, got %d", got)
	}
}

func TestIsLoopbackAddr(t *testing.T) {
	if !isLoopbackAddr(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 9100}) {
		t.Fatal("127.0.0.1 must be loopback")
	}
	if isLoopbackAddr(&net.TCPAddr{IP: net.ParseIP("172.16.113.81"), Port: 9100}) {
		t.Fatal("a network IP must not be loopback")
	}
}
