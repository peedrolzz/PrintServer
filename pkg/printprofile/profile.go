// Package printprofile picks the filter CUPS uses for each printer.
//
// The goal is to serve most printers without installing anything on the
// sender's machine. The PDF is converted on the Pi; the profile only says
// which language the printer understands. If the automatic choice is wrong,
// the operator changes the profile in the panel, without touching the
// computer that sends the job.
package printprofile

import (
	"regexp"
	"strings"
)

const (
	PCL        = "pcl"
	PCLXL      = "pclxl"
	PostScript = "postscript"
	Epson      = "epson"
	GDI        = "gdi"
)

type Option struct {
	Name  string
	Label string
}

var options = []Option{
	{PCL, "PCL 5 (default)"},
	{PCLXL, "PCL XL (faster, may fail with images)"},
	{PostScript, "PostScript"},
	{Epson, "ESC/P (Epson)"},
	{GDI, "GDI (Samsung)"},
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Options returns the ordered list for the panel's selector.
func Options() []Option {
	out := make([]Option, len(options))
	copy(out, options)
	return out
}

// Valid reports whether the profile is one the package can install.
func Valid(name string) bool {
	for _, o := range options {
		if o.Name == name {
			return true
		}
	}
	return false
}

// Choose makes the initial pick using only what udev knows (manufacturer,
// model and USB ID). It is the fallback for printers that do not report their
// command set. When unsure, PCL works for most laser printers, including
// Ricoh, HP, Kyocera, Lexmark, Brother and Canon.
func Choose(manufacturer, model, usbID string) string {
	return ChooseWith("", manufacturer, model, usbID)
}

// ChooseWith prefers what the printer itself declares in its IEEE 1284 ID
// (the CMD field, for example "PDL,PCL,PJL"). The manufacturer is only a
// guess when that field does not help.
func ChooseWith(commands, manufacturer, model, usbID string) string {
	if p := fromCommands(commands); p != "" {
		return p
	}
	id := strings.ToUpper(manufacturer + " " + model + " " + usbID)

	switch {
	case strings.Contains(id, "EPSON") || strings.HasPrefix(id, "04B8:"):
		return Epson
	case strings.Contains(id, "SAMSUNG") || strings.HasPrefix(id, "04E8:"):
		return GDI
	case strings.Contains(id, "POSTSCRIPT") || strings.Contains(id, "PSPRINTER"):
		return PostScript
	case strings.Contains(id, "PCLXL") || strings.Contains(id, "PCL 6"):
		return PCLXL
	default:
		return PCL
	}
}

// fromCommands translates the CMD list of the IEEE 1284 ID into a profile. It
// returns empty when nothing is recognized, so the caller can fall back to the
// manufacturer guess.
//
// PCL 5 is the default for anything that declares PCL: Ghostscript (ljet4)
// generates it compressed and at 1 bit, and it prints text, vectors and images
// on any PCL printer. PCL XL is only chosen when it is the only PCL variant
// the printer declares. It is faster, but Ghostscript's pxlmono sends 8-bit
// images, and a Ricoh SP 310 silently discards the whole page.
func fromCommands(commands string) string {
	var xl, pcl5, ps, epson, gdi bool
	for _, tok := range strings.FieldsFunc(strings.ToUpper(commands), func(r rune) bool {
		return r == ',' || r == ';'
	}) {
		tok = strings.TrimSpace(tok)
		switch {
		case strings.Contains(tok, "PCLXL") || strings.Contains(tok, "PCL6") ||
			strings.Contains(tok, "PCL 6") || strings.Contains(tok, "PXL"):
			xl = true
		case strings.HasPrefix(tok, "PCL"):
			pcl5 = true
		case strings.Contains(tok, "POSTSCRIPT") || tok == "PS" || tok == "PS2" || tok == "PS3":
			ps = true
		case strings.HasPrefix(tok, "ESCPR") || strings.HasPrefix(tok, "ESCP") || strings.HasPrefix(tok, "ESC/P"):
			epson = true
		case tok == "GDI" || strings.HasPrefix(tok, "SPL") || strings.HasPrefix(tok, "QPDL"):
			gdi = true
		}
	}
	switch {
	case pcl5:
		return PCL
	case xl:
		return PCLXL
	case ps:
		return PostScript
	case epson:
		return Epson
	case gdi:
		return GDI
	}
	return ""
}

// Effective returns the saved profile when it is valid. Old configs without a
// profile fall back to the automatic choice.
func Effective(saved, manufacturer, model, usbID string) string {
	return EffectiveWith(saved, "", manufacturer, model, usbID)
}

// EffectiveWith is Effective that also uses the printer's command set.
func EffectiveWith(saved, commands, manufacturer, model, usbID string) string {
	if Valid(saved) {
		return saved
	}
	return ChooseWith(commands, manufacturer, model, usbID)
}

// QueueName builds the CUPS queue name from the serial. The name is stable and
// safe for lpadmin, avahi and IPP URLs.
func QueueName(serial string) string {
	s := strings.ToLower(serial)
	s = strings.Map(func(r rune) rune {
		switch r {
		case 'à', 'á', 'â', 'ã', 'ä', 'å':
			return 'a'
		case 'è', 'é', 'ê', 'ë':
			return 'e'
		case 'ì', 'í', 'î', 'ï':
			return 'i'
		case 'ò', 'ó', 'ô', 'õ', 'ö':
			return 'o'
		case 'ù', 'ú', 'û', 'ü':
			return 'u'
		case 'ç':
			return 'c'
		case 'ñ':
			return 'n'
		}
		return r
	}, s)
	s = nonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "printserver"
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return "ps-" + s
}

// PPDPath points to the file installed with the package.
func PPDPath(profile string) string {
	return "/usr/share/ppd/printserver/PrintServer-" + strings.ToUpper(profile) + ".ppd"
}
