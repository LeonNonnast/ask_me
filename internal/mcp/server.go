// Package mcp ist ein zustandsloser MCP-Server (JSON-RPC 2.0 über Streamable
// HTTP, nur Antworten als application/json) mit den Werkzeugen von ask me
// und der Oberfläche als MCP App (ADR-0001).
//
// Der Server speichert nichts. Ob der Client MCP Apps kann, meldet er bei
// initialize; der Server trägt das in die Kennung Mcp-Session-Id ein, die der
// Client bei jeder Anfrage zurückschickt. So bleibt der Server ohne State.
package mcp

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Protokollversionen, die der Server mit initialize aushandelt; die erste ist
// die bevorzugte.
var protocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// AppMIME ist der MIME-Typ einer MCP App (Spezifikation 2026-01-26).
const AppMIME = "text/html;profile=mcp-app"

// uiExtension ist der Schlüssel der MCP-Apps-Erweiterung in den Fähigkeiten.
const uiExtension = "io.modelcontextprotocol/ui"

// MaxBody begrenzt eine Anfrage (Fragebogen bis 256 KB plus Hülle).
const MaxBody = 512 << 10

// Fähigkeit des Clients, wie sie in der Mcp-Session-Id steht.
type uiSupport int

const (
	uiUnknown uiSupport = iota // keine Kennung: Client ohne initialize oder fremd
	uiYes
	uiNo
)

// Server beantwortet MCP-Anfragen. BaseURL ist die öffentliche Adresse ohne
// „/“ am Ende; leer heißt: aus der Anfrage ableiten.
type Server struct {
	Name, Version string
	BaseURL       string
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// JSON-RPC-Fehlercodes.
const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
)

// call ist der Zusammenhang einer Anfrage.
type call struct {
	ui      uiSupport
	baseURL string
	// session ist die neue Kennung nach initialize.
	session string
}

// ServeHTTP bedient POST /mcp. GET (SSE-Strom) und DELETE gibt es ohne State nicht.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
	case http.MethodGet, http.MethodDelete:
		w.Header().Set("Allow", "POST")
		http.Error(w, "Dieser Server ist zustandslos und kennt nur POST.", http.StatusMethodNotAllowed)
		return
	default:
		w.Header().Set("Allow", "POST")
		http.Error(w, "Nur POST.", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBody+1))
	if err != nil {
		http.Error(w, "Anfrage nicht lesbar.", http.StatusBadRequest)
		return
	}
	if len(body) > MaxBody {
		http.Error(w, "Anfrage zu groß.", http.StatusRequestEntityTooLarge)
		return
	}
	c := &call{ui: parseSession(r.Header.Get("Mcp-Session-Id")), baseURL: s.baseURL(r)}

	trimmed := bytes.TrimSpace(body)
	var out []byte
	if len(trimmed) > 0 && trimmed[0] == '[' { // Stapel (bis 2025-03-26)
		var msgs []json.RawMessage
		if err := json.Unmarshal(trimmed, &msgs); err != nil || len(msgs) == 0 {
			writeJSON(w, response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParse, "kein gültiges JSON"}})
			return
		}
		var res []response
		for _, m := range msgs {
			if resp, ok := s.handle(c, m); ok {
				res = append(res, resp)
			}
		}
		if len(res) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		out = marshal(res)
	} else {
		resp, ok := s.handle(c, trimmed)
		if !ok {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		out = marshal(resp)
	}
	if c.session != "" {
		w.Header().Set("Mcp-Session-Id", c.session)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(out)
}

// marshal schreibt JSON ohne HTML-Escapes (die Seite der App steht als Text darin).
func marshal(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return bytes.TrimRight(b.Bytes(), "\n")
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// handle bearbeitet eine Nachricht; ok ist false bei Benachrichtigungen.
func (s *Server) handle(c *call, raw json.RawMessage) (response, bool) {
	var req request
	if err := json.Unmarshal(raw, &req); err != nil {
		return response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParse, "kein gültiges JSON"}}, true
	}
	if len(req.ID) == 0 || string(req.ID) == "null" || req.Method == "" && (bytes.Contains(raw, []byte(`"result"`)) || bytes.Contains(raw, []byte(`"error"`))) {
		// Benachrichtigung (notifications/initialized, cancelled …) oder Antwort des Clients
		return response{}, false
	}
	resp := response{JSONRPC: "2.0", ID: req.ID}
	if req.JSONRPC != "2.0" || req.Method == "" {
		resp.Error = &rpcError{codeInvalidRequest, "keine gültige JSON-RPC-2.0-Anfrage"}
		return resp, true
	}
	result, err := s.dispatch(c, req.Method, req.Params)
	if err != nil {
		resp.Error = err
	} else {
		resp.Result = result
	}
	return resp, true
}

func (s *Server) dispatch(c *call, method string, params json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		return s.initialize(c, params)
	case "ping":
		return struct{}{}, nil
	case "tools/list":
		return map[string]any{"tools": tools()}, nil
	case "tools/call":
		return s.callTool(c, params)
	case "resources/list":
		return map[string]any{"resources": []any{resourceEntry(c.baseURL)}}, nil
	case "resources/templates/list":
		return map[string]any{"resourceTemplates": []any{}}, nil
	case "resources/read":
		return readResource(c.baseURL, params)
	case "prompts/list":
		return map[string]any{"prompts": []any{}}, nil
	case "logging/setLevel":
		return struct{}{}, nil
	}
	return nil, &rpcError{codeMethodNotFound, "unbekannte Methode " + method}
}

func (s *Server) initialize(c *call, params json.RawMessage) (any, *rpcError) {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
		Capabilities    struct {
			Extensions map[string]struct {
				MimeTypes []string `json:"mimeTypes"`
			} `json:"extensions"`
		} `json:"capabilities"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &rpcError{codeInvalidParams, "params: " + err.Error()}
		}
	}
	version := protocolVersions[0]
	for _, v := range protocolVersions {
		if v == p.ProtocolVersion {
			version = v
		}
	}
	ui := uiNo
	if ext, ok := p.Capabilities.Extensions[uiExtension]; ok {
		for _, m := range ext.MimeTypes {
			if strings.EqualFold(strings.ReplaceAll(m, " ", ""), AppMIME) {
				ui = uiYes
			}
		}
	}
	c.session = newSession(ui)
	return map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools":      map[string]any{"listChanged": false},
			"resources":  map[string]any{"listChanged": false},
			"extensions": map[string]any{uiExtension: map[string]any{"mimeTypes": []string{AppMIME}}},
		},
		"serverInfo": map[string]any{
			"name":       s.Name,
			"title":      "ask me",
			"version":    s.Version,
			"websiteUrl": c.baseURL,
			"icons":      icons(c.baseURL),
		},
		"instructions": instructions,
	}, nil
}

// icons zeigt Clients und Verzeichnissen das Logo √(?)² (MCP 2025-11-25,
// Implementation.icons). Die Dateien liefert internal/web unter / aus.
func icons(base string) []map[string]any {
	return []map[string]any{
		{"src": base + "/logo.svg", "mimeType": "image/svg+xml", "sizes": []string{"any"}},
		{"src": base + "/logo.png", "mimeType": "image/png", "sizes": []string{"512x512"}},
	}
}

const instructions = `ask me zeigt dem Menschen einen Fragebogen (leno.ask/1) als Wizard: eine Frage je Seite, Kontext hinter „?“, Übersicht vor dem Absenden. Nutze es, wenn du mehr als drei Fragen hast, Freitext neben Auswahl brauchst, Fragen von früheren Antworten abhängen oder der Mensch zum Entscheiden Hintergrund braucht. Schema: Werkzeug ask_schema. Die Antworten kommen als nächste Nachricht des Menschen (leno.ask.answers/1). Der Server speichert weder Fragen noch Antworten; er sieht die Fragen zur Prüfung, die Antworten nie. Schreib keine Geheimnisse in Fragebögen.`

// VersionWithCommit hängt den Commit als Build-Angabe an (z. B.
// dev+827b1ff3b82a), damit Clients sehen, welcher Code live läuft.
func VersionWithCommit(version, commit string) string {
	if commit == "" {
		return version
	}
	if len(commit) > 12 {
		commit = commit[:12]
	}
	return version + "+" + commit
}

// newSession erzeugt die Kennung mit der Fähigkeit des Clients: app.<zufall> oder plain.<zufall>.
func newSession(ui uiSupport) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	prefix := "plain."
	if ui == uiYes {
		prefix = "app."
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b)
}

func parseSession(id string) uiSupport {
	switch {
	case strings.HasPrefix(id, "app."):
		return uiYes
	case strings.HasPrefix(id, "plain."):
		return uiNo
	}
	return uiUnknown
}

func (s *Server) baseURL(r *http.Request) string {
	if s.BaseURL != "" {
		return strings.TrimRight(s.BaseURL, "/")
	}
	scheme := "https"
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = strings.TrimSpace(strings.Split(p, ",")[0])
	} else if r.TLS == nil && (strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1")) {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
