# ask me

Ein offener MCP-Connector, mit dem dein Agent dir Fragen in Ruhe stellt: eine Frage je Seite, Hintergrund hinter „?“, Übersicht vor dem Absenden. Die Antworten landen als Nachricht im Chat. Der Server speichert nichts, kennt keine Konten, und die Antworten erreichen ihn nie. Die Fragen sieht er kurz zur Prüfung; wer auch das nicht will, betreibt ask me selbst ([was wir sehen und was nicht](https://ask.nonnast.dev/vertrauen)).

Gehostet: https://ask.nonnast.dev · Konzept: [CONCEPT.md](CONCEPT.md) · Architektur: [ARCHITECTURE.md](ARCHITECTURE.md) · Entscheidungen: [docs/adr](docs/adr)

## Einrichten in Claude

*Einstellungen → Connectors → Eigenen Connector hinzufügen*, Adresse:

```
https://ask.nonnast.dev/mcp
```

Keine Anmeldung. Danach nutzt der Agent das Werkzeug `ask`.

## Werkzeuge

| Werkzeug | Zweck |
| --- | --- |
| `ask` | Fragebogen `leno.ask/1` prüfen und zeigen: als Formular im Chat (MCP App) oder, wenn der Client das nicht kann, als Link. `delivery: "link"` erzwingt den Link. |
| `ask_schema` | Aufbau von Fragebogen und Antworten, mit Beispiel ([schema.md](internal/ask/schema.md)) |
| `ask_check` | Fragebogen nur prüfen, Fehler mit Fundstelle |

Fragearten: `single`, `multi`, `line`, `text`, `confirm`, `scale`, `range` (von–bis); dazu „Andere Antwort“, Notiz je Frage und Bedingungen. Das Format stammt aus `leno ask` in leno_plugin.

## Wie die Antworten zurückkommen

- **Im Chat (MCP App):** Das Formular schickt die Antworten per `ui/message` als deine Nachricht in den Chat. Die Seite hat keinen Netzzugriff, auch nicht zu diesem Server.
- **Per Link:** `/ask#v1.…` – der Fragebogen steht hinter „#“, und diesen Teil schickt der Browser nie an einen Server. Nach dem Absenden kopierst du einen Antwortblock in den Chat. Die Seite hat ihn schon geprüft und beschriftet; seine Kopfzeile nennt die Prüfsumme des Fragebogens.

Kein Werkzeug nimmt Antworten an ([ADR-0003](docs/adr/ADR-0003-answers-never-reach-server.md)).

Welcher Commit live läuft, nennt `/healthz` (und die Fußzeile der Seiten). Was protokolliert wird und was nicht: [Vertrauen und Sicherheit](https://ask.nonnast.dev/vertrauen), [Datenschutz](https://ask.nonnast.dev/datenschutz).

## Selbst betreiben

```bash
go run ./cmd/askme              # http://localhost:8080
docker build -t askme . && docker run -p 8080:8080 askme
```

Umgebung: `PORT` (8080), `RAILWAY_GIT_COMMIT_SHA` (Commit für `/healthz`, falls nicht per `-X main.commit=…` eingebaut), `ASK_PUBLIC_URL` (öffentliche Adresse für Links, sonst aus der Anfrage), `ASK_RATE_PER_MINUTE` (Anfragen je IP an `/mcp`, Standard 120, `0` aus), `ASK_OPENAI_APPS_CHALLENGE` (Token aus dem OpenAI-Dashboard für `/.well-known/openai-apps-challenge`; leer: 404). Nur Go-Standardbibliothek; keine Datenbank.

## Entwickeln

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

Arbeitsweise und Konventionen: [AGENTS.md](AGENTS.md).

## Lizenz

MIT
