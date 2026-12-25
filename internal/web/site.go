package web

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
	"path/filepath"
	texttemplate "text/template"

	"github.com/LeonNonnast/ask_me/internal/ask"
)

// Öffentliche Seiten nach dem Vorbild von taskflow-hub: Start, Doku,
// Vertrauen, Support, Impressum, Datenschutz, Nutzungsbedingungen, dazu Texte für Agenten (/start.md,
// /llms.txt). Alles wird je Anfrage aus eingebetteten Vorlagen erzeugt,
// ohne fremde Inhalte; Skript nur auf der Startseite, von hier.

//go:embed site/*.html site/*.md site/*.txt
var siteFS embed.FS

//go:embed static
var staticFS embed.FS

// Betreiber und Kontakt für Impressum, Datenschutz und Sicherheitsmeldungen.
const (
	Operator = "Leon Nonnast"
	Email    = "moin@nonnast.dev"
)

// sitePageCSP: keine Skripte, Bilder und Schriften nur von hier, kein
// Einbetten. Die Startseite darf zusätzlich Skripte von hier laden (die
// Geschichte mit GSAP, static/story.js), aber keine Inline-Skripte.
const (
	sitePageCSP = "default-src 'none'; img-src 'self' data:; font-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	homePageCSP = "default-src 'none'; script-src 'self'; img-src 'self' data:; font-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

// brandFiles ordnet die festen Adressen des Logos den Dateien in static/ zu.
var brandFiles = map[string]string{
	"/logo.svg":             "logo.svg",
	"/logo.png":             "logo.png",
	"/favicon.svg":          "logo.svg",
	"/favicon.ico":          "favicon.ico",
	"/apple-touch-icon.png": "apple-touch-icon.png",
}

var brandTypes = map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".ico": "image/x-icon"}

type page struct {
	path, file, title, description string
}

var pages = []page{
	{"/", "home.html", "ask me – Fragebögen für Agenten", "Ein offener MCP-Connector: Dein KI-Assistent stellt dir Fragen als ruhigen Wizard im Chat. Ohne Konto, ohne Datenbank, Antworten bleiben bei dir."},
	{"/docs", "docs.html", "Doku – ask me", "Einrichten, Werkzeuge, Aufbau eines Fragebogens (leno.ask/1) und Antworten."},
	{"/vertrauen", "vertrauen.html", "Vertrauen und Sicherheit – ask me", "Was ask me sieht und was nicht, und wie das technisch sichergestellt ist."},
	{"/impressum", "impressum.html", "Impressum – ask me", "Impressum von ask me."},
	{"/datenschutz", "datenschutz.html", "Datenschutz – ask me", "Datenschutzerklärung von ask me."},
	{"/nutzungsbedingungen", "nutzungsbedingungen.html", "Nutzungsbedingungen – ask me", "Nutzungsbedingungen von ask me."},
	{"/support", "support.html", "Support – ask me", "Hilfe und Kontakt zu ask me."},
}

type siteData struct {
	Title, Description, Path string
	Base, MCP, Repo, Version string
	Commit, CommitURL        string
	Operator, Email          string
	Example                  template.URL
	ExampleJSON              string
}

type site struct {
	html    map[string]*template.Template
	text    map[string]*texttemplate.Template
	version string
	commit  string
	base    string // fest eingestellt; leer: aus der Anfrage
	example template.URL
}

func newSite(version, commit, base, exampleFrag string) (*site, error) {
	s := &site{html: map[string]*template.Template{}, text: map[string]*texttemplate.Template{}, version: version, commit: commit, base: base,
		example: template.URL("/ask#" + exampleFrag)}
	for _, p := range pages {
		t, err := template.ParseFS(siteFS, "site/layout.html", "site/"+p.file)
		if err != nil {
			return nil, err
		}
		s.html[p.path] = t
	}
	for path, file := range map[string]string{"/start.md": "start.md", "/llms.txt": "llms.txt", "/robots.txt": "robots.txt"} {
		t, err := texttemplate.ParseFS(siteFS, "site/"+file)
		if err != nil {
			return nil, err
		}
		s.text[path] = t
	}
	return s, nil
}

func (s *site) data(r *http.Request, p page) siteData {
	base := s.base
	if base == "" {
		base = baseURL(r)
	}
	return siteData{
		Title: p.title, Description: p.description, Path: p.path,
		Base: base, MCP: base + "/mcp", Repo: Repo, Version: s.version,
		Commit: shortCommit(s.commit), CommitURL: commitURL(s.commit),
		Operator: Operator, Email: Email,
		Example: s.example, ExampleJSON: string(ask.Example()),
	}
}

func (s *site) register(mux *http.ServeMux) {
	for _, p := range pages {
		p := p
		t := s.html[p.path]
		handler := func(w http.ResponseWriter, r *http.Request) {
			if p.path == "/" && r.URL.Path != "/" {
				s.notFound(w, r)
				return
			}
			var b bytes.Buffer
			if err := t.ExecuteTemplate(&b, "layout", s.data(r, p)); err != nil {
				http.Error(w, "Seite nicht erzeugt.", http.StatusInternalServerError)
				return
			}
			h := w.Header()
			h.Set("Content-Type", "text/html; charset=utf-8")
			if p.path == "/" {
				h.Set("Content-Security-Policy", homePageCSP)
			} else {
				h.Set("Content-Security-Policy", sitePageCSP)
			}
			h.Set("Cache-Control", "public, max-age=300")
			_, _ = w.Write(b.Bytes())
		}
		mux.HandleFunc(p.path, handler)
	}
	// alte und englische Adressen
	for from, to := range map[string]string{"/privacy": "/datenschutz", "/terms": "/nutzungsbedingungen", "/imprint": "/impressum", "/trust": "/vertrauen", "/sicherheit": "/vertrauen", "/help": "/docs", "/hilfe": "/docs"} {
		to := to
		mux.HandleFunc(from, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusMovedPermanently) })
	}
	for path, t := range s.text {
		path, t := path, t
		ctype := "text/plain; charset=utf-8"
		if path == "/start.md" {
			ctype = "text/markdown; charset=utf-8"
		}
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			var b bytes.Buffer
			if err := t.Execute(&b, s.data(r, page{path: path})); err != nil {
				http.Error(w, "Text nicht erzeugt.", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", ctype)
			w.Header().Set("Cache-Control", "public, max-age=300")
			_, _ = w.Write(b.Bytes())
		})
	}
	mux.HandleFunc("/schema.md", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write([]byte(ask.SchemaText()))
	})
	// Logo unter festen Adressen: Icon-URL für Verzeichnisse (/logo.png,
	// /logo.svg) und Favicon der Domain, auch für Dienste, die nur /favicon.ico
	// fragen. Quelle ist static/logo.svg, die PNG-Dateien sind daraus gerendert.
	for path, file := range brandFiles {
		file := file
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			b, err := staticFS.ReadFile("static/" + file)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", brandTypes[filepath.Ext(file)])
			w.Header().Set("Cache-Control", "public, max-age=86400")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			_, _ = w.Write(b)
		})
	}
	static := http.FileServer(http.FS(staticFS))
	fonts := http.StripPrefix("/static/", http.FileServer(http.FS(ask.Fonts)))
	mux.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		static.ServeHTTP(w, r)
	})
	mux.HandleFunc("/static/fonts/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=604800")
		fonts.ServeHTTP(w, r)
	})
}

func (s *site) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", sitePageCSP)
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`<!doctype html><html lang="de"><meta charset="utf-8"><title>Nicht gefunden – ask me</title><body style="font:17px/1.6 system-ui,sans-serif;max-width:640px;margin:15vh auto;padding:0 20px;background:#f7f5f0;color:#2b2a27"><h1 style="font-weight:500">Diese Seite gibt es nicht.</h1><p><a href="/">Zur Startseite</a></p>`))
}

// shortCommit kürzt einen Commit auf 12 Zeichen.
func shortCommit(c string) string {
	if len(c) > 12 {
		return c[:12]
	}
	return c
}

// commitURL zeigt den Code genau des Commits, der live läuft.
func commitURL(c string) string {
	if c == "" {
		return ""
	}
	return Repo + "/tree/" + c
}
