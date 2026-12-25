# Konzept: ask me

## Vision
Wer mit Agenten arbeitet, beantwortet ihre Fragen in Ruhe und mit dem Hintergrund, den die Entscheidung braucht (Annahme, aus README und [F-0001](docs/features/F-0001-questionnaire-connector.md) zusammengefasst).

## Mission
ask me gibt Agenten einen offenen Weg, Menschen ihre Fragen als ruhigen Fragebogen zu stellen (Annahme, aus der README zusammengefasst).

## Problem
Agenten stellen offene Fragen als Fließtext: eine Liste von Punkten, ohne Hintergrund, ohne Auswahl. Der Mensch antwortet aus dem Gedächtnis, vergisst Punkte oder beantwortet sie ungenau. Die Werkzeuge der Clients zum Fragen sind knapp (wenige Fragen, kurze Antworten, kein Kontext).

## Ziel
Der Mensch beantwortet die Fragen eines Agenten vollständig und mit Kontext, und die Antworten landen wieder im Chat (Annahme, aus Problem und Lösungsansatz abgeleitet).

## Lösungsansatz
Der Agent schickt einen Fragebogen, der Mensch beantwortet ihn Schritt für Schritt – eine Frage je Seite, Hintergrund hinter „?“, Übersicht vor dem Absenden –, und der Agent bekommt die Antworten in fester Form zurück.

## Nutzen und Mehrwert
Gegenüber Fragen im Fließtext: Auswahl statt Erinnern, der Hintergrund steht bei der Frage, vor dem Absenden lässt sich alles prüfen, und die Antworten erreichen den Betreiber des Dienstes nie (Annahme, aus [F-0001](docs/features/F-0001-questionnaire-connector.md) zusammengefasst).

## Strategie
- **Nichts speichern, niemanden kennen.** Fragebögen werden nicht aufbewahrt, es gibt keine Konten.
- **Der Mensch gibt die Antworten selbst weiter.** Sie laufen über seinen Client und erreichen den Dienst nie.
- **Offener Code, ehrliche Grenzen.** Offener Code und der genannte Live-Stand machen „wir sehen keine Antworten“ prüfbar, aber nicht beweisbar: Seite und Sicherheitsregeln liefert der Betreiber aus. Zero Knowledge ist ask me nicht; wer auch die Fragen nicht teilen will, betreibt es selbst.
- **Ruhe statt Dashboard.** Die Oberfläche lenkt nicht ab; sie hilft beim Entscheiden.
- **Nicht dazu:** Fragebögen speichern oder auswerten, Konten, Umfragen an viele Personen, Analyse.
