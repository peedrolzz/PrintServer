package printprofile

import "testing"

func TestChoose(t *testing.T) {
	cases := []struct {
		manufacturer, model, usbID, want string
	}{
		{"RICOH", "SP 310", "05ca:0442", PCL},
		{"HP", "LaserJet Pro", "03f0:1234", PCL},
		{"EPSON", "LX-350", "04b8:0001", Epson},
		{"Samsung", "ML-2160", "04e8:1234", GDI},
		{"Generic", "PostScript Printer", "", PostScript},
		{"Kyocera", "FS-1040", "0482:1234", PCL},
	}
	for _, c := range cases {
		if got := Choose(c.manufacturer, c.model, c.usbID); got != c.want {
			t.Errorf("Choose(%q,%q,%q) = %q, want %q", c.manufacturer, c.model, c.usbID, got, c.want)
		}
	}
}

func TestEffective(t *testing.T) {
	if got := Effective("", "EPSON", "LX", "04b8:1"); got != Epson {
		t.Fatalf("empty profile must use detection: %q", got)
	}
	if got := Effective(PostScript, "EPSON", "LX", "04b8:1"); got != PostScript {
		t.Fatalf("saved profile must be honored: %q", got)
	}
	if got := Effective("made-up", "RICOH", "SP", ""); got != PCL {
		t.Fatalf("invalid profile must fall back to the default: %q", got)
	}
}

func TestValid(t *testing.T) {
	for _, o := range Options() {
		if !Valid(o.Name) {
			t.Errorf("option %q is not valid", o.Name)
		}
	}
	if Valid("") || Valid("anything") {
		t.Fatal("unknown profile must not be accepted")
	}
}

func TestQueueName(t *testing.T) {
	cases := map[string]string{
		"RHAE7BAA":  "ps-rhae7baa",
		"Série/001": "ps-serie-001",
		"!!!":       "printserver",
		"ABCDEFGHIJABCDEFGHIJABCDEFGHIJABCDEFGHIJABCDEFGHIJABCDEFGHIJ": "ps-" + "abcdefghijabcdefghijabcdefghijabcdefghijabcdefgh",
	}
	for in, want := range cases {
		if got := QueueName(in); got != want {
			t.Errorf("QueueName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPPDPath(t *testing.T) {
	if got := PPDPath(PCL); got != "/usr/share/ppd/printserver/PrintServer-PCL.ppd" {
		t.Fatalf("unexpected path: %q", got)
	}
}

func TestChooseWithCommands(t *testing.T) {
	cases := []struct {
		name, cmd, manufacturer, want string
	}{
		{"Ricoh declares only PCL", "PDL,PCL,PJL", "RICOH", PCL},
		{"explicit PCL 5", "PJL,PCL5E", "Generic", PCL},
		{"PCL 5 e PCL XL", "PJL,PCL5E,PCLXL", "Generic", PCL},
		{"HP LaserJet", "PJL,PCL,PCLXL,POSTSCRIPT", "HP", PCL},
		{"only PCL XL declared", "PJL,PCLXL", "Generic", PCLXL},
		{"PCL6 in the name", "PCL6", "Generic", PCLXL},
		{"only PostScript", "POSTSCRIPT", "Generic", PostScript},
		{"PS3", "PJL,PS3", "Generic", PostScript},
		{"Epson ESC/P-R", "ESCPR1", "EPSON", Epson},
		{"Samsung that speaks PCL", "PJL,PCL", "SAMSUNG", PCL},
		{"Samsung SPL", "SPL", "SAMSUNG", GDI},
		{"GDI", "GDI", "Brother", GDI},
		{"semicolon separator", "PJL;PCL", "Generic", PCL},
		{"lowercase", "pjl,pcl", "Generic", PCL},
		{"empty uses manufacturer", "", "EPSON", Epson},
		{"unknown uses manufacturer", "FOO,BAR", "EPSON", Epson},
	}
	for _, c := range cases {
		if got := ChooseWith(c.cmd, c.manufacturer, "", ""); got != c.want {
			t.Errorf("%s: ChooseWith(%q,%q) = %q, want %q", c.name, c.cmd, c.manufacturer, got, c.want)
		}
	}
}

func TestEffectiveWithHonorsSavedProfile(t *testing.T) {
	if got := EffectiveWith(Epson, "PCL", "RICOH", "", ""); got != Epson {
		t.Fatalf("operator-chosen profile must beat detection: %q", got)
	}
	if got := EffectiveWith("", "PCL", "EPSON", "", ""); got != PCL {
		t.Fatalf("what the printer declares must beat the manufacturer: %q", got)
	}
}
