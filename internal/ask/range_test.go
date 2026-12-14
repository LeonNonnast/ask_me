package ask

import (
	"encoding/json"
	"strings"
	"testing"
)

func rangeForm(t *testing.T, extra map[string]any) []byte {
	t.Helper()
	qq := map[string]any{"id": "r", "kind": "range", "label": "Budget?", "min": 0, "max": 300, "step": 10, "unit": "€",
		"context": map[string]any{"why": "weil"}}
	for k, v := range extra {
		if v == nil {
			delete(qq, k)
		} else {
			qq[k] = v
		}
	}
	return encode(t, map[string]any{"schema": Schema, "title": "T", "steps": []any{
		map[string]any{"id": "s", "questions": []any{qq}},
	}})
}

func TestRangeCheck(t *testing.T) {
	if f := Check(rangeForm(t, nil)); f != nil {
		t.Fatalf("gültig erwartet: %v", f)
	}
	cases := []struct {
		extra map[string]any
		want  string
	}{
		{map[string]any{"min": nil}, "min fehlt; range braucht min und max"},
		{map[string]any{"max": -1}, "max muss größer als min (0) sein"},
		{map[string]any{"step": 0}, "step muss eine Zahl größer als 0 sein"},
		{map[string]any{"step": 0.001}, "step ist zu klein"},
		{map[string]any{"labels": []any{"a"}}, "labels gibt es nur bei scale"},
		{map[string]any{"options": []any{}}, "options gibt es nur bei single und multi"},
		{map[string]any{"unit": 5}, "unit muss Text sein"},
	}
	for _, c := range cases {
		got := Check(rangeForm(t, c.extra))
		var all []string
		for _, f := range got {
			all = append(all, f.String())
		}
		if !strings.Contains(strings.Join(all, "\n"), c.want) {
			t.Errorf("%v: want %q in %v", c.extra, c.want, all)
		}
	}
	// step und unit nur bei range
	m := base()
	q(m, 1, 0)["step"] = 1
	if got := Check(encode(t, m)); len(got) == 0 || !strings.Contains(got[0].String(), "step gibt es nur bei range") {
		t.Errorf("step bei text: %v", got)
	}
	// keine Bedingung auf range
	m = map[string]any{}
	_ = json.Unmarshal(rangeForm(t, nil), &m)
	steps := m["steps"].([]any)
	steps[0].(map[string]any)["questions"] = append(steps[0].(map[string]any)["questions"].([]any),
		map[string]any{"id": "x", "kind": "line", "label": "x", "context": map[string]any{"why": "w"}, "show_if": map[string]any{"question": "r", "equals": 10}})
	if got := Check(encode(t, m)); len(got) == 0 || !strings.Contains(got[0].String(), "Bedingungen auf eine range-Frage") {
		t.Errorf("show_if auf range: %v", got)
	}
}

func TestRangeAnswers(t *testing.T) {
	f, findings := Parse(rangeForm(t, nil))
	if findings != nil {
		t.Fatal(findings)
	}
	body := func(v any) []byte {
		b, _ := json.Marshal(map[string]any{"schema": AnswersSchema, "status": "submitted", "answers": map[string]any{"r": map[string]any{"value": v}}})
		return b
	}
	out, err := f.Answers(body(map[string]any{"from": 40, "to": 120}))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`"from": 40`, `"to": 120`, `"label": "40–120 €"`} {
		if !strings.Contains(string(out), w) {
			t.Errorf("%q fehlt in %s", w, out)
		}
	}
	out, err = f.Answers(body(map[string]any{"from": 50, "to": 50}))
	if err != nil || !strings.Contains(string(out), `"label": "50 €"`) {
		t.Errorf("gleiche Grenzen: %v %s", err, out)
	}
	if _, err := f.Answers(body(nil)); err != nil {
		t.Errorf("ohne Antwort: %v", err)
	}
	bad := []struct {
		v    any
		want string
	}{
		{map[string]any{"from": 50, "to": 40}, "from ist größer als value.to"},
		{map[string]any{"from": -10, "to": 40}, "zwischen 0 und 300"},
		{map[string]any{"from": 15, "to": 40}, "nicht auf dem Raster"},
		{map[string]any{"from": 10}, "value.to muss eine Zahl sein"},
		{map[string]any{"from": 10, "to": 20, "x": 1}, `unbekanntes Feld "x"`},
		{"10-20", "value muss"},
	}
	for _, c := range bad {
		if _, err := f.Answers(body(c.v)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err=%v, want %q", c.v, err, c.want)
		}
	}
	// Kommazahlen
	f2, _ := Parse(rangeForm(t, map[string]any{"min": 0, "max": 1, "step": 0.1, "unit": nil}))
	if _, err := f2.Answers(body(map[string]any{"from": 0.3, "to": 0.7})); err != nil {
		t.Errorf("Kommazahlen: %v", err)
	}
}

func TestFragmentRoundTrip(t *testing.T) {
	f, findings := Parse(Example())
	if findings != nil {
		t.Fatalf("example.json: %v", findings)
	}
	frag, err := f.Fragment()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(frag, "v1.") || !strings.HasSuffix(frag, "."+f.Checksum()) {
		t.Errorf("Form: %s", frag)
	}
	raw, err := ParseFragment("#" + frag)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(f.Raw()) {
		t.Error("Fragebogen nach Hin und Zurück verändert")
	}
	broken := frag[:10] + "A" + frag[11:]
	if _, err := ParseFragment(broken); err == nil {
		t.Error("veränderter Link nicht erkannt")
	}
	if _, err := ParseFragment("v2.x.y"); err == nil {
		t.Error("v2 angenommen")
	}
}

func TestPage(t *testing.T) {
	for _, mode := range []string{ModeApp, ModeLink} {
		p, err := Page(mode)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(p), "var MODE = '"+mode+"';") || strings.Contains(string(p), modePlaceholder) {
			t.Errorf("%s: Modus nicht eingesetzt", mode)
		}
		if strings.Count(string(p), "src: url(data:font/woff2;base64,") != 2 || strings.Contains(string(p), fontsPlaceholder) {
			t.Errorf("%s: Schriften nicht eingebettet", mode)
		}
		if strings.Count(string(p), "url(") != 2 {
			t.Errorf("%s: url() außer den eingebetteten Schriften", mode)
		}
		text := strings.ReplaceAll(string(p), "http://www.w3.org/2000/svg", "") // Namensraum, kein Abruf
		for _, bad := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "sendBeacon", "http://", "https://", "<link ", " src="} {
			if strings.Contains(text, bad) {
				t.Errorf("%s: Seite enthält %q; sie darf nicht ins Netz", mode, bad)
			}
		}
	}
	if _, err := Page("x"); err == nil {
		t.Error("unbekannter Modus angenommen")
	}
}

func TestSchemaText(t *testing.T) {
	s := SchemaText()
	for _, w := range []string{"leno.ask/1", "range", "```json", `"kind": "range"`} {
		if !strings.Contains(s, w) {
			t.Errorf("%q fehlt", w)
		}
	}
}
