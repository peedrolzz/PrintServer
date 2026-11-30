// Package printprofile escolhe o filtro usado pelo CUPS para cada impressora.
//
// A meta é atender a maioria das impressoras sem instalar nada na máquina de
// quem imprime. O PDF é convertido na própria Pi; o perfil só diz qual
// linguagem a impressora entende. Se a escolha automática errar, o operador
// troca o perfil no painel, sem mexer no computador que envia o trabalho.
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
	{PCL, "PCL 5 (padrão)"},
	{PCLXL, "PCL XL (rápido, pode falhar com imagens)"},
	{PostScript, "PostScript"},
	{Epson, "ESC/P (Epson)"},
	{GDI, "GDI (Samsung)"},
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Options devolve a lista ordenada para o seletor do painel.
func Options() []Option {
	out := make([]Option, len(options))
	copy(out, options)
	return out
}

// Valid diz se o perfil é um dos que o pacote sabe instalar.
func Valid(name string) bool {
	for _, o := range options {
		if o.Name == name {
			return true
		}
	}
	return false
}

// Choose faz a escolha inicial só com o que o udev sabe (fabricante, modelo e
// ID USB). É a reserva para impressoras que não informam o conjunto de
// comandos. Na dúvida, PCL atende a maioria dos laserjets, incluindo Ricoh,
// HP, Kyocera, Lexmark, Brother e Canon.
func Choose(manufacturer, model, usbID string) string {
	return ChooseWith("", manufacturer, model, usbID)
}

// ChooseWith prefere o que a própria impressora declara no ID IEEE 1284
// (campo CMD, por exemplo "PDL,PCL,PJL"). Só quando esse campo não ajuda é
// que o fabricante entra como palpite.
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

// fromCommands traduz a lista CMD do ID IEEE 1284 em um perfil. Devolve vazio
// quando não reconhece nada, para o chamador usar o palpite por fabricante.
//
// PCL 5 é o padrão para tudo que declara PCL: o Ghostscript (ljet4) o gera
// comprimido e em 1 bit, e ele imprime texto, vetor e imagem em qualquer
// impressora PCL. PCL XL só é escolhido quando é a única variante de PCL que a
// impressora declara. Ele é mais rápido, mas o pxlmono do Ghostscript manda
// imagens em 8 bits, e uma Ricoh SP 310 descarta sem aviso a página inteira.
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

// Effective devolve o perfil salvo quando ele é válido. Config antigas sem
// perfil caem na escolha automática.
func Effective(saved, manufacturer, model, usbID string) string {
	return EffectiveWith(saved, "", manufacturer, model, usbID)
}

// EffectiveWith é Effective usando também o conjunto de comandos da impressora.
func EffectiveWith(saved, commands, manufacturer, model, usbID string) string {
	if Valid(saved) {
		return saved
	}
	return ChooseWith(commands, manufacturer, model, usbID)
}

// QueueName gera o nome da fila CUPS a partir do serial. O nome é estável e
// seguro para lpadmin, avahi e URL IPP.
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

// PPDPath aponta para o arquivo instalado junto com o pacote.
func PPDPath(profile string) string {
	return "/usr/share/ppd/printserver/PrintServer-" + strings.ToUpper(profile) + ".ppd"
}
