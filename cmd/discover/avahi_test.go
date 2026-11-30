package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveLegacyAvahi(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, avahiFile)
	if err := os.WriteFile(path, []byte("<service-group/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeLegacyAvahi(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("old file should have been removed: %v", err)
	}
	// A missing file is not an error: this runs on every discover execution.
	if err := removeLegacyAvahi(dir); err != nil {
		t.Fatalf("repeated removal must not fail: %v", err)
	}
}

func TestParseCommands(t *testing.T) {
	cases := map[string]string{
		"MFG:RICOH;CMD:PDL,PCL,PJL;MODEL:SP 310SFNw;FW:v1.10;SN:RHAE7BAA;": "PDL,PCL,PJL",
		"MFG:HP;COMMAND SET:PJL,PCL,POSTSCRIPT;MDL:LaserJet;":              "PJL,PCL,POSTSCRIPT",
		"MFG:X;MDL:Y;":   "",
		"":               "",
		"cmd:pcl;mdl:z;": "pcl",
	}
	for in, want := range cases {
		if got := parseCommands(in); got != want {
			t.Errorf("parseCommands(%q) = %q, want %q", in, got, want)
		}
	}
}
