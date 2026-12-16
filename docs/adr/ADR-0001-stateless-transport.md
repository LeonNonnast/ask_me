# ADR-0001 – Zustandsloser Connector, Rückweg über den Client

Entscheidungsstatus: angenommen · Datum: 2026-12-14

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. Status: vorgeschlagen, angenommen,
abgelehnt oder ersetzt (mit Verweis auf das neue ADR). Wer entschieden hat, in Klammern. -->

## Entscheidungsfrage und Kontext
`leno ask` (leno_plugin, ADR-0009 dort) zeigt Fragebögen über einen lokalen Server auf 127.0.0.1 und blockiert, bis abgesendet ist. Als öffentlicher MCP-Connector geht das nicht: Ein Werkzeugaufruf darf nicht minutenlang blockieren, und der Server kann dem Agenten nichts von sich aus schicken. Zu entscheiden: wie die Antworten zurück in den Chat kommen und wie viel State der Server dafür hält. Ausgearbeitet im Konzept „leno ask als MCP-Connector“ (Claude Doc, 2026-12-14).

## Erwogene Alternativen
- **A – MCP App:** Die Oberfläche läuft im Chat (`ui://ask-me/wizard.html`, `text/html;profile=mcp-app`), bekommt den Fragebogen per `ui/notifications/tool-input` und schickt die Antworten per `ui/message` als Nachricht des Menschen. Kein State.
- **B – lokaler Server über stdio:** wie heute in leno; gehört nach leno_plugin, nicht in den gehosteten Dienst.
- **C – Elicitation (Form-Modus):** flache Formulare des Clients, ohne Kontext-Panel und Empfehlung.
- **D – Link mit Fragebogen im Fragment + Kopieren:** `/ask#v1.<deflate+base64url>.<crc32>`. Der Browser schickt das Fragment nie an den Server; der Mensch kopiert einen Antwortblock in den Chat. Kein State.
- **E – verschlüsselter Briefkasten:** Chiffrat im RAM, gelöscht beim Abholen, höchstens 30 Minuten. Kurze Links, kein Kopieren, aber State und ein Abhol-Werkzeug.
- **Datenbank (Railway):** nur für E nötig, und auch dort reicht RAM.

## Entscheidung und Gründe
Gebaut werden **A als Hauptweg und D als Rückfall**, ohne Datenbank (Leon, 2026-12-14: „Wizard eine Frage je Seite“, „A primär, D Fallback, E nur wenn billig, keine DB ohne Not“). Beide Wege kommen ohne State aus; die Antworten erreichen den Server nie. E bleibt offen, bis Kopieren im Alltag stört; C, bis ein wichtiger Client keine Apps kann.

Wie der Server ohne State weiß, ob der Client Apps kann: Bei `initialize` meldet der Client `capabilities.extensions["io.modelcontextprotocol/ui"].mimeTypes`. Der Server schreibt das Ergebnis in die Kennung `Mcp-Session-Id` (`app.<zufall>` oder `plain.<zufall>`), die der Client bei jeder Anfrage zurückschickt. Ohne Kennung nennt `ask` beide Wege. Der Agent kann mit `delivery: "link"` den Link erzwingen.

Die Seite ist für alle Fragebögen dieselbe (`internal/ask/page.html`, Modus `app` oder `link`). Sie hat keinen Netzzugriff: als App ohne CSP-Ausnahmen (`connectDomains`, `resourceDomains` leer), unter `/ask` mit `connect-src 'none'`.

## Folgen und Neubewertung
- Werkzeuge: `ask`, `ask_schema`, `ask_check` – alle `readOnlyHint`. `ask_check_answers` gab es zuerst auch; entfernt mit [ADR-0003](ADR-0003-answers-never-reach-server.md).
- Claude nimmt per `ui/message` höchstens 8.000 Zeichen an. Die Seite schickt Zusammenfassung und kompaktes JSON; wird es zu lang, nur das JSON, sonst einen Hinweis und die vollständigen Antworten per `ui/update-model-context`.
- Der Link kann lang werden (1–4 KB für übliche Fragebögen); das Modell muss ihn unverändert ausgeben. Die Prüfsumme erkennt Fehler, verhindert sie aber nicht.
- Neu bewerten, wenn Kopieren im Alltag stört (dann E), wenn Claude `ui/message` anders behandelt als erwartet oder wenn die Protokollversion 2026-07-28 (ohne `initialize`) die Kennung ablöst.
