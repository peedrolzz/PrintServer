package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/printserver/printserver/pkg/config"
	"github.com/printserver/printserver/pkg/printprofile"
)

// cupsSync makes the CUPS queues match the printers in printers.json.
//
// All conversion happens on the Pi: the client only sends a PDF to the IPP
// queue. The queue's destination is the bridge, which stays the only writer to
// USB. Queues that do not start with "ps-" are never touched, so manual setup
// on the device is left alone.
func cupsSync() error {
	path := os.Getenv("PRINTBOX_PRINTERS")
	if path == "" {
		path = "/etc/printserver/printers.json"
	}
	cfg, err := config.LoadPrinters(path)
	if err != nil {
		return fmt.Errorf("read printers: %w", err)
	}

	existing, err := existingQueues()
	if err != nil {
		return err
	}

	want := map[string]config.Printer{}
	for _, p := range cfg.Printers {
		if p.Enabled {
			want[printprofile.QueueName(p.SerialNumber)] = p
		}
	}

	for q := range existing {
		if strings.HasPrefix(q, "ps-") {
			if _, ok := want[q]; !ok {
				if out, err := exec.Command("/usr/sbin/lpadmin", "-x", q).CombinedOutput(); err != nil {
					return fmt.Errorf("remove queue %s: %w: %s", q, err, strings.TrimSpace(string(out)))
				}
			}
		}
	}

	shared := discoveryOn(discoveryMarker())
	for i, q := range sortedKeys(want) {
		p := want[q]
		uri := deviceURI(p)
		ppd := printprofile.PPDPath(printprofile.EffectiveWith(p.Profile, p.Commands, p.Manufacturer, p.Model, p.USBID))
		if err := ensureQueue(q, friendlyName(i), shared, uri, ppd, existing[q], readDeviceURI(q), readQueuePPD(q)); err != nil {
			return err
		}
		if err := applyQueueMeta(q, friendlyName(i), shared); err != nil {
			return err
		}
	}

	// Let other machines on the network send jobs to the queue.
	return ensureRemoteAny()
}

// ensureRemoteAny enables network IPP only when it is not already on.
// "cupsctl --remote-any" rewrites cupsd.conf and restarts CUPS; doing that on
// every sync would kill a job that is being printed.
func ensureRemoteAny() error {
	if out, err := exec.Command("/usr/sbin/cupsctl").Output(); err == nil && remoteAnyEnabled(string(out)) {
		return nil
	}
	if out, err := exec.Command("/usr/sbin/cupsctl", "--remote-any").CombinedOutput(); err != nil {
		return fmt.Errorf("enable IPP: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// remoteAnyEnabled parses the output of "cupsctl" run without arguments.
func remoteAnyEnabled(out string) bool {
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "_remote_any=1" {
			return true
		}
	}
	return false
}

// setPrintProfile saves the profile chosen in the panel and applies the change
// to the queues. It runs as root through the helper because printers.json is
// owned by the Pi.
func setPrintProfile(serial, profile string) error {
	if !printprofile.Valid(profile) {
		return fmt.Errorf("invalid profile")
	}
	if serial == "" || len(serial) > 150 || strings.ContainsAny(serial, "/\\\r\n") {
		return fmt.Errorf("invalid serial")
	}
	path := os.Getenv("PRINTBOX_PRINTERS")
	if path == "" {
		path = "/etc/printserver/printers.json"
	}
	if err := writeProfile(path, serial, profile); err != nil {
		return err
	}
	return cupsSync()
}

func writeProfile(path, serial, profile string) error {
	cfg, err := config.LoadPrinters(path)
	if err != nil {
		return fmt.Errorf("read printers: %w", err)
	}
	found := false
	for i := range cfg.Printers {
		if cfg.Printers[i].SerialNumber == serial && cfg.Printers[i].Enabled {
			cfg.Printers[i].Profile = profile
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("printer not found")
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func deviceURI(p config.Printer) string {
	return fmt.Sprintf("socket://127.0.0.1:%d", p.TCPPort)
}

func existingQueues() (map[string]bool, error) {
	out, err := exec.Command("/usr/bin/lpstat", "-e").Output()
	if err != nil {
		return nil, fmt.Errorf("list queues: %w", err)
	}
	queues := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		q := strings.Fields(line)
		if len(q) > 0 {
			queues[q[0]] = true
		}
	}
	return queues, nil
}

func readDeviceURI(queue string) string {
	out, err := exec.Command("/usr/bin/lpstat", "-v", queue).Output()
	if err != nil {
		return ""
	}
	prefix := "device for " + queue + ": "
	for _, line := range strings.Split(string(out), "\n") {
		if s := strings.TrimSpace(line); strings.HasPrefix(s, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(s, prefix))
		}
	}
	return ""
}

func readQueuePPD(queue string) []byte {
	b, err := os.ReadFile("/etc/cups/ppd/" + queue + ".ppd")
	if err != nil {
		return nil
	}
	return b
}

func ensureQueue(queue, name string, shared bool, uri, ppd string, exists bool, currentURI string, currentPPD []byte) error {
	wantPPD, err := os.ReadFile(ppd)
	if err != nil {
		return fmt.Errorf("read PPD %s: %w", ppd, err)
	}
	if exists && currentURI == uri && bytes.Equal(currentPPD, wantPPD) {
		return nil
	}
	if exists {
		if out, err := exec.Command("/usr/sbin/lpadmin", "-x", queue).CombinedOutput(); err != nil {
			return fmt.Errorf("remove queue %s: %w: %s", queue, err, strings.TrimSpace(string(out)))
		}
	}
	// Name and sharing are set at creation: CUPS only reads the announced
	// name the first time the queue is published.
	args := []string{"-p", queue, "-E", "-v", uri, "-P", ppd, "-D", name,
		"-o", fmt.Sprintf("printer-is-shared=%t", shared), "-o", "media=A4"}
	if out, err := exec.Command("/usr/sbin/lpadmin", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("create queue %s: %w: %s", queue, err, strings.TrimSpace(string(out)))
	}
	for _, cmd := range [][]string{
		{"/usr/sbin/cupsenable", queue},
		{"/usr/sbin/cupsaccept", queue},
	} {
		if out, err := exec.Command(cmd[0], cmd[1]).CombinedOutput(); err != nil {
			return fmt.Errorf("%s %s: %w: %s", cmd[0], queue, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// discoveryMarker is the file the panel creates to turn discovery off.
func discoveryMarker() string {
	if m := os.Getenv("PRINTBOX_DISCOVERY_OFF"); m != "" {
		return m
	}
	return "/etc/printserver/discovery-off"
}

// discoveryOn returns false only when the operator turned off network
// visibility in the panel. Without the marker, the printer shows up on its
// own.
func discoveryOn(marker string) bool {
	_, err := os.Stat(marker)
	return err != nil
}

// friendlyName is the name shown in the network printer list. CUPS uses the
// queue description as the DNS-SD announcement name.
func friendlyName(index int) string {
	if index == 0 {
		return "PrintServer"
	}
	return fmt.Sprintf("PrintServer %d", index+1)
}

func sortedKeys(m map[string]config.Printer) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// applyQueueMeta sets the visible name and whether the queue is shared. It
// turns the network announcement on and off: CUPS only publishes shared
// queues, and it already publishes the full fields (URF/AirPrint, Mopria) that
// iPhone, Android, Mac, Windows and Linux expect. Idempotent and does not
// restart CUPS.
func applyQueueMeta(queue, name string, shared bool) error {
	args := []string{"-p", queue, "-D", name, "-o", fmt.Sprintf("printer-is-shared=%t", shared)}
	if out, err := exec.Command("/usr/sbin/lpadmin", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("update queue %s: %w: %s", queue, err, strings.TrimSpace(string(out)))
	}
	return nil
}
