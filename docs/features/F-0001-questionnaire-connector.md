---
id: F-0001
---
# Feature: Fragebogen-Connector

## Verhalten und Nutzen
Als jemand, dem ein Agent in Claude Fragen stellt, beantworte ich sie in einem ruhigen Formular direkt im Chat statt im Fließtext: eine Frage je Seite, mit dem Hintergrund, den ich zum Entscheiden brauche, und einer Übersicht vor dem Absenden. Die Antworten landen als Nachricht im Chat, und der Agent arbeitet damit weiter. Die Antworten erreichen den Server von ask me nie; die Fragen sieht er zur Prüfung. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md).

## Umfang und Grenzen
- MCP-Server unter `/mcp` (Streamable HTTP, zustandslos, ohne Anmeldung) mit `ask`, `ask_schema`, `ask_check` ([ADR-0001](../adr/ADR-0001-stateless-transport.md)); kein Werkzeug nimmt Antworten an ([ADR-0003](../adr/ADR-0003-answers-never-reach-server.md)).
- Schema `leno.ask/1` mit den Arten aus leno_plugin und `range` ([ADR-0002](../adr/ADR-0002-range-kind.md)); „Andere Antwort“ und Notiz je Frage.
- Weg A: MCP App im Chat, Antworten per `ui/message`. Weg D: Link `/ask#…`, Antworten zum Kopieren.
- Ruhiges Design (Papierweiß, Tinte, Graphit, eine serifenlose Schrift, Geist), hell und dunkel nach Client bzw. System.

Nicht dazu: Speichern, Konten, mehrere Personen, Briefkasten (Weg E), Elicitation (Weg C).

## Akzeptanzkriterien
- AC-01: `ask` mit einem gültigen Fragebogen liefert in einem Client mit MCP Apps den Hinweis auf das Formular und keinen Link; ohne Apps einen Link `/ask#v1.…`.
- AC-02: Ein ungültiger Fragebogen liefert `isError` mit Fundstellen (z. B. `steps[0].questions[1].context.why fehlt`).
- AC-03: Die App zeigt den Fragebogen aus `ui/notifications/tool-input` und schickt nach dem Absenden eine Nachricht mit Zusammenfassung und `leno.ask.answers/1` per `ui/message`.
- AC-04: Die Linkseite entpackt den Fragebogen aus dem Fragment, prüft die Prüfsumme und zeigt nach dem Absenden einen geprüften Antwortblock zum Kopieren; seine Kopfzeile nennt die Prüfsumme, die auch `ask` zurückgibt.
- AC-05: `range` prüft Grenzen, Raster und von ≤ bis; die Antwort trägt `from`, `to` und eine Beschriftung mit Einheit.
- AC-06: Die Seite enthält keinen Netzzugriff (kein `fetch`, keine externen Adressen); `/ask` sendet `connect-src 'none'`.
- AC-07: Der Server speichert nichts und protokolliert nur Methode, Pfad, Status und Dauer.
- AC-08: Kein Werkzeug nimmt Antworten an; `tools/call` mit `ask_check_answers` ist ein Fehler.
- AC-09: `/healthz`, `serverInfo.version` und die Fußzeile der Seiten nennen den Commit, der live läuft.
- AC-10: Jedes Werkzeug sendet `readOnlyHint`, `destructiveHint` und `openWorldHint` ausdrücklich; die Oberfläche nennt ihre Widget-Domain (`openai/widgetDomain`).
- AC-11: `/.well-known/openai-apps-challenge` liefert den Wert von `ASK_OPENAI_APPS_CHALLENGE` als Klartext, ohne Wert 404.
- AC-12: Datenschutz, Nutzungsbedingungen und Support sind öffentlich erreichbar und in der Fußzeile verlinkt.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Client zeigt kein Formular, obwohl er Apps meldet | Agent ruft `ask` mit `delivery: "link"` |
| Antworten länger als 8.000 Zeichen | Nachricht nur mit JSON; reicht das nicht, Hinweis und Antworten per `ui/update-model-context` |
| Link beim Abschreiben verändert | Seite meldet „Prüfsumme passt nicht“ |
| Chat lehnt `ui/message` ab | Seite zeigt den Antwortblock zum Kopieren |
| Viele Anfragen von einer Adresse | 429 nach dem Ratenlimit (Standard 120 je Minute) |

## Verweise und offene Fachfragen
- Intents: [I-0001](../intents/I-0001-connector.md), [I-0003](../intents/I-0003-chatgpt-plugin.md).
- Offen: wie Claude `ui/message` beim ersten Mal bestätigen lässt; ob `ui/update-model-context` unterstützt wird; Einreichung im Claude-Directory (Screenshots, Icon).
