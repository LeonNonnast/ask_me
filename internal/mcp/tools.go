package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/LeonNonnast/ask_me/internal/ask"
)

// ResourceURI ist die Adresse der Oberfläche als MCP App.
const ResourceURI = "ui://ask-me/wizard.html"

// Grenzen gegen Missbrauch ohne Konto.
const (
	maxSteps     = 50
	maxQuestions = 200
)

// metaQuestionnaire trägt den Fragebogen im _meta des Ergebnisses an die
// App, falls der Client die Eingabe nicht per tool-input schickt; das Modell
// sieht _meta nicht.
const metaQuestionnaire = "ask-me/questionnaire"

func questionnaireSchema() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Fragebogen nach leno.ask/1 (Aufbau: Werkzeug ask_schema).",
		"required":    []string{"schema", "title", "steps"},
		"properties": map[string]any{
			"schema": map[string]any{"type": "string", "const": ask.Schema},
			"title":  map[string]any{"type": "string"},
			"intro": map[string]any{"type": "object", "properties": map[string]any{
				"summary": map[string]any{"type": "string"},
				"origin":  map[string]any{"type": "string"},
			}},
			"glossary": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"steps":    map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": "object"}},
		},
	}
}

func readOnly(title string) map[string]any {
	return map[string]any{"title": title, "readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false}
}

func tools() []any {
	return []any{
		map[string]any{
			"name":  "ask",
			"title": "Fragebogen stellen",
			"description": "Zeigt dem Menschen einen Fragebogen (leno.ask/1) als Wizard im Chat: eine Frage je Seite, Kontext hinter „?“, Übersicht vor dem Absenden. " +
				"Arten: single, multi, line, text, confirm, scale, range (von–bis); optional „Andere Antwort“ (allow_other), Notiz (allow_note), Bedingungen (show_if). " +
				"Nutze es statt Fragen im Fließtext, wenn es mehr als drei Fragen sind, Freitext neben Auswahl gebraucht wird oder der Mensch Hintergrund zum Entscheiden braucht. " +
				"Die Antworten kommen als nächste Nachricht des Menschen (leno.ask.answers/1); stelle die Fragen danach nicht noch einmal. " +
				"Kann der Client keine Oberfläche zeigen, liefert das Werkzeug einen Link; der Mensch fügt die Antworten dann selbst ein. Aufbau des Fragebogens: ask_schema.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"questionnaire"},
				"properties": map[string]any{
					"questionnaire": questionnaireSchema(),
					"delivery": map[string]any{
						"type":        "string",
						"enum":        []string{"auto", "app", "link"},
						"description": "auto (Standard): Oberfläche im Chat, wenn der Client sie kann, sonst Link. link: immer einen Link für den Browser liefern, z. B. wenn keine Oberfläche erschienen ist.",
					},
				},
			},
			"annotations": readOnly("Fragebogen stellen"),
			"_meta": map[string]any{
				"ui":             map[string]any{"resourceUri": ResourceURI},
				"ui/resourceUri": ResourceURI,
			},
		},
		map[string]any{
			"name":        "ask_schema",
			"title":       "Aufbau eines Fragebogens",
			"description": "Beschreibt den Fragebogen leno.ask/1 und die Antworten leno.ask.answers/1, mit einem vollständigen Beispiel. Vor dem ersten ask lesen.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			"annotations": readOnly("Aufbau eines Fragebogens"),
		},
		map[string]any{
			"name":        "ask_check",
			"title":       "Fragebogen prüfen",
			"description": "Prüft einen Fragebogen (leno.ask/1), ohne ihn zu zeigen, und nennt je Fehler die Fundstelle (z. B. steps[0].questions[1].context.why fehlt).",
			"inputSchema": map[string]any{
				"type":       "object",
				"required":   []string{"questionnaire"},
				"properties": map[string]any{"questionnaire": questionnaireSchema()},
			},
			"annotations": readOnly("Fragebogen prüfen"),
		},
		map[string]any{
			"name":  "ask_check_answers",
			"title": "Antworten prüfen",
			"description": "Prüft eingefügte Antworten (leno.ask.answers/1) gegen den Fragebogen: Kennungen, Arten, Pflichtfragen, Bedingungen. " +
				"Gibt die Antworten geordnet und mit den Beschriftungen aus dem Fragebogen zurück. Nützlich nach dem Link-Weg, wenn der Mensch den Antwortblock eingefügt hat.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"questionnaire", "answers"},
				"properties": map[string]any{
					"questionnaire": questionnaireSchema(),
					"answers": map[string]any{
						"description": "Die Antworten als Objekt oder als JSON-Text, so wie der Mensch sie eingefügt hat.",
						"type":        []string{"object", "string"},
					},
				},
			},
			"annotations": readOnly("Antworten prüfen"),
		},
	}
}

func resourceMeta() map[string]any {
	return map[string]any{"ui": map[string]any{
		// Keine Ausnahmen: Die Seite darf nicht ins Netz, auch nicht zu uns.
		"csp":           map[string]any{"connectDomains": []string{}, "resourceDomains": []string{}},
		"prefersBorder": false,
	}}
}

func resourceEntry() map[string]any {
	return map[string]any{
		"uri":         ResourceURI,
		"name":        "wizard",
		"title":       "Fragebogen-Wizard",
		"description": "Zeigt einen Fragebogen leno.ask/1 Schritt für Schritt und schickt die Antworten in den Chat.",
		"mimeType":    AppMIME,
		"_meta":       resourceMeta(),
	}
}

func readResource(params json.RawMessage) (any, *rpcError) {
	var p struct {
		URI string `json:"uri"`
	}
	_ = json.Unmarshal(params, &p)
	if p.URI != ResourceURI {
		return nil, &rpcError{-32002, "unbekannte Resource " + p.URI}
	}
	page, err := ask.Page(ask.ModeApp)
	if err != nil {
		return nil, &rpcError{-32603, err.Error()}
	}
	return map[string]any{"contents": []any{map[string]any{
		"uri":      ResourceURI,
		"mimeType": AppMIME,
		"text":     string(page),
		"_meta":    resourceMeta(),
	}}}, nil
}

// toolResult baut ein CallToolResult mit Text.
func toolResult(text string, isError bool) map[string]any {
	r := map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}}
	if isError {
		r["isError"] = true
	}
	return r
}

func (s *Server) callTool(c *call, params json.RawMessage) (any, *rpcError) {
	var p struct {
		Name      string                     `json:"name"`
		Arguments map[string]json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &rpcError{codeInvalidParams, "params: " + err.Error()}
	}
	switch p.Name {
	case "ask":
		return s.toolAsk(c, p.Arguments), nil
	case "ask_schema":
		return toolResult(ask.SchemaText(), false), nil
	case "ask_check":
		form, res := parseForm(p.Arguments["questionnaire"])
		if form == nil {
			return res, nil
		}
		return toolResult(fmt.Sprintf("Der Fragebogen „%s“ ist gültig: %d Schritte, %d Fragen.", form.Title, form.Steps, len(form.Questions)), false), nil
	case "ask_check_answers":
		return toolCheckAnswers(p.Arguments), nil
	}
	return nil, &rpcError{codeInvalidParams, "unbekanntes Werkzeug " + p.Name}
}

// questionnaireBytes nimmt den Fragebogen als Objekt oder als JSON-Text an.
func questionnaireBytes(raw json.RawMessage) []byte {
	t := bytes.TrimSpace(raw)
	if len(t) > 0 && t[0] == '"' {
		var s string
		if json.Unmarshal(t, &s) == nil {
			return []byte(s)
		}
	}
	return t
}

// parseForm prüft den Fragebogen; bei Fehlern ist form nil und res das Fehlerergebnis.
func parseForm(raw json.RawMessage) (*ask.Form, map[string]any) {
	data := questionnaireBytes(raw)
	if len(data) == 0 {
		return nil, toolResult("questionnaire fehlt. Aufbau: Werkzeug ask_schema.", true)
	}
	if len(data) > ask.MaxQuestionnaire {
		return nil, toolResult(fmt.Sprintf("Der Fragebogen ist zu groß (%d Byte, höchstens %d).", len(data), ask.MaxQuestionnaire), true)
	}
	form, findings := ask.Parse(data)
	if len(findings) > 0 {
		var b strings.Builder
		fmt.Fprintf(&b, "Der Fragebogen ist ungültig (%d Befunde). Korrigiere ihn und rufe das Werkzeug erneut auf; Aufbau: ask_schema.\n", len(findings))
		for _, f := range findings {
			b.WriteString("- " + f.String() + "\n")
		}
		return nil, toolResult(b.String(), true)
	}
	if form.Steps > maxSteps || len(form.Questions) > maxQuestions {
		return nil, toolResult(fmt.Sprintf("Der Fragebogen ist zu lang: höchstens %d Schritte und %d Fragen.", maxSteps, maxQuestions), true)
	}
	return form, nil
}

func (s *Server) toolAsk(c *call, args map[string]json.RawMessage) map[string]any {
	form, res := parseForm(args["questionnaire"])
	if form == nil {
		return res
	}
	delivery := "auto"
	if d, ok := args["delivery"]; ok {
		_ = json.Unmarshal(d, &delivery)
	}
	frag, err := form.Fragment()
	if err != nil {
		return toolResult("Link nicht erzeugt: "+err.Error(), true)
	}
	link := c.baseURL + "/ask#" + frag
	n := len(form.Questions)

	var text string
	switch {
	case delivery == "link":
		text = fmt.Sprintf("Gib dem Menschen diesen Link zum Fragebogen „%s“ (%d Fragen), vollständig und unverändert:\n\n%s\n\n"+
			"Der Fragebogen steht im Teil nach „#“; der Browser schickt ihn nie an den Server. "+
			"Nach dem Absenden kopiert der Mensch einen Antwortblock (leno.ask.answers/1) in den Chat. "+
			"Prüfe ihn bei Bedarf mit ask_check_answers. Prüfsumme des Fragebogens: %s.", form.Title, n, link, form.Checksum())
	case c.ui == uiYes || delivery == "app":
		text = fmt.Sprintf("Der Fragebogen „%s“ (%d Fragen) wird dem Menschen jetzt im Chat als Formular angezeigt. "+
			"Warte auf die Antworten: Sie kommen als nächste Nachricht des Menschen (leno.ask.answers/1). Stelle die Fragen nicht noch einmal im Text. "+
			"Sagt der Mensch, dass kein Formular erscheint, rufe ask erneut mit delivery \"link\" auf.", form.Title, n)
	default: // Fähigkeit unbekannt oder nicht gemeldet: beides nennen; der Host zeigt die App trotzdem, wenn er kann
		text = fmt.Sprintf("Der Fragebogen „%s“ (%d Fragen) ist gültig. Zeigt dein Client Oberflächen (MCP Apps), sieht der Mensch ihn jetzt als Formular im Chat, "+
			"und die Antworten kommen als nächste Nachricht (leno.ask.answers/1). Sonst gib dem Menschen diesen Link, vollständig und unverändert:\n\n%s\n\n"+
			"Nach dem Absenden fügt der Mensch einen Antwortblock in den Chat ein; prüfen mit ask_check_answers.", form.Title, n, link)
	}
	var q any
	_ = json.Unmarshal(form.Raw(), &q)
	r := toolResult(text, false)
	r["structuredContent"] = map[string]any{"title": form.Title, "questions": n, "checksum": form.Checksum()}
	r["_meta"] = map[string]any{metaQuestionnaire: q}
	return r
}

func toolCheckAnswers(args map[string]json.RawMessage) map[string]any {
	form, res := parseForm(args["questionnaire"])
	if form == nil {
		return res
	}
	raw := questionnaireBytes(args["answers"])
	if len(raw) == 0 {
		return toolResult("answers fehlt.", true)
	}
	raw = extractJSON(raw)
	out, err := form.Answers(raw)
	if err != nil {
		return toolResult("Die Antworten passen nicht zum Fragebogen: "+err.Error(), true)
	}
	var v any
	_ = json.Unmarshal(out, &v)
	r := toolResult("Die Antworten sind gültig:\n\n"+string(out), false)
	if m, ok := v.(map[string]any); ok {
		r["structuredContent"] = m
	}
	return r
}

// extractJSON holt das JSON-Objekt aus einem eingefügten Antwortblock
// (Kopfzeile, Zusammenfassung, ```json … ```); reines JSON bleibt, wie es ist.
func extractJSON(b []byte) []byte {
	t := bytes.TrimSpace(b)
	if len(t) > 0 && t[0] == '{' {
		return t
	}
	s := string(t)
	if i := strings.Index(s, "```json"); i >= 0 {
		rest := s[i+len("```json"):]
		if j := strings.Index(rest, "```"); j >= 0 {
			return []byte(strings.TrimSpace(rest[:j]))
		}
	}
	if i, j := strings.Index(s, "{"), strings.LastIndex(s, "}"); i >= 0 && j > i {
		return []byte(s[i : j+1])
	}
	return t
}
