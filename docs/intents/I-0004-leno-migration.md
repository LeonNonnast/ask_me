---
id: I-0004
type: docs
title: 'Dokumente auf die Leno-Struktur bringen'
status: in_progress
tasks:
  - id: T1
    title: CONCEPT auf das Leno-Schema bringen, Leitideen und Entscheidungsverweise in ARCHITECTURE.md
    duties: [concept, file:ARCHITECTURE.md]
    covers: []
    status: done
  - id: T2
    title: Prüfmeldungen der Intents beheben, doppelte und veraltete Angaben in README, AGENTS und F-0001 bereinigen
    duties: [docs:docs/features/*.md]
    covers: []
    status: open
---

## Bezug und Änderung
Audit gegen die Zuständigkeit der Dokumente im Leno Guide. Nur Dokumentation, kein Verhalten im Code. Prüfung: `leno validate` ohne Meldungen.
