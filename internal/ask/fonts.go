package ask

import (
	"embed"
	"encoding/base64"
	"strings"
)

// Schriften liegen hier und nur hier (OFL, Herkunft in
// internal/web/static/vendor/README.md). Die Website liefert sie unter
// /static/fonts/ aus; die Seite des Fragebogens bettet die Textschnitte
// als data:-Adressen ein, weil sie nichts nachladen darf.
//
//go:embed fonts/*.woff2 fonts/*.txt
var Fonts embed.FS

const fontsPlaceholder = "/*__ASK_FONTS__*/"

// pageFonts sind die @font-face-Regeln für page.html: Newsreader für
// Fragen, Inter für Bedienelemente.
var pageFonts = func() string {
	face := func(family, file, weight string) string {
		b, err := Fonts.ReadFile("fonts/" + file)
		if err != nil {
			panic(err)
		}
		return "@font-face { font-family: \"" + family + "\"; font-style: normal; font-display: swap; font-weight: " + weight +
			"; src: url(data:font/woff2;base64," + base64.StdEncoding.EncodeToString(b) + ") format(\"woff2\"); }\n"
	}
	var s strings.Builder
	s.WriteString(face("Newsreader", "newsreader-text.woff2", "200 800"))
	s.WriteString(face("Inter", "inter.woff2", "100 900"))
	return s.String()
}()
