---
id: I-0003
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'ChatGPT-Plugin einreichbar machen: Domain-Nachweis, Nutzungsbedingungen, Support'
status: review               # planned | in_progress | review | done | cancelled
feature: F-0001
taskflow_ref:
tasks:
  - id: T1
    title: Domain-Nachweis, Widget-Domain, Test der Werkzeug-Angaben, Seiten für Nutzungsbedingungen und Support
    duties: [code, test, docs]
    covers: [AC-10, AC-11, AC-12]
    status: done
---

## Bezug und Änderung
[F-0001](../features/F-0001-questionnaire-connector.md), AC-10 bis AC-12. Anlass: Einreichung als ChatGPT-Plugin. Ohne Konten gibt es weiter keine Anmeldung, kein OAuth und keinen Prüfer-Login.
