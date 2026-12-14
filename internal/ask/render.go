package ask

import (
	"bytes"
	"compress/flate"
	_ "embed"
	"encoding/base64"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
)

//go:embed page.html
var page []byte

const modePlaceholder = "__ASK_MODE__"

// Modi der Seite (ADR-0001): app läuft als MCP App im Chat, link als
// statische Seite mit dem Fragebogen im Fragment der Adresse.
const (
	ModeApp  = "app"
	ModeLink = "link"
)

// Page liefert die Seite für einen Modus. Sie ist für alle Fragebögen
// gleich; den Fragebogen bekommt sie vom Client (app) oder aus dem
// Fragment (link), nie vom Server.
func Page(mode string) ([]byte, error) {
	if mode != ModeApp && mode != ModeLink {
		return nil, fmt.Errorf("unbekannter Modus %q", mode)
	}
	if n := bytes.Count(page, []byte(modePlaceholder)); n != 1 {
		return nil, fmt.Errorf("Seite enthält den Platzhalter %s %d-mal statt einmal", modePlaceholder, n)
	}
	if n := bytes.Count(page, []byte(fontsPlaceholder)); n != 1 {
		return nil, fmt.Errorf("Seite enthält den Platzhalter %s %d-mal statt einmal", fontsPlaceholder, n)
	}
	p := bytes.Replace(page, []byte(modePlaceholder), []byte(mode), 1)
	return bytes.Replace(p, []byte(fontsPlaceholder), []byte(pageFonts), 1), nil
}

// Raw ist der geprüfte Fragebogen als kompaktes JSON.
func (f *Form) Raw() []byte { return f.raw }

// Checksum ist die Prüfsumme des Fragebogens (CRC-32 über das kompakte
// JSON, 8 Hex-Zeichen); die Seite zeigt sie im Antwortblock.
func (f *Form) Checksum() string { return fmt.Sprintf("%08x", crc32.ChecksumIEEE(f.raw)) }

// Fragment ist der Teil der Adresse nach „#“ für Weg D:
// v1.<Fragebogen, deflate (raw) + base64url>.<Prüfsumme>. Der Browser
// schickt das Fragment nie an den Server.
func (f *Form) Fragment() (string, error) {
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(f.raw); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return "v1." + base64.RawURLEncoding.EncodeToString(b.Bytes()) + "." + f.Checksum(), nil
}

// ParseFragment kehrt Fragment um und prüft die Prüfsumme; für Tests und
// Werkzeuge, die einen Link wieder lesen.
func ParseFragment(frag string) ([]byte, error) {
	frag = strings.TrimPrefix(frag, "#")
	parts := strings.Split(frag, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return nil, fmt.Errorf("erwartet v1.<daten>.<prüfsumme>")
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("daten: %v", err)
	}
	raw, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(data)), MaxQuestionnaire+1))
	if err != nil {
		return nil, fmt.Errorf("daten: %v", err)
	}
	if len(raw) > MaxQuestionnaire {
		return nil, fmt.Errorf("daten: größer als %d Byte", MaxQuestionnaire)
	}
	if got := fmt.Sprintf("%08x", crc32.ChecksumIEEE(raw)); got != strings.ToLower(parts[2]) {
		return nil, fmt.Errorf("prüfsumme passt nicht (%s statt %s)", got, parts[2])
	}
	return raw, nil
}

// MaxQuestionnaire begrenzt die Größe eines Fragebogens (256 KB).
const MaxQuestionnaire = 256 << 10
