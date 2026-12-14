# ADR-0002 – Fragenart range (von–bis)

Entscheidungsstatus: angenommen · Datum: 2026-12-14

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. -->

## Entscheidungsfrage und Kontext
Spannen wie ein Budget von 40 bis 120 € oder 3 bis 5 Tage ließen sich in `leno.ask/1` nur mit zwei Fragen (`scale` oder `line`) abbilden. Leon wünscht eine eigene Art.

## Erwogene Alternativen
- **Zwei Fragen:** kein neues Schema, aber umständlich und ohne Prüfung von von ≤ bis.
- **`scale` mit `range: true`:** vermischt zwei Bedeutungen in einer Art.
- **Neue Art `range`:** eigene Prüfung, eigene Antwortform, erweitert das Schema, ohne es zu brechen.

## Entscheidung und Gründe
Neue Art **`range`** (Leon, 2026-12-14): Felder `min`, `max` (Zahlen, auch mit Komma), optional `step` (Standard 1) und `unit`. Antwort `{"value": {"from": 40, "to": 120}, "label": "40–120 €"}`. Beide Grenzen liegen in `min`–`max` und auf dem Raster von `step`; `from` ≤ `to`. Bedingungen (`show_if`) auf eine `range`-Frage gibt es nicht, weil Vergleiche auf Spannen kein klares Gleich kennen.

## Folgen und Neubewertung
- `leno.ask/1` bleibt gültig; ältere Fragebögen ändern sich nicht. leno_plugin sollte `range` übernehmen, damit beide Seiten dasselbe Schema sprechen.
- Die Seite zeigt zwei Regler mit Zahlenfeldern; die Prüfung steht in `internal/ask`.
- Neu bewerten, wenn Datum oder einzelne Zahl gebraucht werden (`date`, `number`, im Konzept vorgeschlagen).
