# ask me

Ein offener MCP-Connector, mit dem dein Agent dir Fragen in Ruhe stellt: eine Frage je Seite, Hintergrund hinter „?“, Übersicht vor dem Absenden. Die Antworten landen als Nachricht im Chat. Der Server speichert nichts, kennt keine Konten und sieht die Antworten nicht.

Gehostet: https://ask.nonnast.dev · Konzept: [CONCEPT.md](CONCEPT.md) · Entscheidungen: [docs/adr](docs/adr)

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
| `ask_check_answers` | eingefügte Antworten gegen den Fragebogen prüfen und ordnen |

Fragearten: `single`, `multi`, `line`, `text`, `confirm`, `scale`, `range` (von–bis); dazu „Andere Antwort“, Notiz je Frage und Bedingungen. Das Format stammt aus `leno ask` in leno_plugin.

## Wie die Antworten zurückkommen

- **Im Chat (MCP App):** Das Formular schickt die Antworten per `ui/message` als deine Nachricht in den Chat. Die Seite hat keinen Netzzugriff, auch nicht zu diesem Server.
- **Per Link:** `/ask#v1.…` – der Fragebogen steht hinter „#“, und diesen Teil schickt der Browser nie an einen Server. Nach dem Absenden kopierst du einen Antwortblock in den Chat.

Was protokolliert wird und was nicht: [Vertrauen und Sicherheit](https://ask.nonnast.dev/vertrauen), [Datenschutz](https://ask.nonnast.dev/datenschutz).

## Selbst betreiben

```bash
go run ./cmd/askme              # http://localhost:8080
docker build -t askme . && docker run -p 8080:8080 askme
```

Umgebung: `PORT` (8080), `ASK_PUBLIC_URL` (öffentliche Adresse für Links, sonst aus der Anfrage), `ASK_RATE_PER_MINUTE` (Anfragen je IP an `/mcp`, Standard 120, `0` aus). Nur Go-Standardbibliothek; keine Datenbank.

## Entwickeln

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

Arbeitsweise und Konventionen: [AGENTS.md](AGENTS.md).

## Lizenz

MIT
