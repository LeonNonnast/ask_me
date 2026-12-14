# Fragebogen leno.ask/1

Ein Fragebogen ist ein JSON-Objekt. Der Mensch sieht ihn als Wizard: eine Frage je Seite, „?“ öffnet den Kontext (Warum, Woher, Zusammenfassungen, Begriffe), am Ende eine Übersicht zum Prüfen und Ändern.

## Aufbau

- `schema`: immer `"leno.ask/1"`.
- `title`: Titel des Fragebogens.
- `intro` (optional): `summary` (worum es geht, zwei, drei Sätze) und `origin` (woher wir kommen).
- `glossary` (optional): Liste aus `{ "term", "definition" }`. Begriffe aus dem Glossar werden im Fragetext unterstrichen und erklärt.
- `steps`: Liste von Schritten `{ "id", "title", "questions": [...] }`, mindestens einer.

## Frage

- `id`: eindeutig im ganzen Fragebogen.
- `kind`: `single`, `multi`, `line`, `text`, `confirm`, `scale` oder `range`.
- `label`: die Frage. `help` (optional): ein kurzer Satz darunter.
- `required` (optional): Pflichtfrage.
- `context`: **Pflicht** ist `why` (warum gefragt wird). Optional: `origin`, `summaries` (Liste aus `{ "ref" oder "path", "text" }`, z. B. Zusammenfassung eines Dokuments, um das es geht) und `terms` (Begriffe aus `glossary`).
- `allow_note` (optional): Notizfeld zur Frage.
- `show_if` (optional): `{ "question": "<frühere id>", "equals": Wert oder Liste }`. Die Frage erscheint nur bei passender Antwort. `"other"` steht für „Andere Antwort“. Nicht auf `range`-Fragen.

Je Art:

- `single`, `multi`: `options` mit mindestens zwei Einträgen `{ "value", "label", "description"?, "consequence"?, "recommended"? }`; `allow_other` erlaubt eine eigene Antwort.
- `line` (eine Zeile), `text` (mehrere Zeilen): nur Text.
- `confirm`: Ja oder Nein.
- `scale`: ganze Zahlen `min` bis `max`, optional `labels` als Objekt (`{"1": "…", "5": "…"}`) oder Liste ab `min`.
- `range` (von–bis): Zahlen `min` und `max`, optional `step` (Standard 1) und `unit` (z. B. `"€"`, `"Tage"`).

## Antworten leno.ask.answers/1

```json
{
  "schema": "leno.ask.answers/1",
  "title": "…",
  "status": "submitted",
  "answers": {
    "format": { "value": "offsite", "label": "Offsite mit Workshop", "note": "" },
    "aktivitaeten": { "value": ["kochkurs"], "label": ["Kochkurs"], "other": "Bowling" },
    "budget": { "value": { "from": 40, "to": 120 }, "label": "40–120 €" },
    "uebernachtung": { "value": false, "label": "Nein" },
    "no_gos": { "value": null }
  }
}
```

`single` → `value` und `label`; „Andere Antwort“ → `value: null`, Text in `other`. `multi` → Listen. `confirm` → true oder false. `scale` → Zahl. `range` → `{ "from", "to" }`. `line`, `text` → Text. Ohne Antwort: `value: null`. Nicht gezeigte bedingte Fragen fehlen. `status` ist `submitted` oder `cancelled`.

## Tipps

- Jede Frage braucht ihr Warum. Kontext, den der Mensch zum Entscheiden braucht, gehört in `context.summaries`, nicht in den Fragetext.
- Empfehlungen mit `recommended: true` markieren und die Folge einer Antwort in `consequence` nennen.
- Lieber mehrere kurze Schritte als ein langer.

## Beispiel

