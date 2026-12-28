# Implementation and acceptance report — updated 2026-12-26

## Rehear rename

The user selected **Rehear** as the product name. The current source uses module, bundle and preference ID `com.matheusmv.rehear`, entry point `cmd/rehear`, and package target `dist/Rehear.app`. The icon assets, WAV filename suggestion, export staging prefix, permission guidance, window title and feasibility-spike identity also use Rehear. The prior Echo build 2 observations below remain historical evidence for the implementation before the rename; they do not establish that the new bundle has passed native microphone, permission, playback or preference checks. The new preference ID starts with defaults rather than reading the former Echo preference store. The old `dist/Echo.app` remains untouched for comparison.

`GOCACHE=/private/tmp/echo-go-cache make package` passed for Rehear, including `codesign --verify`, `plutil -lint` and x86_64 `file` checks. Its plist reports bundle ID `com.matheusmv.rehear`, name `Rehear`, build 3 and minimum macOS 26.0. `otool -L` lists macOS system libraries/frameworks. The linker repeated the existing duplicate `-lobjc` warning. The package has not undergone interactive microphone or playback testing.

`GOCACHE=/private/tmp/echo-go-cache make test` and `make check` passed after the rename: Go tests, race tests and vet completed for the full module. Initial parallel runs with a cold `rehear-go-cache` were interrupted while compiling dependencies; they were not counted as test failures or passes. No unattended microphone test was run.

## Environment and T00/T01

- Project directory initially held only Markdown starter files and was not a Git repository. No user code was overwritten.
- `uname -m`: `x86_64`; `sw_vers`: macOS 26.7.5 (25G450); `go version`: go1.27.1 darwin/amd64; CGO enabled; Xcode Command Line Tools at `/Library/Developer/CommandLineTools`.
- Initial `go list -m -versions fyne.io/fyne/v2` and `go list -m -versions github.com/gen2brain/malgo` calls were blocked by sandbox DNS. Later approved unsandboxed calls succeeded, as recorded below.
- Retry on 2026-12-25: both `go list -m -versions` commands still failed to resolve `proxy.golang.org`; `curl -I --max-time 8` also could not resolve either `proxy.golang.org` or `github.com`.
- Further retry: three consecutive `go list -m -versions` attempts for each of Fyne and Malgo all failed with `lookup proxy.golang.org: no such host`.
- After the user enabled sandbox network access, one fresh lookup plus three retries for both modules still failed with the same `proxy.golang.org` DNS error. No dependency was downloaded.
- A later approved unsandboxed lookup succeeded. `go mod download` and `go mod tidy` downloaded Fyne v2.8.5, Malgo v0.11.28, and their transitive modules. The versions and checksums are now recorded in `go.mod` and `go.sum`.
- `GOCACHE=/private/tmp/echo-go-cache go build -o /private/tmp/echo-spike ./cmd/spike`: **PASS**, with a linker warning about duplicate `-lobjc`. `file` identifies the result as a Mach-O x86_64 executable. `otool -L` lists macOS system frameworks and libraries, with no separately installed audio library. The spike imports both Fyne and Malgo but does not open a device.
- A temporary `/private/tmp/EchoSpike.app` was assembled with `cmd/spike/Info.plist`. `plutil -lint` passed; `file` confirmed x86_64. `open -a /private/tmp/EchoSpike.app` returned success, and `pgrep -fl echo-spike` found its running bundle executable. It was then stopped. This verifies packaged process launch, not UI usability or recorder behavior.
- User-reported interactive check on 2026-12-25: opened the packaged recorder, clicked Record, spoke briefly, clicked Stop recording, and reported “everything ok, I heard myself back.” This is a **PASS for one observed record → stop → auto-play loop**, not evidence for permission denial/recovery, Hold, repeated cycles, or playback tail quality. The agent did not open a microphone unattended.
- User-reported Hold checks: releasing the Record button and Space each stopped capture and played it; switching to another app while holding stopped capture, reset the control to Record, and suppressed playback. These support partial AC-03/04, pending more detailed edge cases.
- User reported Save produced a WAV playable in another app, canceling a second Save left no new file, an overwrite prompted for confirmation, and mode/playback preferences persisted across relaunch. These observations came from the earlier temporary bundle identity and need a final-identity spot check.
- User reported that the signed `com.matheusmv.echo` build requested microphone permission and completed a short record → stop → playback cycle. This supports the allow path of AC-18; denial/recovery was tested later as recorded below.
- User approved the two-step local folder/filename Save flow on 2026-12-25. FR-06 and AC-12 were updated without changing their IDs.
- User reported that enabling Always on top, restarting, and comparing with an ordinary window worked, then turned the setting off and restarted. This is partial AC-17 evidence on macOS 26.
- User reported 20 consecutive record → auto-play cycles with no crash, stuck Recording indicator, or older attempt retained. This is manual AC-24 evidence for the tested build.
- User reported the real 10-minute Hold run stopped at the cap, started exactly one automatic playback, and required release and a fresh press before another recording. This is native AC-08 cap evidence on build 1; build 2 did not change cap policy.
- User found that revoking microphone access in the previous build still showed Recording but captured silence. Apple documents silent capture under denied authorization. An AVFoundation authorization check was added before Malgo capture; the signed-app retest passed as recorded below.
- On 2026-12-26 the user retested the rebuilt signed app: with access off, Echo stayed out of Recording and showed System Settings guidance; after restoring access, capture and playback worked. The earlier AC-18 defect is fixed, and AC-18 is **PASS** on this Mac by user report.
- User reported Replay while playing, Stop playback, Discard, and starting a new capture during playback all worked without overlap or unexpected loss of the latest recording. This supports manual AC-09/15.
- User reported Cmd+S, Escape while Playing/Ready, and Cmd+Q matched Save, Stop playback, Discard, and Quit, with no unexpected action in the Save dialog. This supports manual AC-14/16.
- User reported holding Space beyond keyboard repeat in Toggle mode caused no repeated start/stop transition. Together with the automated repeat test, this verifies the keyboard path of AC-02; the separate mouse hold observation remains open.
- The user declined the offline runtime check because disconnecting would interrupt this conversation. It remains **NOT RUN**; no further disconnect request is needed.
- The user declined removable-device testing after clarification that the default input is selected in macOS System Settings > Sound > Input. Actual device removal remains **NOT RUN**; fake backend failure tests are partial evidence only.
- User found that releasing the Hold mouse press outside the Record control initially did **not** stop capture. After adding Fyne's `Draggable` release path and rebuilding the signed app, the user retested and reported that release outside stops and plays back. Focus loss stopped and stayed silent. The initial AC-04 failure is fixed for these gestures; other lost-release cases remain untested.
- User selected `com.matheusmv.echo` for the module and bundle identity, macOS 26 as the minimum target, and a custom icon. The user approved the 10-minute cap, PCM format, shortcuts, focus-loss policy, and system default devices on 2026-12-26. Distribution beyond personal local installation remains outside scope.

## Implemented portions

### Completed milestone evidence

| Milestone | Changed files and requirements | Verification and remaining decisions |
|---|---|---|
| T00 | `SPEC.md`, `DESIGN.md`, `TASKS.md`; all baseline requirements | User selected ID `com.matheusmv.echo`, macOS 26, personal local distribution, custom icon, two-step Save, and approved draft audio/input defaults. Public distribution remains outside scope; 500 ms target remains to measure. |
| T02 | `state.go`, `input.go`, `workflow.go` and corresponding tests; FR-01–05/07–10 | `go test ./...` and `go test -race ./...` passed with fake backend and pure cases. Native behavior is tracked separately in T01/T03/T04. |
| T06 | `preferences.go`, `cmd/echo/main.go` and tests; FR-09 | Invalid/missing preference defaults passed automated tests; user reported persistence and working topmost after the disclosed restart. No extra behavior beyond the restart notice. |

| Files | Scope | Requirements and acceptance coverage |
|---|---|---|
| `state.go`, `state_test.go` | Serialized pure state transitions, generation guards, bounded sample buffer, interruption/empty/cap policy, immutable export snapshot | Portions of FR-03–05, FR-07, FR-10; automated portions of AC-06–10, AC-24 |
| `input.go`, `input_test.go` | Toggle repeat suppression, Hold source ownership, focus-loss and cap release handling | Portions of FR-01–02; automated portions of AC-02–05, AC-08 |
| `wav.go`, `wav_test.go` | PCM RIFF/WAVE encoding, alignment and short-write checks | Encoder portion of FR-06 and AC-11/13 |
| `export.go`, `export_test.go` | Same-directory staging, successful close before publication, atomic create-only publication, existing-destination protection, cleanup, injected sync/close errors | Portions of FR-06 and AC-11/13 |
| `preferences.go`, `preferences_test.go` | Validated defaults and audio-free preference value conversion | Pure portion of FR-09 and AC-17 |
| `workflow.go`, `workflow_test.go` | Serial backend operation ordering with fake devices; playback stops before capture, auto-play, stale completion rejection, failure retention, shutdown and 25 repeated fake cycles | Partial automated coverage for FR-03–05/07/10 and AC-06/07/09/10/15/24 |
| `cmd/spike/main.go`, `cmd/spike/Info.plist`, `go.mod`, `go.sum` | Minimal native compilation and packaged launch spike; pinned candidate dependencies | T01 build and launch portion; partial NFR-03 evidence |
| `audio_malgo.go`, `permission_darwin.go`, `permission_darwin.m`, `cmd/echo/main.go`, `cmd/echo/Info.plist`, `Makefile` | Bounded native PCM backend, explicit AVFoundation microphone authorization, Fyne controls and preferences, Save dialogs, local app package | Implemented portions of FR-01–10 and NFR-01–06; native acceptance still pending |
| `assets/Icon.png`, `assets/Echo.icns` | User-requested custom app icon and macOS bundle asset | Packaging and visual identity |

The workflow runs on a worker and uses a Malgo adapter. Native callbacks now use bounded buffers and atomics without taking the app mutex or calling the workflow or GUI. The callback change passed automated race checks, was packaged in build 2, and passed the user's short record → stop → playback retest. This does not prove native callback safety under all timing conditions. Save uses a local folder picker plus filename form, staged publication, and confirmation for an existing file. Overwrite checks the destination's identity, size and modification time before rename; a concurrent change in the narrow check-to-rename window remains a risk. Remaining modal edge cases, native device interruption, playback tail and response timings need additional checks.

## Verification

- `GOCACHE=/private/tmp/echo-go-cache go test ./...`: **PASS** on Intel macOS. The default cache location intermittently failed with sandbox `operation not permitted`, so the final run used a writable temporary cache.
- `GOCACHE=/private/tmp/echo-go-cache go test -race ./...`: **PASS**. The GUI commands contain no automated device tests; this does not prove native callback thread safety.
- `GOCACHE=/private/tmp/echo-go-cache go vet ./...`: **PASS** for the full module.
- `GOCACHE=/private/tmp/echo-go-cache make package`: **PASS**; `dist/Echo.app` contains an x86_64 executable and valid Info.plist. A launch showed the visible recorder window and controls, then the app was closed. The accessibility tree exposed the native window but no Fyne controls, so keyboard/accessibility behavior needs further assessment.
- After changing to `com.matheusmv.echo` and `LSMinimumSystemVersion=26.0`, `make test`, `make check`, and `make package` passed again. `codesign --force --sign -` applied a local ad hoc signature; `codesign --verify --verbose=2` passed. This is not Developer ID signing or notarization. The new-identity allow/record/playback path passed by user report; the earlier Save observations used the temporary identity.
- After adding the custom icon and Hold drag-release fix, `make test`, `make check` (`go test -race ./...` and `go vet ./...`), and `make package` passed. `codesign --verify`, `plutil -lint`, and `file` passed on the rebuilt x86_64 app. The user retested outside release successfully.
- After adding the AVFoundation authorization bridge, `make test`, `make check`, and `make package` passed again. `otool -L` lists AVFoundation and other macOS system frameworks only; `codesign -dv` identifies an ad hoc x86_64 bundle with ID `com.matheusmv.echo`. The user subsequently passed denial/recovery retest.
- Build 2 was produced separately while the user finished the long cap run. `make test`, `make check`, and `make APP=dist/Echo-build2.app package` passed. After the user closed build 1, build 2 replaced `dist/Echo.app`; `CFBundleVersion` is 2 and `codesign --verify` passed. The old bundle remains at `/private/tmp/Echo-build1-20261226.app` for rollback. The user then passed a short native record → stop → playback retest on build 2.
- Follow-up verification on 2026-12-26 left `dist/Echo.app` untouched. `GOCACHE=/private/tmp/echo-go-cache make test` and `make check` passed (Go test results were cached; vet ran). `plutil -lint` and `codesign --verify --verbose=2` passed; plist values were build 2, ID `com.matheusmv.echo`, and minimum macOS 26.0. `file` reported x86_64, and `otool -L` listed only macOS frameworks and system libraries. `GOCACHE=/private/tmp/echo-go-cache go build -o /private/tmp/echo-source-check ./cmd/echo` passed with the existing duplicate `-lobjc` linker warning. The separate build and signed bundle have matching Go version and module dependency metadata; their bytes differ, so this check does not establish byte-for-byte source-to-bundle identity.
- AC-18 passed by user report after the authorization fix. Other cases have partial evidence or remain NOT RUN as shown below; the release gate is still open.

### Echo build 2 acceptance case status (historical)

`PARTIAL` means some required observations passed but the full A+M case has not. Dates and environment are as recorded above. These statuses describe the prior Echo-named build. Rehear's renamed native bundle has not been interactively checked; its automated test and package results are recorded above. The agent did not run unattended microphone tests.

| Case | Status | Evidence or remaining check |
|---|---|---|
| AC-01 | PARTIAL | Default Toggle and one record/auto-play loop observed; fresh preference behavior not fully checked |
| AC-02 | PARTIAL | Input repeat unit test and user native held-Space repeat check passed; separate mouse hold check pending |
| AC-03 | PARTIAL | User reported Hold mouse and Space releases work |
| AC-04 | PARTIAL | Initial mouse release outside defect fixed and user retested successfully; focus loss stopped and stayed silent. Other canceled gestures pending |
| AC-05 | NOT RUN | Mode change during capture and Toggle focus loss |
| AC-06 | PARTIAL | User heard automatic playback; fake lifecycle tests passed |
| AC-07 | PARTIAL | Fake start/interruption tests passed; native failure injection pending |
| AC-08 | PARTIAL | Fake empty/cap tests and user real 10-minute Hold cap passed; manual empty-capture behavior remains unverified |
| AC-09 | PARTIAL | Fake ordering/replay tests and user mid-playback/replay/stop checks passed; playback tail pending |
| AC-10 | PARTIAL | Fake playback failure passed; native failure pending |
| AC-11 | PARTIAL | WAV byte/header tests and user-reported independent playback passed |
| AC-12 | PARTIAL | User reported Save and cancellation behavior; playback-during-dialog pending |
| AC-13 | PARTIAL | User saw overwrite prompt; modified-destination, staging cleanup, short-write and injected sync/close tests passed; external race remains |
| AC-14 | PARTIAL | User reported modal shortcuts did not trigger unexpected actions; capture gating needs further check |
| AC-15 | PARTIAL | Fake shutdown/discard and user Discard checks passed; native quit cases pending |
| AC-16 | PARTIAL | Hold Space and main shortcuts worked by user report; focus outside app and keyboard/accessibility details pending |
| AC-17 | PARTIAL | User reported preference relaunch and topmost after restart; invalid-value test passed |
| AC-18 | PASS | User observed first allow path, then denial guidance/no false Recording and recovery after restoring access on macOS 26 |
| AC-19 | NOT RUN | Missing devices and removal; user declined removable-device testing. Fake failure tests provide partial evidence only |
| AC-20 | PARTIAL | Write-path code review found audio writes only in explicit export; filesystem observation pending |
| AC-21 | PARTIAL | App code has no network path; offline runtime check NOT RUN at user's request to stay connected, and will not be requested again |
| AC-22 | PARTIAL | x86_64 signed local `.app` launched; separate-runtime check NOT RUN at user's request; broader install check pending |
| AC-23 | NOT RUN | Responsiveness timings |
| AC-24 | PARTIAL | Race tests and 25 fake cycles passed; user reported 20 native cycles passed; other stress cases pending |
| AC-25 | PARTIAL | Main loop and dark appearance observed; light appearance/keyboard navigation pending |

## Remaining work

1. Complete the still-open acceptance observations in the matrix, especially playback tail, modal Save edge cases, empty capture, quit during active audio/export, light appearance and keyboard navigation. AC-19 removable-device and AC-21/22 offline or separate-runtime checks were declined and remain NOT RUN; do not request them again.
2. Add deterministic native-adapter boundary failure tests where practical, review callback concurrency, and measure start/stop response on the target Mac. The overwrite check-to-rename race remains unresolved for AC-13.
3. Execute the remaining ACCEPTANCE.md matrix and release gate only when evidence is available. The bundle identity, minimum macOS and personal ad hoc signing scope are already selected.

The renamed `dist/Rehear.app` is a local recorder candidate once packaged. It has not passed the release gate and is not signed or notarized for public distribution. The prior `dist/Echo.app` remains the user-tested build.
