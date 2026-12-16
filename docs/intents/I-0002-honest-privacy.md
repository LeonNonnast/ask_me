---
id: I-0002
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Datenschutz-Aussagen ehrlich machen: keine Antworten an den Server, Live-Commit sichtbar'
status: review               # planned | in_progress | review | done | cancelled
feature: F-0001
taskflow_ref:
tasks:
  - id: T1
    title: ask_check_answers entfernen, Prüfsumme im Link-Weg nennen, Live-Commit in /healthz, serverInfo und Fußzeile, Wording auf Seiten, README und Konzept
    duties: [code, test, docs]
    covers: [AC-04, AC-07, AC-08, AC-09]
    status: review
---

## Bezug und Änderung
[F-0001](../features/F-0001-questionnaire-connector.md), Entscheidung in [ADR-0003](../adr/ADR-0003-answers-never-reach-server.md). Anlass: Prüfung, ob ask me „Zero Knowledge“ ist. Ergebnis: nein; die Fragen sieht der Server, die Antworten kamen über `ask_check_answers` an. Jetzt erreichen Antworten den Server nie, und die Seiten sagen offen, wo man dem Betreiber vertraut.
