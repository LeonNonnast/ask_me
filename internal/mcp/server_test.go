package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LeonNonnast/ask_me/internal/ask"
)

type rpcResp struct {
	Result map[string]any `json:"result"`
	Error  *rpcError      `json:"error"`
}

func post(t *testing.T, s *Server, session, body string) (*httptest.ResponseRecorder, rpcResp) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "https://ask.example/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	var r rpcResp
	if w.Code == http.StatusOK && !strings.HasPrefix(w.Body.String(), "[") {
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatalf("Antwort kein JSON: %v\n%s", err, w.Body)
		}
	}
	return w, r
}

func callAsk(t *testing.T, s *Server, session string, args map[string]any) rpcResp {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "ask", "arguments": args}})
	_, r := post(t, s, session, string(b))
	if r.Error != nil {
		t.Fatalf("Fehler: %+v", r.Error)
	}
	return r
}

func text(r rpcResp) string {
	c := r.Result["content"].([]any)[0].(map[string]any)
	return c["text"].(string)
}

func example() map[string]any {
	var m map[string]any
	_ = json.Unmarshal(ask.Example(), &m)
	return m
}

func TestInitializeSession(t *testing.T) {
	s := &Server{Name: "ask-me", Version: "test"}
	w, r := post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{"extensions":{"io.modelcontextprotocol/ui":{"mimeTypes":["text/html;profile=mcp-app"]}}}}}`)
	if got := w.Header().Get("Mcp-Session-Id"); !strings.HasPrefix(got, "app.") {
		t.Errorf("Kennung %q, erwartet app.…", got)
	}
	if r.Result["protocolVersion"] != "2025-06-18" {
		t.Errorf("Version %v", r.Result["protocolVersion"])
	}
	if info, _ := r.Result["serverInfo"].(map[string]any); info == nil || !strings.Contains(fmt.Sprint(info["icons"]), "/logo.png") {
		t.Errorf("serverInfo ohne Logo: %v", r.Result["serverInfo"])
	}
	w, r = post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01","capabilities":{}}}`)
	if got := w.Header().Get("Mcp-Session-Id"); !strings.HasPrefix(got, "plain.") {
		t.Errorf("Kennung %q, erwartet plain.…", got)
	}
	if r.Result["protocolVersion"] != protocolVersions[0] {
		t.Errorf("unbekannte Version: %v", r.Result["protocolVersion"])
	}
	w, _ = post(t, s, "", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if w.Code != http.StatusAccepted {
		t.Errorf("Benachrichtigung: %d", w.Code)
	}
}

func TestToolsAndResource(t *testing.T) {
	s := &Server{}
	_, r := post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	names := []string{}
	for _, tv := range r.Result["tools"].([]any) {
		tm := tv.(map[string]any)
		names = append(names, tm["name"].(string))
		ann := tm["annotations"].(map[string]any)
		if ann["readOnlyHint"] != true || ann["title"] == "" || tm["title"] == "" {
			t.Errorf("%s: title und readOnlyHint fehlen", tm["name"])
		}
	}
	if strings.Join(names, ",") != "ask,ask_schema,ask_check" {
		t.Errorf("Werkzeuge: %v", names)
	}
	_, r = post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"ui://ask-me/wizard.html"}}`)
	c := r.Result["contents"].([]any)[0].(map[string]any)
	if c["mimeType"] != AppMIME || !strings.Contains(c["text"].(string), "var MODE = 'app';") {
		t.Errorf("Resource: %v", c["mimeType"])
	}
	_, r = post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"nope"}`)
	if r.Error == nil || r.Error.Code != codeMethodNotFound {
		t.Errorf("unbekannte Methode: %+v", r.Error)
	}
}

func TestAskDelivery(t *testing.T) {
	s := &Server{}
	q := example()
	r := callAsk(t, s, "app.x", map[string]any{"questionnaire": q})
	if strings.Contains(text(r), "/ask#") || !strings.Contains(text(r), "nächste Nachricht") {
		t.Errorf("App-Weg: %s", text(r))
	}
	if r.Result["_meta"].(map[string]any)[metaQuestionnaire] == nil {
		t.Error("Fragebogen fehlt in _meta")
	}
	r = callAsk(t, s, "plain.x", map[string]any{"questionnaire": q})
	if !strings.Contains(text(r), "https://ask.example/ask#v1.") || !strings.Contains(text(r), "MCP Apps") {
		t.Errorf("Link-Weg: %s", text(r))
	}
	r = callAsk(t, s, "app.x", map[string]any{"questionnaire": q, "delivery": "link"})
	if !strings.Contains(text(r), "/ask#v1.") {
		t.Errorf("delivery link: %s", text(r))
	}
	r = callAsk(t, s, "", map[string]any{"questionnaire": q})
	if !strings.Contains(text(r), "/ask#v1.") || !strings.Contains(text(r), "MCP Apps") {
		t.Errorf("unbekannt: %s", text(r))
	}
	// Fragebogen als Text
	b, _ := json.Marshal(q)
	r = callAsk(t, s, "app.x", map[string]any{"questionnaire": string(b)})
	if r.Result["isError"] == true {
		t.Errorf("als Text: %s", text(r))
	}
	// ungültig
	delete(q, "title")
	r = callAsk(t, s, "app.x", map[string]any{"questionnaire": q})
	if r.Result["isError"] != true || !strings.Contains(text(r), "title fehlt") {
		t.Errorf("ungültig: %s", text(r))
	}
}

// TestNoAnswersToServer sichert ab, dass kein Werkzeug Antworten annimmt:
// Antworten prüft die Seite, sie erreichen den Server nie.
func TestNoAnswersToServer(t *testing.T) {
	s := &Server{}
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
		"name": "ask_check_answers", "arguments": map[string]any{"questionnaire": example(), "answers": map[string]any{}}}})
	_, r := post(t, s, "", string(b))
	if r.Error == nil || r.Error.Code != codeInvalidParams {
		t.Errorf("ask_check_answers darf es nicht mehr geben: %+v", r)
	}
	_, r = post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	for _, tv := range r.Result["tools"].([]any) {
		props := tv.(map[string]any)["inputSchema"].(map[string]any)["properties"].(map[string]any)
		if _, ok := props["answers"]; ok {
			t.Errorf("%s nimmt Antworten an", tv.(map[string]any)["name"])
		}
	}
	form, _ := ask.Parse(mustJSON(example()))
	r = callAsk(t, s, "plain.x", map[string]any{"questionnaire": example(), "delivery": "link"})
	if !strings.Contains(text(r), form.Checksum()) || strings.Contains(text(r), "ask_check_answers") {
		t.Errorf("Link-Weg nennt die Prüfsumme nicht: %s", text(r))
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// TestAnnotations prüft die ausgegebene tools/list: jedes Werkzeug sendet die
// drei Sicherheitsangaben ausdrücklich als Wahrheitswert.
func TestAnnotations(t *testing.T) {
	_, r := post(t, &Server{}, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	want := map[string]bool{"readOnlyHint": true, "destructiveHint": false, "openWorldHint": false}
	list := r.Result["tools"].([]any)
	if len(list) == 0 {
		t.Fatal("keine Werkzeuge")
	}
	for _, tv := range list {
		tm := tv.(map[string]any)
		ann := tm["annotations"].(map[string]any)
		for k, v := range want {
			if got, ok := ann[k].(bool); !ok || got != v {
				t.Errorf("%s: %s = %v, erwartet %v", tm["name"], k, ann[k], v)
			}
		}
	}
}

func TestWidgetDomain(t *testing.T) {
	s := &Server{BaseURL: "https://ask.example/"}
	for _, m := range []string{`"method":"resources/list"`, `"method":"resources/read","params":{"uri":"ui://ask-me/wizard.html"}`} {
		w, _ := post(t, s, "", `{"jsonrpc":"2.0","id":1,`+m+`}`)
		if !strings.Contains(w.Body.String(), `"openai/widgetDomain":"https://ask.example"`) {
			t.Errorf("%s: Widget-Domain fehlt", m)
		}
	}
}

func TestHTTP(t *testing.T) {
	s := &Server{}
	for _, m := range []string{http.MethodGet, http.MethodDelete} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(m, "/mcp", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: %d", m, w.Code)
		}
	}
	w, _ := post(t, s, "", strings.Repeat(" ", MaxBody+1))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("zu groß: %d", w.Code)
	}
	w, _ = post(t, s, "", `[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"notifications/initialized"}]`)
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Body.String(), "[") {
		t.Errorf("Stapel: %d %s", w.Code, w.Body)
	}
	_, r := post(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ask_schema","arguments":{}}}`)
	if !strings.Contains(text(r), "leno.ask/1") {
		t.Error("ask_schema ohne Schema")
	}
}
