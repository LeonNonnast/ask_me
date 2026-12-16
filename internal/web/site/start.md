# ask me einrichten – Anleitung für KI-Assistenten

ask me ist ein MCP-Connector, mit dem du dem Menschen einen Fragebogen als ruhigen Wizard zeigst: eine Frage je Seite, Kontext hinter „?“, Übersicht vor dem Absenden. Die Antworten kommen als nächste Nachricht des Menschen zurück. Diese Seite ist für dich, den Assistenten.

- MCP-Server: {{.MCP}} (Streamable HTTP)
- Anmeldung: keine
- Name der Verbindung: `ask-me`

## 1. Verbindung einrichten

Ist ask me schon verbunden (Werkzeuge `ask` und `ask_schema` sind da), gehe zu Schritt 2.

### Claude Code

```text
claude mcp add --transport http --scope user ask-me {{.MCP}}
```

Danach Claude Code neu starten (`claude --continue` setzt die Sitzung fort). Claude Code zeigt keine Formulare; `ask` liefert dort einen Link für den Browser.

### Codex

```text
codex mcp add ask-me --url {{.MCP}}
```

Danach eine neue Sitzung starten.

### Claude (claude.ai und Desktop)

Du kannst den Connector nicht selbst anlegen. Bitte den Menschen: Einstellungen → Connectors → „Eigenen Connector hinzufügen“, Name `ask me`, Adresse `{{.MCP}}`, dann im Chat unter „+“ → Connectors einschalten.

### Andere Clients

Trage `{{.MCP}}` als MCP-Server mit Streamable HTTP ein. Keine Anmeldung.

## 2. Einen Fragebogen stellen

1. Lies einmal `ask_schema`. Dort stehen Aufbau, Fragearten und ein vollständiges Beispiel.
2. Nutze `ask`, wenn du mehr als drei Fragen hast, Freitext neben Auswahl brauchst, Fragen von früheren Antworten abhängen oder der Mensch Hintergrund zum Entscheiden braucht. Eine einzelne kurze Rückfrage stellst du weiter im Text.
3. Jede Frage braucht `context.why`. Gib Empfehlungen (`recommended: true`) und Folgen (`consequence`) an, wenn du sie kennst.
4. Nach `ask` wartest du. Die Antworten kommen als nächste Nachricht (`leno.ask.answers/1`). Stelle die Fragen nicht noch einmal im Text.
5. Erscheint beim Menschen kein Formular, rufe `ask` mit `delivery: "link"` auf und gib den Link unverändert weiter. Fügt der Mensch danach einen Antwortblock ein, ist er schon von der Seite geprüft; vergleiche nur die Prüfsumme in der Kopfzeile mit der aus `ask`. Schick Antworten nie an ask me zurück.

## 3. Datenschutz

Der Server speichert weder Fragen noch Antworten und hat keine Konten. Antworten erreichen ihn nie. Die Fragen sieht er zur Prüfung im Klartext: Schreib keine Geheimnisse, Zugangsdaten oder vertraulichen Details in Fragebögen. Details: {{.Base}}/vertrauen
