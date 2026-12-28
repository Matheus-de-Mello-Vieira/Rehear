# Implementation milestones

Status: T00, T02 and T06 completed. T01 has strong native feasibility evidence but remains open for missing-device checks. T03–T05 and T07 have implementation portions, with remaining native and failure verification in IMPLEMENTATION_REPORT.md. T08 release acceptance is pending. Task completion does not replace the acceptance gate.

- [x] T00 — Review baseline. Resolve or acknowledge provisional decisions in SPEC.md; identify target OS, stable app/bundle ID, module name and local distribution intent. Inspect existing repository if applicable; do not overwrite unrelated work. (All requirements)
- [ ] T01 — Native feasibility. Run DESIGN.md §7 spike; pin dependency/tool versions and record build/permission/input/topmost/save semantics. If native hardware unavailable, mark those checks NOT RUN, then continue only with safe platform-independent work. (FR-02, FR-06, FR-09, FR-10, NFR-03; AC-04, AC-13, AC-17–19, AC-22)
- [x] T02 — Pure controller and input state. Implement serialized commands, generation guards, mode interpretation, cap/empty/interruption policies, and fake backend tests. (FR-01–05, FR-07–10; AC-01–10, AC-15–16, AC-24)
- [ ] T03 — Native audio adapter. Capture/playback with Malgo, bounded buffers, device cleanup, completion events, failure handling and native smoke tests. No overlapping device activity. (FR-03–05, FR-07, FR-10, NFR-01/04/05; AC-06–10, AC-18–20, AC-23–24)
- [ ] T04 — Minimal Fyne UI. Primary button, status/duration, shortcuts, Replay/Stop/Discard, settings, safe UI dispatch and focus handling. (FR-01/02/05/07–10, NFR-06; AC-01–05, AC-09, AC-15–19, AC-25)
- [ ] T05 — WAV export. Write and test PCM encoder; implement local chooser, explicit overwrite, safe failure/cleanup and modal command gating. (FR-06, NFR-01; AC-11–14, AC-20)
- [x] T06 — Preferences and topmost. Persist validated defaults, implement supported topmost behavior with explicit restart/reopen notice if needed. (FR-09; AC-17)
- [ ] T07 — Reproducible package. Stable metadata, plist authorization description, signing/entitlements as needed, build and install commands, verify actual binary/link dependencies and launch. (FR-10, NFR-02/03; AC-18, AC-21–22)
- [ ] T08 — Release verification. Run acceptance plan; capture evidence, exact commands and environment, check privacy, stress cycles, errors and UX. Fix failures or report blockers. (AC-01–25)

## Deliverables

Go source and tests, pinned modules, reproducible package/install targets, app metadata and permission configuration, concise build instructions, packaged `.app` on target Mac, and an acceptance report with actual results. No artifact is considered implemented merely because a task or test has been written.
