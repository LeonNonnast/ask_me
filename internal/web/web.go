// Package web verbindet die Wege von ask me unter einer Adresse: /mcp (MCP
// über Streamable HTTP), /ask (statische Seite für den Link-Weg), / (Start),
// /docs, /vertrauen, /impressum, /datenschutz, Texte für Agenten und /healthz.
//
// Protokolliert werden nur Methode, Pfad, Status und Dauer: keine Inhalte,
// keine Fragment-Teile (die kommen ohnehin nie an), keine IP-Adressen.
package web

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/LeonNonnast/ask_me/internal/ask"
	"github.com/LeonNonnast/ask_me/internal/mcp"
)

// Repo ist der öffentliche Code; die Seiten verlinken ihn, damit die
// Aussage „wir speichern nichts“ prüfbar ist.
const Repo = "https://github.com/LeonNonnast/ask_me"

// pageCSP sperrt der Seite jeden Netzzugriff: Skript und Stil nur inline,
// keine Verbindungen, keine Formulare, nicht einbettbar.
const pageCSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Config sind die Einstellungen des Dienstes.
type Config struct {
	Version string
	// Commit ist der Git-Commit des Builds; leer, wenn unbekannt.
	Commit string
	// BaseURL ist die öffentliche Adresse ohne „/“ am Ende; leer: aus der Anfrage.
	BaseURL string
	// RatePerMinute begrenzt Anfragen an /mcp je IP-Adresse (0: aus).
	RatePerMinute int
	Logger        *log.Logger
	// OpenAIChallenge ist das Token aus dem OpenAI-Dashboard für den
	// Domain-Nachweis; leer: die Adresse antwortet 404.
	OpenAIChallenge string
}

// Handler baut den HTTP-Handler.
func Handler(cfg Config) (http.Handler, error) {
	linkPage, err := ask.Page(ask.ModeLink)
	if err != nil {
		return nil, err
	}
	example, _ := ask.Parse(ask.Example())
	exampleFrag, err := example.Fragment()
	if err != nil {
		return nil, err
	}
	st, err := newSite(cfg.Version, cfg.Commit, strings.TrimRight(cfg.BaseURL, "/"), exampleFrag)
	if err != nil {
		return nil, err
	}

	srv := &mcp.Server{Name: "ask-me", Version: mcp.VersionWithCommit(cfg.Version, cfg.Commit), BaseURL: cfg.BaseURL}
	var mcpHandler http.Handler = srv
	if cfg.RatePerMinute > 0 {
		mcpHandler = newLimiter(cfg.RatePerMinute, time.Minute).wrap(mcpHandler)
	}

	mux := http.NewServeMux()
	mux.Handle("/mcp", cors(mcpHandler))
	mux.HandleFunc("/ask", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Nur GET.", http.StatusMethodNotAllowed)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", pageCSP)
		h.Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(linkPage)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		commit := cfg.Commit
		if commit == "" {
			commit = "unbekannt"
		}
		_, _ = w.Write([]byte("ok\nversion " + cfg.Version + "\ncommit " + commit + "\nsource " + Repo + "\n"))
	})
	st.register(mux)
	if token := strings.TrimSpace(cfg.OpenAIChallenge); token != "" {
		mux.HandleFunc("/.well-known/openai-apps-challenge", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				http.Error(w, "Nur GET.", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(token))
		})
	}
	return logged(cfg.Logger, secure(mux)), nil
}

func baseURL(r *http.Request) string {
	scheme := "https"
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = strings.TrimSpace(strings.Split(p, ",")[0])
	} else if r.TLS == nil && (strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1")) {
		scheme = "http"
	}
	return scheme + "://" + r.Host
}

// secure setzt Kopfzeilen für alle Antworten.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		next.ServeHTTP(w, r)
	})
}

// cors erlaubt Browser-Clients (z. B. MCP Inspector) den Zugriff auf /mcp.
// Ohne Konten und Cookies gibt es nichts, was fremde Seiten ausnutzen könnten.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "POST, GET, DELETE, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type, Accept, Mcp-Session-Id, Mcp-Protocol-Version, Last-Event-ID, Authorization")
		h.Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
		h.Set("Access-Control-Max-Age", "86400")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logged(l *log.Logger, next http.Handler) http.Handler {
	if l == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		l.Printf("%s %s %d %s", r.Method, r.URL.EscapedPath(), sw.status, time.Since(start).Round(time.Millisecond))
	})
}
