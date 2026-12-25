# Agentenanweisungen

## Einstieg

ask me ist ein öffentlicher, zustandsloser MCP-Connector: Ein Agent schickt einen Fragebogen (`leno.ask/1`), der Mensch beantwortet ihn in einem ruhigen Wizard, die Antworten (`leno.ask.answers/1`) kommen über den Client zurück in den Chat. Vision und Grenzen: [CONCEPT.md](CONCEPT.md), Leitideen und Entscheidungen: [ARCHITECTURE.md](ARCHITECTURE.md). Herkunft: `leno ask` aus `leno_plugin` (cli/internal/ask), dort ADR-0009 und F-0018.

## Struktur

| Ordner | Inhalt |
| --- | --- |
| `cmd/askme/` | Einstieg des Dienstes; liest `PORT`, `ASK_PUBLIC_URL`, `ASK_RATE_PER_MINUTE`, `ASK_OPENAI_APPS_CHALLENGE` |
| `internal/ask/` | Prüfung von Fragebogen und Antworten (aus leno_plugin übernommen, um `range` erweitert), Link-Fragment, Schrift `fonts/` (Geist; die Website liefert sie aus, die Seite bettet sie ein), eingebettete Seite `page.html`, Schema-Text `schema.md`, Beispiel `example.json` |
| `internal/mcp/` | MCP-Server (JSON-RPC 2.0 über Streamable HTTP, zustandslos) mit den Werkzeugen und der UI-Resource |
| `internal/web/` | HTTP-Routen und öffentliche Seiten nach dem Vorbild von taskflow-hub: `/` (Start), `/docs`, `/vertrauen`, `/impressum`, `/datenschutz`, `/nutzungsbedingungen`, `/support`, für Agenten `/start.md`, `/llms.txt`, `/schema.md`; Vorlagen in `site/`, Bild, Logo √(?)² (`logo.svg` als Quelle, daraus `logo.png`, `favicon.ico`, `apple-touch-icon.png`; Adressen `/logo.png`, `/logo.svg`, `/favicon.*`; Animation `logo.js`), Geschichte der Startseite (`story.js`) und GSAP (`vendor/`, Herkunft in `vendor/README.md`) in `static/`; Ratenlimit |
| `docs/` | `adr/` (Entscheidungen), `features/` (Verhalten und Akzeptanzkriterien), `intents/` (Vorhaben mit Tasks), Pfade in [leno.yaml](leno.yaml) |
| `Dockerfile`, `railway.json` | Build und Betrieb auf Railway |

## Konventionen

- Ordner- und Dateinamen englisch, Inhalte deutsch.
- Go nur mit der Standardbibliothek. Die Seite ist eine einzige HTML-Datei mit eigenem CSS und JS, ohne Netzzugriff (ein Test prüft das).
- Nichts von fremden Servern: Schriften und Skripte liegen im Repo und kommen von der eigenen Adresse. Skript nur auf der Startseite, nie inline (Tests prüfen das).
- Kein State beim Server: keine Datenbank, keine Konten, keine Inhalte in Logs. Wer davon abweichen will, braucht ein ADR.
- Eine Information, ein Ort: verlinken statt kopieren. Das Schema beschreibt `internal/ask/schema.md`; Werkzeuge und Seiten verweisen darauf.
- Änderungen an `internal/ask/` (Prüfung, Seite) möglichst auch nach `leno_plugin` zurückführen, damit beide Seiten dasselbe Schema sprechen.
- Ruhiges Design: warmes Papierweiß, dunkle Tinte, Graphit-Akzente, kein Blau, keine Karten und Schatten, eine serifenlose Schrift (Geist) für alles.

## Prüfen

Befehle zum Prüfen: [README, „Entwickeln“](README.md#entwickeln); der CI-Workflow [ci.yml](.github/workflows/ci.yml) führt sie aus. Lokal starten: [README, „Selbst betreiben“](README.md#selbst-betreiben).

## Git

Commits mit der privaten Git-Identität, ohne Overrides. Wie in leno_plugin trägt jeder Commit `Task: I-xxxx/Tn` zu einem Intent unter `docs/intents/` (Intent → Task → Commit).
