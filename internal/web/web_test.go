package web

import (
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRoutes(t *testing.T) {
	h, err := Handler(Config{Version: "test", RatePerMinute: 2})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://ask.example"+path, nil))
		return w
	}
	w := get("/ask")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "var MODE = 'link';") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'none'") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "font-src data:") {
		t.Errorf("/ask: %d %q", w.Code, w.Header().Get("Content-Security-Policy"))
	}
	w = get("/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "https://ask.example/mcp") || !strings.Contains(w.Body.String(), "/ask#v1.") {
		t.Errorf("/: %d", w.Code)
	}
	for _, p := range []string{"/docs", "/vertrauen", "/impressum", "/datenschutz", "/nutzungsbedingungen", "/support", "/healthz", "/start.md", "/llms.txt", "/robots.txt", "/schema.md", "/static/wizard.png", "/static/story.js", "/static/vendor/gsap.min.js", "/static/vendor/ScrollTrigger.min.js", "/static/fonts/geist.woff2", "/static/fonts/geist-italic.woff2"} {
		if w := get(p); w.Code != 200 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
	// Logo: feste Adressen für Icon-URL und Favicon, auch von fremden Seiten ladbar
	for p, ctype := range map[string]string{"/logo.svg": "image/svg+xml", "/logo.png": "image/png", "/favicon.svg": "image/svg+xml", "/favicon.ico": "image/x-icon", "/apple-touch-icon.png": "image/png", "/static/logo.js": ""} {
		w := get(p)
		if w.Code != 200 || (ctype != "" && w.Header().Get("Content-Type") != ctype) {
			t.Errorf("%s: %d %q", p, w.Code, w.Header().Get("Content-Type"))
		}
	}
	if body := get("/").Body.String(); !strings.Contains(body, `class="mark logo"`) || !strings.Contains(body, `href="/favicon.svg"`) {
		t.Errorf("/: Logo oder Favicon fehlt")
	}
	if w := get("/privacy"); w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != "/datenschutz" {
		t.Errorf("/privacy: %d %s", w.Code, w.Header().Get("Location"))
	}
	for _, p := range []string{"/", "/docs", "/vertrauen", "/impressum", "/datenschutz", "/nutzungsbedingungen", "/support"} {
		w := get(p)
		body := w.Body.String()
		for _, want := range []string{"/impressum", "/datenschutz", Repo} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: Fußzeile ohne %s", p, want)
			}
		}
		csp := w.Header().Get("Content-Security-Policy")
		if p == "/" {
			if !strings.Contains(csp, "script-src 'self';") || strings.Contains(body, "<script>") || strings.Count(body, "<script src=\"/static/") != strings.Count(body, "<script") {
				t.Errorf("/: Skripte nur von hier und nicht inline (%q)", csp)
			}
		} else if strings.Contains(body, "<script") || strings.Contains(csp, "script-src") {
			t.Errorf("%s: Seite mit Skript", p)
		}
		if !strings.Contains(csp, "font-src 'self'") {
			t.Errorf("%s: Schriften nicht auf eigene Adresse beschränkt", p)
		}
		for _, bad := range []string{"fonts.googleapis", "fonts.gstatic", "cdn.", "unpkg", "jsdelivr", "<link rel=\"stylesheet\" href=\"http", " src=\"http"} {
			if strings.Contains(body, bad) {
				t.Errorf("%s: fremde Quelle %q", p, bad)
			}
		}
	}
	if w := get("/start.md"); !strings.Contains(w.Body.String(), "https://ask.example/mcp") {
		t.Errorf("/start.md ohne MCP-Adresse")
	}
	if w := get("/nope"); w.Code != 404 {
		t.Errorf("/nope: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodOptions, "/mcp", nil))
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("OPTIONS: %d", w.Code)
	}
	codes := []int{}
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		r.Header.Set("X-Forwarded-For", "1.2.3.4, 10.0.0.1")
		h.ServeHTTP(w, r)
		codes = append(codes, w.Code)
	}
	if codes[1] != 200 || codes[2] != http.StatusTooManyRequests {
		t.Errorf("Ratenlimit: %v", codes)
	}
}

func TestOpenAIChallenge(t *testing.T) {
	const path = "https://ask.example/.well-known/openai-apps-challenge"
	for _, tc := range []struct {
		token, body string
		code        int
	}{{"", "", 404}, {"  ", "", 404}, {"tok-123\n", "tok-123", 200}} {
		h, err := Handler(Config{Version: "test", OpenAIChallenge: tc.token})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != tc.code {
			t.Errorf("%q: %d", tc.token, w.Code)
		}
		if tc.code == 200 && (w.Body.String() != tc.body || w.Header().Get("Content-Type") != "text/plain; charset=utf-8") {
			t.Errorf("%q: %q %q", tc.token, w.Body.String(), w.Header().Get("Content-Type"))
		}
	}
}

func TestLogEscapesPath(t *testing.T) {
	var b strings.Builder
	h, err := Handler(Config{Version: "test", Logger: log.New(&b, "", 0)})
	if err != nil {
		t.Fatal(err)
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "https://ask.example/a%0Agefälscht", nil))
	if strings.Count(b.String(), "\n") != 1 {
		t.Errorf("Pfad nicht maskiert: %q", b.String())
	}
}

func TestLimiterWindow(t *testing.T) {
	l := newLimiter(1, time.Minute)
	now := time.Now()
	if !l.allow("a", now) || l.allow("a", now) || !l.allow("b", now) {
		t.Error("Zählung je IP")
	}
	if !l.allow("a", now.Add(time.Minute)) {
		t.Error("neues Fenster")
	}
}

// TestCommit prüft, dass der Live-Stand sichtbar ist: /healthz, Fußzeile, serverInfo.
func TestCommit(t *testing.T) {
	const c = "827b1ff3b82aaf6add20675c78a204fdd7e76344"
	h, err := Handler(Config{Version: "v1", Commit: c})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://ask.example/healthz", nil))
	if !strings.HasPrefix(w.Body.String(), "ok\n") || !strings.Contains(w.Body.String(), "commit "+c) {
		t.Errorf("/healthz: %q", w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://ask.example/vertrauen", nil))
	if !strings.Contains(w.Body.String(), Repo+"/tree/"+c) {
		t.Error("/vertrauen verlinkt den Live-Commit nicht")
	}
	w = httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "https://ask.example/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{}}}`))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `"version":"v1+827b1ff3b82a"`) {
		t.Errorf("serverInfo: %s", w.Body.String())
	}
}
