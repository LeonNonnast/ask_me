---
id: I-0001
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Fragebogen-Connector bauen und auf Railway betreiben'
status: review               # planned | in_progress | review | done | cancelled
feature: F-0001
taskflow_ref:
tasks:
  - id: T1
    title: Prüfung und Seite aus leno_plugin übernehmen, range ergänzen, ruhiges Design
    duties: [code, test]
    covers: [AC-04, AC-05, AC-06]
    status: done
  - id: T2
    title: Zustandsloser MCP-Server mit ask, ask_schema, ask_check, ask_check_answers und UI-Resource
    duties: [code, test]
    covers: [AC-01, AC-02, AC-03, AC-07]
    status: done
  - id: T3
    title: Startseite, Datenschutz, Dockerfile, Betrieb auf Railway
    duties: [code, docs]
    covers: [AC-07]
    status: done
  - id: T4
    title: Landing Page mit Doku, Vertrauen, Impressum und Datenschutz nach dem Vorbild von taskflow-hub
    duties: [code, docs, test]
    covers: [AC-06, AC-07]
    status: done
  - id: T5
    title: Startseite als Geschichte (GSAP, beim Scrollen), Texte für Nutzer, IT und Legal, eigene Schriften Newsreader und Inter ohne Drittanbieter
    duties: [code, docs, test]
    covers: [AC-06, AC-07]
    status: done
  - id: T6
    title: Schrift Geist statt Newsreader und Inter; Geschichte zeigt Einleitung, Hintergrund hinter „?“, Glossar und Bestätigen
    duties: [code, docs, test]
    covers: [AC-06, AC-07]
    status: done
  - id: T7
    title: Logo √(?)² als Favicon, Icon-URL (/logo.png, /logo.svg), animiert auf der Startseite und in der Fragebogen-Seite
    duties: [code, test]
    covers: [AC-06, AC-07]
    status: done
  - id: T8
    title: Logo-Animation der Startseite ruhiger: Kachel kommt, kein Flackern, kein Punkt vor dem Haken
    duties: [code]
    covers: [AC-06]
    status: review
---

## Bezug und Änderung
[F-0001](../features/F-0001-questionnaire-connector.md), Entscheidungen in [ADR-0001](../adr/ADR-0001-stateless-transport.md) und [ADR-0002](../adr/ADR-0002-range-kind.md). Ausgangspunkt ist `leno ask` aus leno_plugin (cli/internal/ask): Prüfung und Seite werden übernommen; neu sind der Transport (MCP App und Link statt lokalem Port), die Art `range` und das ruhige Design aus dem Entwurf „beispiel-wizard-ruhig“.
