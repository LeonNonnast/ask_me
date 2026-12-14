# Konzept: ask me

## Problem
Agenten stellen offene Fragen als Fließtext: eine Liste von Punkten, ohne Hintergrund, ohne Auswahl. Der Mensch antwortet aus dem Gedächtnis, vergisst Punkte oder beantwortet sie ungenau. Die Werkzeuge der Clients zum Fragen sind knapp (wenige Fragen, kurze Antworten, kein Kontext).

## Lösung
Ein MCP-Connector mit einem Werkzeug: Der Agent schickt einen Fragebogen (`leno.ask/1`), der Mensch beantwortet ihn in einem Wizard – eine Frage je Seite, Hintergrund hinter „?“, Übersicht vor dem Absenden –, und der Agent bekommt die Antworten in fester Form (`leno.ask.answers/1`) zurück.

## Haltung
- **Der Server ist eine reine Funktion.** Er prüft den Fragebogen und liefert eine statische Seite. Er speichert nichts, kennt keine Konten und sieht die Antworten nicht.
- **Die Antworten laufen über den Client.** In der MCP App schickt das Formular sie per `ui/message` in den Chat; über den Link kopiert der Mensch sie selbst und sieht dabei, was er weitergibt.
- **Offener Code.** Nur so ist „wir sehen nichts“ prüfbar.
- **Ruhe statt Dashboard.** Die Oberfläche lenkt nicht ab; sie hilft beim Entscheiden.

## Wege
Welche Wege es gibt und warum: [ADR-0001](docs/adr/ADR-0001-stateless-transport.md). Erweiterung des Schemas um `range`: [ADR-0002](docs/adr/ADR-0002-range-kind.md). Verhalten und Akzeptanzkriterien: [F-0001](docs/features/F-0001-questionnaire-connector.md).

## Nicht dazu
Fragebögen speichern oder auswerten, Konten, Umfragen an viele Personen, Analyse.
