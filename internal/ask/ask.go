// Package ask prüft Fragebögen (Vertrag leno.ask/1) und die Antworten darauf
// (leno.ask.answers/1) und hält die eingebettete Seite des Wizards.
//
// Übernommen aus leno_plugin (cli/internal/ask, ADR-0009 dort) und um die Art
// range erweitert (ADR-0002 hier). Check prüft den Fragebogen und nennt je
// Befund die Fundstelle; Answers prüft Antworten zustandslos gegen ihn.
package ask

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Schema ist die Kennung eines Fragebogens.
const Schema = "leno.ask/1"

// AnswersSchema ist die Kennung der Antworten.
const AnswersSchema = "leno.ask.answers/1"

// CheckFormat ist die Kennung der JSON-Ausgabe von `leno ask --check --json`.
const CheckFormat = "leno.ask-check/1"

// Status der Antworten.
const (
	StatusSubmitted = "submitted"
	StatusCancelled = "cancelled"
	StatusTimeout   = "timeout"
	// StatusInterrupted: leno wurde von außen beendet (SIGTERM, SIGHUP),
	// etwa durch die Zeitgrenze des Werkzeugs, das den Agenten-Befehl ausführt.
	StatusInterrupted = "interrupted"
)

// Kinds sind die Arten von Fragen in ihrer Reihenfolge im Schema.
var Kinds = []string{"single", "multi", "line", "text", "confirm", "scale", "range"}

// otherValue steht in show_if für „Andere Antwort“; die Seite nutzt intern
// __other__, darum darf keine Antwort so heißen.
const (
	otherValue    = "other"
	otherInternal = "__other__"
)

// Finding ist ein Befund der Prüfung: Fundstelle im Fragebogen (z. B.
// steps[0].questions[1].context.why) und Meldung.
type Finding struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

func (f Finding) String() string {
	if f.Path == "" {
		return f.Message
	}
	return f.Path + " " + f.Message
}

// Question ist das, was der Server von einer Frage braucht, um Antworten
// zu prüfen.
type Question struct {
	ID           string
	Kind         string
	Options      []string // Werte bei single und multi
	OptionLabels []string // Beschriftungen in derselben Reihenfolge
	AllowOther   bool
	AllowNote    bool
	Required     bool
	Min, Max     int            // nur bei scale
	ScaleLabels  map[int]string // nur bei scale
	Range        *Range         // nur bei range
	ShowIf       *Condition
}

// Range sind die Grenzen einer Frage der Art range (von–bis).
type Range struct {
	Min, Max, Step float64
	Unit           string
}

// Condition ist eine Bedingung show_if: Die Frage erscheint, wenn die
// Antwort auf Question einem der Werte in Equals entspricht.
type Condition struct {
	Question string
	Equals   []any // string, bool oder json.Number
}

// Form ist ein geprüfter Fragebogen.
type Form struct {
	Title     string
	Steps     int
	Questions []Question // in der Reihenfolge des Fragebogens
	raw       []byte     // der Fragebogen, kompakt
}

func (f *Form) question(id string) *Question {
	for i := range f.Questions {
		if f.Questions[i].ID == id {
			return &f.Questions[i]
		}
	}
	return nil
}

// Parse liest und prüft einen Fragebogen. Bei Befunden ist das Formular nil.
func Parse(data []byte) (*Form, []Finding) {
	v, err := decode(data)
	if err != nil {
		return nil, []Finding{{Message: "kein gültiges JSON: " + err.Error()}}
	}
	c := &checker{}
	form := c.form(v)
	if len(c.findings) > 0 {
		return nil, c.findings
	}
	var b bytes.Buffer
	if err := json.Compact(&b, data); err != nil { // nach decode nicht zu erwarten
		return nil, []Finding{{Message: "kein gültiges JSON: " + err.Error()}}
	}
	form.raw = b.Bytes()
	return form, nil
}

// Check prüft einen Fragebogen und liefert die Befunde; leer heißt gültig.
func Check(data []byte) []Finding {
	_, f := Parse(data)
	return f
}

// decode liest genau einen JSON-Wert; Zahlen bleiben json.Number, damit
// ganze Zahlen erkennbar sind.
func decode(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("nach dem JSON-Wert folgt weiterer Text")
	}
	return v, nil
}

type checker struct {
	findings []Finding
}

func (c *checker) add(path, format string, a ...any) {
	c.findings = append(c.findings, Finding{Path: path, Message: fmt.Sprintf(format, a...)})
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func index(path string, i int) string { return fmt.Sprintf("%s[%d]", path, i) }

// str liest ein Textfeld. Pflichtfelder dürfen nicht fehlen und nicht leer sein.
func (c *checker) str(m map[string]any, path, key string, required bool) (string, bool) {
	p := join(path, key)
	v, ok := m[key]
	if !ok || v == nil {
		if required {
			c.add(p, "fehlt")
		}
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		c.add(p, "muss Text sein")
		return "", false
	}
	if required && strings.TrimSpace(s) == "" {
		c.add(p, "ist leer")
		return "", false
	}
	return s, true
}

func (c *checker) boolean(m map[string]any, path, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, ok := v.(bool)
	if !ok {
		c.add(join(path, key), "muss true oder false sein")
	}
	return b
}

func integer(v any) (int, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(n.String())
	return i, err == nil
}

// list liest ein Feld als Liste; fehlt es, ist ok false ohne Befund.
func (c *checker) list(m map[string]any, path, key string) ([]any, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	l, ok := v.([]any)
	if !ok {
		c.add(join(path, key), "muss eine Liste sein")
		return nil, false
	}
	return l, true
}

func (c *checker) object(v any, path string) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		c.add(path, "muss ein Objekt sein")
	}
	return m, ok
}

func (c *checker) form(v any) *Form {
	m, ok := v.(map[string]any)
	if !ok {
		c.add("", "Der Fragebogen muss ein JSON-Objekt sein.")
		return nil
	}
	f := &Form{}
	if s, ok := c.str(m, "", "schema", true); ok && s != Schema {
		c.add("schema", "muss %q sein, ist %q", Schema, s)
	}
	f.Title, _ = c.str(m, "", "title", true)
	if iv, ok := m["intro"]; ok && iv != nil {
		if im, ok := c.object(iv, "intro"); ok {
			c.str(im, "intro", "summary", false)
			c.str(im, "intro", "origin", false)
		}
	}
	terms := c.glossary(m)

	steps, ok := c.list(m, "", "steps")
	if !ok {
		if _, present := m["steps"]; !present || m["steps"] == nil {
			c.add("steps", "fehlt")
		}
		return f
	}
	if len(steps) == 0 {
		c.add("steps", "ist leer; es braucht mindestens einen Schritt")
		return f
	}
	f.Steps = len(steps)

	// Vorab alle Kennungen der Fragen mit Fundstelle, damit eine Bedingung
	// auf eine spätere Frage als solche gemeldet wird.
	all := map[string]string{}
	for si, sv := range steps {
		sm, _ := sv.(map[string]any)
		qs, _ := sm["questions"].([]any)
		for qi, qv := range qs {
			qm, _ := qv.(map[string]any)
			if id, ok := qm["id"].(string); ok && id != "" {
				if _, dup := all[id]; !dup {
					all[id] = index(index("steps", si)+".questions", qi)
				}
			}
		}
	}

	stepIDs := map[string]string{}
	earlier := map[string]*Question{}
	seen := map[string]string{}
	for si, sv := range steps {
		sp := index("steps", si)
		sm, ok := c.object(sv, sp)
		if !ok {
			continue
		}
		if id, ok := c.str(sm, sp, "id", true); ok {
			if prev, dup := stepIDs[id]; dup {
				c.add(join(sp, "id"), "Kennung %q kommt doppelt vor (auch %s)", id, prev)
			} else {
				stepIDs[id] = sp
			}
		}
		c.str(sm, sp, "title", false)
		qs, ok := c.list(sm, sp, "questions")
		if !ok {
			if sm["questions"] == nil {
				c.add(join(sp, "questions"), "fehlt")
			}
			continue
		}
		if len(qs) == 0 {
			c.add(join(sp, "questions"), "ist leer; es braucht mindestens eine Frage")
			continue
		}
		for qi, qv := range qs {
			qp := index(sp+".questions", qi)
			q := c.question(qv, qp, terms, all, earlier)
			if q == nil || q.ID == "" {
				continue
			}
			if prev, dup := seen[q.ID]; dup {
				c.add(join(qp, "id"), "Kennung %q kommt doppelt vor (auch %s)", q.ID, prev)
				continue
			}
			seen[q.ID] = qp
			f.Questions = append(f.Questions, *q)
			if q.Kind != "" {
				earlier[q.ID] = q
			}
		}
	}
	return f
}

// glossary prüft das Glossar und liefert die Begriffe klein geschrieben.
func (c *checker) glossary(m map[string]any) map[string]bool {
	terms := map[string]bool{}
	l, ok := c.list(m, "", "glossary")
	if !ok {
		return terms
	}
	for i, gv := range l {
		gp := index("glossary", i)
		gm, ok := c.object(gv, gp)
		if !ok {
			continue
		}
		if t, ok := c.str(gm, gp, "term", true); ok {
			k := strings.ToLower(strings.TrimSpace(t))
			if terms[k] {
				c.add(join(gp, "term"), "Begriff %q kommt doppelt vor", t)
			}
			terms[k] = true
		}
		c.str(gm, gp, "definition", true)
	}
	return terms
}

func knownKind(k string) bool {
	for _, x := range Kinds {
		if x == k {
			return true
		}
	}
	return false
}

func (c *checker) question(v any, qp string, terms map[string]bool, all map[string]string, earlier map[string]*Question) *Question {
	qm, ok := c.object(v, qp)
	if !ok {
		return nil
	}
	q := &Question{}
	q.ID, _ = c.str(qm, qp, "id", true)
	if k, ok := c.str(qm, qp, "kind", true); ok {
		if knownKind(k) {
			q.Kind = k
		} else {
			c.add(join(qp, "kind"), "unbekannte Art %q (bekannt: %s)", k, strings.Join(Kinds, ", "))
		}
	}
	c.str(qm, qp, "label", true)
	c.str(qm, qp, "help", false)
	q.Required = c.boolean(qm, qp, "required")
	q.AllowNote = c.boolean(qm, qp, "allow_note")
	q.AllowOther = c.boolean(qm, qp, "allow_other")
	c.context(qm, qp, terms)

	choice := q.Kind == "single" || q.Kind == "multi"
	if q.Kind != "" && !choice {
		for _, key := range []string{"options", "allow_other"} {
			if v, ok := qm[key]; ok && v != nil {
				c.add(join(qp, key), "gibt es nur bei single und multi")
			}
		}
		q.AllowOther = false
	}
	if q.Kind != "" && q.Kind != "scale" && q.Kind != "range" {
		for _, key := range []string{"min", "max"} {
			if v, ok := qm[key]; ok && v != nil {
				c.add(join(qp, key), "gibt es nur bei scale und range")
			}
		}
	}
	if q.Kind != "" && q.Kind != "scale" {
		if v, ok := qm["labels"]; ok && v != nil {
			c.add(join(qp, "labels"), "gibt es nur bei scale")
		}
	}
	if q.Kind != "" && q.Kind != "range" {
		for _, key := range []string{"step", "unit"} {
			if v, ok := qm[key]; ok && v != nil {
				c.add(join(qp, key), "gibt es nur bei range")
			}
		}
	}
	if choice {
		q.Options, q.OptionLabels = c.options(qm, qp, q.AllowOther)
	}
	if q.Kind == "scale" {
		c.scale(qm, qp, q)
	}
	if q.Kind == "range" {
		c.rangeBounds(qm, qp, q)
	}
	if sv, ok := qm["show_if"]; ok && sv != nil {
		q.ShowIf = c.showIf(sv, join(qp, "show_if"), q.ID, all, earlier)
	}
	return q
}

func (c *checker) context(qm map[string]any, qp string, terms map[string]bool) {
	cp := join(qp, "context")
	cv, ok := qm["context"]
	if !ok || cv == nil {
		c.add(join(cp, "why"), "fehlt; jede Frage braucht ihr Warum")
		return
	}
	cm, ok := c.object(cv, cp)
	if !ok {
		return
	}
	c.str(cm, cp, "why", true)
	c.str(cm, cp, "origin", false)
	if l, ok := c.list(cm, cp, "summaries"); ok {
		for i, sv := range l {
			sp := index(join(cp, "summaries"), i)
			sm, ok := c.object(sv, sp)
			if !ok {
				continue
			}
			ref, _ := c.str(sm, sp, "ref", false)
			path, _ := c.str(sm, sp, "path", false)
			if strings.TrimSpace(ref) == "" && strings.TrimSpace(path) == "" {
				c.add(sp, "braucht ref oder path")
			}
			c.str(sm, sp, "text", true)
		}
	}
	if l, ok := c.list(cm, cp, "terms"); ok {
		for i, tv := range l {
			tp := index(join(cp, "terms"), i)
			t, ok := tv.(string)
			if !ok {
				c.add(tp, "muss Text sein")
				continue
			}
			if !terms[strings.ToLower(strings.TrimSpace(t))] {
				c.add(tp, "Begriff %q steht nicht im glossary", t)
			}
		}
	}
}

func (c *checker) options(qm map[string]any, qp string, allowOther bool) (values, labels []string) {
	op := join(qp, "options")
	l, ok := c.list(qm, qp, "options")
	if !ok {
		if qm["options"] == nil {
			c.add(op, "fehlt; single und multi brauchen mindestens zwei Antworten")
		}
		return nil, nil
	}
	if len(l) < 2 {
		c.add(op, "braucht mindestens zwei Antworten, hat %d", len(l))
	}
	seen := map[string]bool{}
	for i, ov := range l {
		p := index(op, i)
		om, ok := c.object(ov, p)
		if !ok {
			continue
		}
		label, _ := c.str(om, p, "label", true)
		if v, ok := c.str(om, p, "value", true); ok {
			switch {
			case seen[v]:
				c.add(join(p, "value"), "Wert %q kommt doppelt vor", v)
			case v == otherInternal:
				c.add(join(p, "value"), "%q ist reserviert", v)
			case v == otherValue && allowOther:
				c.add(join(p, "value"), "%q steht bei allow_other für „Andere Antwort“; anderen Wert wählen", v)
			default:
				values = append(values, v)
				labels = append(labels, label)
			}
			seen[v] = true
		}
		c.str(om, p, "description", false)
		c.str(om, p, "consequence", false)
		c.boolean(om, p, "recommended")
	}
	return values, labels
}

func (c *checker) scale(qm map[string]any, qp string, q *Question) {
	okMin, okMax := false, false
	for _, f := range []struct {
		key string
		dst *int
		ok  *bool
	}{{"min", &q.Min, &okMin}, {"max", &q.Max, &okMax}} {
		v, present := qm[f.key]
		if !present || v == nil {
			c.add(join(qp, f.key), "fehlt; scale braucht min und max")
			continue
		}
		n, ok := integer(v)
		if !ok {
			c.add(join(qp, f.key), "muss eine ganze Zahl sein")
			continue
		}
		*f.dst, *f.ok = n, true
	}
	if !okMin || !okMax {
		q.Kind = "" // Bedingungen auf diese Frage lassen sich nicht prüfen
		return
	}
	if q.Min >= q.Max {
		c.add(join(qp, "max"), "muss größer als min (%d) sein", q.Min)
		q.Kind = ""
		return
	}
	lv, ok := qm["labels"]
	if !ok || lv == nil {
		return
	}
	lp := join(qp, "labels")
	q.ScaleLabels = map[int]string{}
	switch l := lv.(type) {
	case map[string]any:
		for k, v := range l {
			n, err := strconv.Atoi(k)
			if err != nil || n < q.Min || n > q.Max {
				c.add(lp, "Schlüssel %q muss eine ganze Zahl von %d bis %d sein", k, q.Min, q.Max)
			}
			t, ok := v.(string)
			if !ok {
				c.add(join(lp, k), "muss Text sein")
			} else if err == nil {
				q.ScaleLabels[n] = t
			}
		}
	case []any:
		if n := q.Max - q.Min + 1; len(l) > n {
			c.add(lp, "hat %d Einträge, die Skala von %d bis %d nur %d", len(l), q.Min, q.Max, n)
		}
		for i, v := range l {
			t, ok := v.(string)
			if !ok {
				c.add(index(lp, i), "muss Text sein")
			} else {
				q.ScaleLabels[q.Min+i] = t
			}
		}
	default:
		c.add(lp, "muss ein Objekt ({\"1\": \"…\"}) oder eine Liste ab min sein")
	}
}

// maxRangeSteps begrenzt die Zahl der Stufen einer range-Frage, damit der
// Regler bedienbar bleibt.
const maxRangeSteps = 100000

func number(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	return f, err == nil
}

func (c *checker) rangeBounds(qm map[string]any, qp string, q *Question) {
	r := &Range{Step: 1}
	okMin, okMax := false, false
	for _, f := range []struct {
		key string
		dst *float64
		ok  *bool
	}{{"min", &r.Min, &okMin}, {"max", &r.Max, &okMax}} {
		v, present := qm[f.key]
		if !present || v == nil {
			c.add(join(qp, f.key), "fehlt; range braucht min und max")
			continue
		}
		n, ok := number(v)
		if !ok {
			c.add(join(qp, f.key), "muss eine Zahl sein")
			continue
		}
		*f.dst, *f.ok = n, true
	}
	if sv, ok := qm["step"]; ok && sv != nil {
		n, ok := number(sv)
		if !ok || n <= 0 {
			c.add(join(qp, "step"), "muss eine Zahl größer als 0 sein")
			okMin = false
		} else {
			r.Step = n
		}
	}
	if u, ok := c.str(qm, qp, "unit", false); ok {
		r.Unit = strings.TrimSpace(u)
	}
	if !okMin || !okMax {
		q.Kind = ""
		return
	}
	if r.Min >= r.Max {
		c.add(join(qp, "max"), "muss größer als min (%s) sein", formatNumber(r.Min))
		q.Kind = ""
		return
	}
	if (r.Max-r.Min)/r.Step > maxRangeSteps {
		c.add(join(qp, "step"), "ist zu klein; höchstens %d Stufen von min bis max", maxRangeSteps)
		q.Kind = ""
		return
	}
	q.Range = r
}

// formatNumber schreibt eine Zahl ohne überflüssige Nullen (20, 2.5).
func formatNumber(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func (c *checker) showIf(v any, sp, self string, all map[string]string, earlier map[string]*Question) *Condition {
	sm, ok := c.object(v, sp)
	if !ok {
		return nil
	}
	ref, ok := c.str(sm, sp, "question", true)
	if !ok {
		return nil
	}
	qp := join(sp, "question")
	target, isEarlier := earlier[ref]
	switch {
	case ref == self:
		c.add(qp, "verweist auf die Frage selbst")
		return nil
	case !isEarlier:
		if where, later := all[ref]; later {
			c.add(qp, "verweist auf %q (%s); nur frühere Fragen sind erlaubt", ref, where)
		} else {
			c.add(qp, "verweist auf die unbekannte Frage %q", ref)
		}
		return nil
	}
	ev, ok := sm["equals"]
	ep := join(sp, "equals")
	if !ok || ev == nil {
		c.add(ep, "fehlt")
		return nil
	}
	l, isList := ev.([]any)
	if !isList {
		c.condValue(ev, ep, target)
		return &Condition{Question: ref, Equals: []any{ev}}
	}
	if len(l) == 0 {
		c.add(ep, "ist leer")
		return nil
	}
	for i, w := range l {
		c.condValue(w, index(ep, i), target)
	}
	return &Condition{Question: ref, Equals: l}
}

// condValue prüft einen Wert aus show_if.equals gegen die Frage, auf die er sich bezieht.
func (c *checker) condValue(w any, p string, t *Question) {
	switch t.Kind {
	case "single", "multi":
		s, ok := w.(string)
		if !ok {
			c.add(p, "muss Text sein (ein Wert aus den options von %q)", t.ID)
			return
		}
		if s == otherValue && t.AllowOther {
			return
		}
		for _, o := range t.Options {
			if o == s {
				return
			}
		}
		known := append([]string{}, t.Options...)
		if t.AllowOther {
			known = append(known, otherValue)
		}
		c.add(p, "%q ist keine Antwort von %q (möglich: %s)", s, t.ID, strings.Join(known, ", "))
	case "confirm":
		if _, ok := w.(bool); !ok {
			c.add(p, "muss true oder false sein, weil %q eine Ja/Nein-Frage ist", t.ID)
		}
	case "scale":
		n, ok := integer(w)
		if !ok || n < t.Min || n > t.Max {
			c.add(p, "muss eine ganze Zahl von %d bis %d sein, weil %q eine Skala ist", t.Min, t.Max, t.ID)
		}
	case "line", "text":
		if _, ok := w.(string); !ok {
			c.add(p, "muss Text sein")
		}
	case "range":
		c.add(p, "Bedingungen auf eine range-Frage (%q) gibt es nicht", t.ID)
	}
}
