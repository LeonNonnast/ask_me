package ask

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// answer ist eine geprüfte Antwort auf eine Frage.
type answer struct {
	value    any // nil, string, []string, bool, int oder rangeValue
	other    string
	hasOther bool
	note     string
}

// rangeValue ist die Antwort auf eine Frage der Art range.
type rangeValue struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

// answered: Es gibt eine Antwort, ein Wert oder „Andere Antwort“ mit Text.
func (a answer) answered() bool { return a.value != nil || a.hasOther }

// Answers prüft die Antworten aus dem Browser vollständig gegen den
// Fragebogen und gibt sie neu aus (leno.ask.answers/1, status submitted),
// eingerückt und in der Reihenfolge des Fragebogens. Titel und
// Beschriftungen kommen aus dem Fragebogen, nicht aus der Anfrage.
//
// Abgelehnt wird: fremde Felder, unbekannte Fragen, Werte, die nicht zur
// Art passen, eine gezeigte Frage ohne Eintrag, eine Pflichtfrage ohne
// Antwort und eine Antwort auf eine bedingte Frage, die nicht gezeigt wird.
func (f *Form) Answers(body []byte) ([]byte, error) {
	v, err := decode(body)
	if err != nil {
		return nil, fmt.Errorf("kein gültiges JSON: %v", err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Antworten müssen ein JSON-Objekt sein")
	}
	for k := range m {
		switch k {
		case "schema", "title", "status", "answers":
		default:
			return nil, fmt.Errorf("unbekanntes Feld %q", k)
		}
	}
	if s, _ := m["schema"].(string); s != AnswersSchema {
		return nil, fmt.Errorf("schema muss %q sein", AnswersSchema)
	}
	if s, _ := m["status"].(string); s != StatusSubmitted {
		return nil, fmt.Errorf("status muss %q sein", StatusSubmitted)
	}
	if t, ok := m["title"]; ok && t != nil {
		if _, ok := t.(string); !ok {
			return nil, fmt.Errorf("title muss Text sein")
		}
	}
	am, ok := m["answers"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("answers fehlt oder ist kein Objekt")
	}
	got := map[string]answer{}
	for id, raw := range am {
		q := f.question(id)
		if q == nil {
			return nil, fmt.Errorf("answers.%s: unbekannte Frage", id)
		}
		a, err := q.parseAnswer(raw)
		if err != nil {
			return nil, fmt.Errorf("answers.%s: %v", id, err)
		}
		got[id] = a
	}

	// Sichtbarkeit wie auf der Seite: eine bedingte Frage erscheint, wenn
	// die Frage, auf die sie sich bezieht, gezeigt und passend beantwortet ist.
	visible := map[string]bool{}
	for i := range f.Questions {
		q := &f.Questions[i]
		vis := q.ShowIf == nil || (visible[q.ShowIf.Question] && f.question(q.ShowIf.Question).matches(got[q.ShowIf.Question], q.ShowIf.Equals))
		visible[q.ID] = vis
		a, present := got[q.ID]
		switch {
		case !vis && present:
			return nil, fmt.Errorf("answers.%s: Frage wird nach den übrigen Antworten nicht gezeigt", q.ID)
		case vis && !present:
			return nil, fmt.Errorf("answers.%s fehlt", q.ID)
		case vis && q.Required && !a.answered():
			return nil, fmt.Errorf("answers.%s: Pflichtfrage ohne Antwort", q.ID)
		}
	}

	var b bytes.Buffer
	b.WriteString(`{"schema":`)
	writeJSON(&b, AnswersSchema)
	b.WriteString(`,"title":`)
	writeJSON(&b, f.Title)
	b.WriteString(`,"status":`)
	writeJSON(&b, StatusSubmitted)
	b.WriteString(`,"answers":{`)
	first := true
	for i := range f.Questions {
		q := &f.Questions[i]
		if !visible[q.ID] {
			continue
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		writeJSON(&b, q.ID)
		b.WriteByte(':')
		q.writeAnswer(&b, got[q.ID])
	}
	b.WriteString("}}")
	var out bytes.Buffer
	if err := json.Indent(&out, b.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// Closed liefert das Ergebnis ohne Antworten für cancelled, timeout und interrupted.
func (f *Form) Closed(status string) []byte {
	out, _ := json.MarshalIndent(struct {
		Schema string `json:"schema"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}{AnswersSchema, f.Title, status}, "", "  ")
	return append(out, '\n')
}

func writeJSON(b *bytes.Buffer, v any) {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	b.Truncate(b.Len() - 1) // Zeilenende von Encode
}

// parseAnswer prüft eine Antwort nach ihrer Art (ADR-0009, „Antwort“).
// label nimmt es an, gibt aber die Beschriftung aus dem Fragebogen aus.
func (q *Question) parseAnswer(v any) (answer, error) {
	var a answer
	m, ok := v.(map[string]any)
	if !ok {
		return a, fmt.Errorf("muss ein Objekt sein")
	}
	for k := range m {
		switch k {
		case "value", "label", "other", "note":
		default:
			return a, fmt.Errorf("unbekanntes Feld %q", k)
		}
	}
	if n, ok := m["note"]; ok {
		if !q.AllowNote {
			return a, fmt.Errorf("note gibt es nur bei allow_note")
		}
		s, ok := n.(string)
		if !ok {
			return a, fmt.Errorf("note muss Text sein")
		}
		a.note = s
	}
	if o, ok := m["other"]; ok && o != nil {
		s, ok := o.(string)
		if !ok {
			return a, fmt.Errorf("other muss Text sein")
		}
		if !q.AllowOther {
			return a, fmt.Errorf("other gibt es nur bei allow_other")
		}
		if strings.TrimSpace(s) == "" {
			return a, fmt.Errorf("other ist leer")
		}
		a.other, a.hasOther = strings.TrimSpace(s), true
	}
	val, present := m["value"]
	if !present {
		return a, fmt.Errorf("value fehlt")
	}
	switch q.Kind {
	case "single":
		if val == nil {
			return a, nil
		}
		s, ok := val.(string)
		if !ok || !q.hasOption(s) {
			return a, fmt.Errorf("value ist keine Antwort dieser Frage")
		}
		if a.hasOther {
			return a, fmt.Errorf("value und other zugleich; bei „Andere Antwort“ ist value null")
		}
		a.value = s
	case "multi":
		if val == nil {
			if a.hasOther {
				return a, fmt.Errorf("value muss bei „Andere Antwort“ eine Liste sein")
			}
			return a, nil
		}
		l, ok := val.([]any)
		if !ok {
			return a, fmt.Errorf("value muss eine Liste oder null sein")
		}
		if len(l) == 0 && !a.hasOther {
			return a, fmt.Errorf("value ist leer; ohne Antwort steht null")
		}
		seen := map[string]bool{}
		list := []string{}
		for _, x := range l {
			s, ok := x.(string)
			if !ok || !q.hasOption(s) {
				return a, fmt.Errorf("value enthält eine unbekannte Antwort")
			}
			if seen[s] {
				return a, fmt.Errorf("value enthält %q doppelt", s)
			}
			seen[s] = true
			list = append(list, s)
		}
		a.value = list
	case "line", "text":
		if val == nil {
			return a, nil
		}
		s, ok := val.(string)
		if !ok {
			return a, fmt.Errorf("value muss Text sein")
		}
		if strings.TrimSpace(s) == "" {
			return a, fmt.Errorf("value ist leer; ohne Antwort steht null")
		}
		a.value = s
	case "confirm":
		if val == nil {
			return a, nil
		}
		b, ok := val.(bool)
		if !ok {
			return a, fmt.Errorf("value muss true oder false sein")
		}
		a.value = b
	case "scale":
		if val == nil {
			return a, nil
		}
		n, ok := integer(val)
		if !ok || n < q.Min || n > q.Max {
			return a, fmt.Errorf("value muss eine ganze Zahl von %d bis %d sein", q.Min, q.Max)
		}
		a.value = n
	case "range":
		if val == nil {
			return a, nil
		}
		rv, err := q.parseRange(val)
		if err != nil {
			return a, err
		}
		a.value = rv
	}
	return a, nil
}

// parseRange prüft {"from": n, "to": n}: beide in den Grenzen, auf dem
// Raster von step ab min und from nicht größer als to.
func (q *Question) parseRange(val any) (rangeValue, error) {
	var rv rangeValue
	r := q.Range
	m, ok := val.(map[string]any)
	if !ok {
		return rv, fmt.Errorf("value muss {\"from\": …, \"to\": …} oder null sein")
	}
	for k := range m {
		if k != "from" && k != "to" {
			return rv, fmt.Errorf("value: unbekanntes Feld %q", k)
		}
	}
	for _, f := range []struct {
		key string
		dst *float64
	}{{"from", &rv.From}, {"to", &rv.To}} {
		n, ok := number(m[f.key])
		if !ok {
			return rv, fmt.Errorf("value.%s muss eine Zahl sein", f.key)
		}
		if n < r.Min || n > r.Max {
			return rv, fmt.Errorf("value.%s muss zwischen %s und %s liegen", f.key, formatNumber(r.Min), formatNumber(r.Max))
		}
		steps := (n - r.Min) / r.Step
		if math.Abs(steps-math.Round(steps)) > 1e-6 {
			return rv, fmt.Errorf("value.%s liegt nicht auf dem Raster (Schritt %s ab %s)", f.key, formatNumber(r.Step), formatNumber(r.Min))
		}
		*f.dst = n
	}
	if rv.From > rv.To {
		return rv, fmt.Errorf("value.from ist größer als value.to")
	}
	return rv, nil
}

// RangeLabel ist die Beschriftung einer Spanne, z. B. „20–40 €“ oder „30 €“.
func (r *Range) RangeLabel(from, to float64) string {
	s := formatNumber(from)
	if to != from {
		s += "–" + formatNumber(to)
	}
	if r.Unit != "" {
		s += " " + r.Unit
	}
	return s
}

// matches: Passt die Antwort a auf diese Frage zu einem der Werte aus show_if?
func (q *Question) matches(a answer, equals []any) bool {
	var have []any
	switch v := a.value.(type) {
	case nil:
	case []string:
		for _, s := range v {
			have = append(have, s)
		}
	default:
		have = append(have, v)
	}
	if a.hasOther {
		have = append(have, otherValue)
	}
	for _, h := range have {
		for _, w := range equals {
			switch h := h.(type) {
			case string:
				if s, ok := w.(string); ok && s == h {
					return true
				}
			case bool:
				if b, ok := w.(bool); ok && b == h {
					return true
				}
			case int:
				if n, ok := integer(w); ok && n == h {
					return true
				}
			}
		}
	}
	return false
}

// writeAnswer schreibt eine Antwort: value, label, other, note.
func (q *Question) writeAnswer(b *bytes.Buffer, a answer) {
	b.WriteString(`{"value":`)
	writeJSON(b, a.value)
	switch v := a.value.(type) {
	case nil:
		if a.hasOther {
			label := any("Andere Antwort")
			if q.Kind == "multi" {
				label = []string{}
			}
			b.WriteString(`,"label":`)
			writeJSON(b, label)
		}
	case string:
		if q.Kind == "single" {
			b.WriteString(`,"label":`)
			writeJSON(b, q.optionLabel(v))
		}
	case []string:
		labels := make([]string, len(v))
		for i, s := range v {
			labels[i] = q.optionLabel(s)
		}
		b.WriteString(`,"label":`)
		writeJSON(b, labels)
	case bool:
		label := "Nein"
		if v {
			label = "Ja"
		}
		b.WriteString(`,"label":`)
		writeJSON(b, label)
	case rangeValue:
		b.WriteString(`,"label":`)
		writeJSON(b, q.Range.RangeLabel(v.From, v.To))
	case int:
		label, ok := q.ScaleLabels[v]
		if !ok || label == "" {
			label = strconv.Itoa(v)
		}
		b.WriteString(`,"label":`)
		writeJSON(b, label)
	}
	if a.hasOther {
		b.WriteString(`,"other":`)
		writeJSON(b, a.other)
	}
	if q.AllowNote {
		b.WriteString(`,"note":`)
		writeJSON(b, a.note)
	}
	b.WriteByte('}')
}

func (q *Question) hasOption(s string) bool {
	for _, o := range q.Options {
		if o == s {
			return true
		}
	}
	return false
}

func (q *Question) optionLabel(s string) string {
	for i, o := range q.Options {
		if o == s {
			return q.OptionLabels[i]
		}
	}
	return s
}
