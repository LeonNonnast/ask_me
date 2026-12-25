# ask me – Architektur

## Leitideen
- Der Server ist eine reine Funktion: Er prüft den Fragebogen und liefert eine statische Seite, speichert nichts und kennt keine Konten; die Fragen sieht er zur Prüfung im Klartext.
- Die Antworten laufen über den Client und erreichen den Server nie: in der MCP App per `ui/message` in den Chat, über den Link als Block, den der Mensch selbst kopiert und dabei sieht; kein Werkzeug nimmt sie an.
- Die Seite hat keinen Netzzugriff, und nichts kommt von fremden Servern: Schriften und Skripte liefert ask me von der eigenen Adresse.

## Qualitätsziele
- Prüfbarkeit der Aussagen zum Datenschutz: Offener Code und der genannte Live-Commit machen „wir sehen keine Antworten“ prüfbar, aber nicht beweisbar: Seite und Sicherheitsregeln liefert der Betreiber aus.

## Entscheidungen
- [ADR-0001](docs/adr/ADR-0001-stateless-transport.md) – Zustandsloser Connector, Rückweg über den Client
- [ADR-0002](docs/adr/ADR-0002-range-kind.md) – Fragenart `range` (von–bis)
- [ADR-0003](docs/adr/ADR-0003-answers-never-reach-server.md) – Antworten erreichen den Server nie
