# ADR-0003 – Antworten erreichen den Server nie

Entscheidungsstatus: angenommen · Datum: 2026-12-16

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. -->

## Entscheidungsfrage und Kontext
Leon fragte, ob ask me „Zero Knowledge“ ist. Eine Prüfung zeigte: Die Fragen sieht der Server bei jedem `ask` im Klartext, die Antworten im Chat-Formular nie. Über `ask_check_answers` kamen aber auch Antworten im Klartext an, und beim Link-Weg empfahl `ask` diesen Aufruf sogar. README, Konzept und Startseite sagten dagegen ohne Ausnahme, der Server sehe keine Antworten.

## Erwogene Alternativen
- **Aussagen einschränken, Werkzeug behalten:** ehrlich, aber die Ausnahme bleibt und ist schwer zu erklären.
- **`ask_check_answers` entfernen, die Seite prüft:** Die Seite lässt nur gültige Antworten absenden (Pflichtfragen, Bedingungen) und schreibt die Beschriftungen selbst in den Block; die Kopfzeile nennt die Prüfsumme des Fragebogens. Was fehlt, ist nur die Nachprüfung von Hand geänderter Blöcke.
- **Ende-zu-Ende-Verschlüsselung der Fragen:** geht bei einem gehosteten MCP-Werkzeug nicht, weil der Schlüssel in denselben Argumenten stünde, die beim Server ankommen.

## Entscheidung
`ask_check_answers` wird entfernt; kein Werkzeug nimmt Antworten an (Test `TestNoAnswersToServer`). `ask` nennt beim Link-Weg die Prüfsumme, die der Agent mit der Kopfzeile des Antwortblocks vergleicht. Der Server nennt den Commit, der live läuft (`/healthz`, `serverInfo.version`, Fußzeile). Die Seiten sagen offen, dass ask me kein Zero-Knowledge-Dienst ist und dass Selbstbetrieb der Weg ist, wenn auch die Fragen nicht zu einem fremden Server sollen.

## Folgen und Neubewertung
- Von Hand geänderte Antwortblöcke prüft niemand mehr maschinell; der Agent liest sie wie jede Nachricht. `Form.Answers` bleibt im Paket `internal/ask`, weil `leno ask` in leno_plugin dieselbe Prüfung nutzt.
- Clients, die `ask_check_answers` aufrufen, bekommen einen JSON-RPC-Fehler „unbekanntes Werkzeug“.
- Der Commit ist eine Angabe des Betreibers, kein Beweis. Neu bewerten, wenn es für MCP-Server überprüfbare Builds oder Attestierungen gibt.
