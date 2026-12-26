# Acceptance criteria and verification plan

The implementation is in progress. See IMPLEMENTATION_REPORT.md for current case status, environment, evidence, failures and NOT RUN items. A = automated (fake native backend or pure code where appropriate); M = manual on target Intel Mac. Some cases require both. Record PASS / FAIL / NOT RUN, date, tested version, environment, evidence and deviations. Do not mark hardware tests passed from a mock.

## Product behavior

| ID | Requirement | Scenario and expected result | Method |
|---|---|---|---|
| AC-01 | FR-01, FR-09 | Fresh preferences: Toggle, auto-play on, topmost off; primary action starts capture; release leaves it running; next activation stops and plays once. | A+M |
| AC-02 | FR-01, FR-08 | Hold Space in Toggle mode past keyboard repeat delay; exactly one activation occurs until physical release and next press. Test mouse and keyboard separately. | A+M |
| AC-03 | FR-02 | Select Hold; press and speak, release stops; another press starts a new attempt. Same behavior for mouse and Space. | A+M |
| AC-04 | FR-02 | Hold then switch windows, release outside button, or simulate lost/canceled gesture; capture stops safely and focus loss does not auto-play. Foreign input source cannot stop an owned gesture. | A+M |
| AC-05 | FR-02, FR-09 | Attempt to change mode mid-capture; change is rejected/disabled; later change works and persists. Toggle capture continues on ordinary focus loss. | A+M |
| AC-06 | FR-03, FR-04 | Stop after speech; only newest completed PCM is retained, duration is correct, app plays it once if enabled. Turn auto-play off and verify silent stop and manual replay. | A+M |
| AC-07 | FR-03, FR-10 | Start capture with injected failure after prior valid recording; prior recording remains replayable. Simulate active capture interruption; usable complete frames retained, error visible, no auto-play. | A+M |
| AC-08 | FR-03 | Stop empty capture; no replay/export allowed. Simulate 10-minute cap using fake input; capture stops at cap, normal auto-play applies; held input cannot restart without new activation. Confirm real cap with a long run. | A+M |
| AC-09 | FR-04, FR-05 | Start new capture mid-playback; playback stops first; no concurrent microphone/playback session. Replay mid-playback restarts; natural end and manual stop retain data. Listen for truncated tail. | A+M |
| AC-10 | FR-05, FR-10 | Inject playback failure; app returns to Ready with valid recording and can retry. Empty state disables playback. | A+M |
| AC-11 | FR-06 | Save known PCM buffer; parse RIFF/WAVE header and verify channel count, format, sample rate, size, frame alignment and exact sample bytes. Play exported WAV in an independent player. | A+M |
| AC-12 | FR-06 | Open the local destination/filename selection flow during playback; playback continues or finishes naturally. Cancel at either step: no output created, recording unchanged. Save twice to different files: recording remains replayable. | A+M |
| AC-13 | FR-06 | Existing file: decline overwrite and verify unchanged; accept and verify valid WAV. Inject short write/close error and verify error, retry possible, original destination not silently destroyed, staging cleaned or residual reported. | A+M |
| AC-14 | FR-06, FR-08 | Save while capturing/starting/stopping unavailable; modal save prevents conflicting shortcuts. Escape closes dialog without discarding. | A+M |
| AC-15 | FR-07 | Discard while Ready or Playing returns Empty and stops playback. Saved files remain unchanged. Quit while recording, playing or exporting safely cleans up and leaves no unsaved audio on next launch. | A+M |
| AC-16 | FR-08 | Main-window shortcuts match buttons; focus in another app does not trigger actions. Verify status, duration, disabled states, keyboard navigation and accessible control labels. | A+M |
| AC-17 | FR-09 | Change settings, quit/relaunch, verify exact values. Inject invalid/missing preferences and verify defaults. Toggle topmost and check ordinary window stacking after any clearly disclosed reopen/restart. | A+M |
| AC-18 | FR-10 | Fresh permission state: request mic on first recording attempt; allow and record. Repeat after denial: helpful error and no false Recording state; grant permission in System Settings and retry. | M |
| AC-19 | FR-10 | Simulate absent default input/output and device interruption; no crash; clear recovery instructions and safe state. Test actual device removal where practical. | A+M |

## Non-functional and deployment

| ID | Requirement | Scenario and expected result | Method |
|---|---|---|---|
| AC-20 | NFR-01 | Review all app-controlled write paths and observe filesystem activity across record/play/replay/discard/quit without Save. Only settings/app metadata may persist; no routine audio writes or audio logs. Check explicit export is the only intentional audio-write path. | A+M |
| AC-21 | NFR-02 | Run with network unavailable; all features work. Review dependencies and monitor app network activity; no app-initiated calls required for operation. | A+M |
| AC-22 | NFR-03 | Build/package on Intel macOS; verify x86_64 binary, valid Info.plist, stable ID and microphone description; launch installed .app in Finder/Spotlight without developer runtime on PATH. Inspect linked dependencies; verify target OS and signing status. | M |
| AC-23 | NFR-04 | Observe UI responsiveness during record/play/save. Measure start/stop timings after permission; report sample size and observed timings against proposed 500 ms target, noting exclusions. | M |
| AC-24 | NFR-05 | Run race-enabled tests for eligible packages; stress duplicate/rapid commands, stale callbacks, export vs playback and shutdown with fakes. Native: 20 consecutive record/play/re-record cycles plus cap test; no crash, stuck active indicator, or growing retained audio history. | A+M |
| AC-25 | NFR-06 | Perform complete loop with only one primary button; no save dialog or required file management. Test light/dark readability and keyboard access on target OS. | M |

## Release gate

- All mandatory requirements implemented and applicable acceptance cases PASS; any SHOULD deviation explicitly recorded and reviewed. Provisional target misses recorded, not silently waived.
- Go tests, race tests where supported, and static checks pass, or limitations are explicitly recorded with alternative evidence. Native integration cannot be signed off without actual Intel macOS results.
- No unapproved scope additions. No open critical privacy, state, permission, export integrity, or native launch defect.
- Deliver `.app`, reproducible build instructions, version/dependency record, and acceptance evidence. Report NOT RUN cases as blockers to full release rather than passing them by inference.
