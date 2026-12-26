# Technical design — v0.1 draft

This document proposes how to satisfy SPEC.md. It is not an implementation or evidence of tested native behavior.

## 1. Stack and rationale

- Go, native `darwin/amd64`, CGO enabled. Use the Go SDK and Xcode Command Line Tools at build time only.
- Fyne v2 for desktop controls, window, preferences, shortcuts and file chooser.
- Malgo (Go bindings to miniaudio) for CoreAudio-backed microphone and playback. No external audio executable or Python runtime.
- Go standard library for PCM WAV encoding, state management, and tests.
- Pin compatible Go, Fyne, Malgo and packaging tool versions after a native feasibility spike. Commit go.mod and go.sum; document the tested macOS/SDK/Go versions. Do not substitute an unverified latest version into a reproducible build command.

## 2. Components and responsibilities

Keep the project small; names below are suggested, not mandated. Avoid abstractions that do not aid testing or isolate native dependencies.

```text
main.go                 app initialization, shutdown
controller.go           serialized commands, state and lifecycle
controller_test.go      deterministic transitions with fake audio
input.go                toggle/hold and keyboard interpretation
input_test.go           duplicate and missing-release scenarios
ui.go                   Fyne view, controls, dialogs, UI updates
preferences.go          typed defaults and preferences adapter
audio_malgo.go          native device and context ownership
wav.go                  PCM WAV writer
wav_test.go             header and sample integrity tests
FyneApp.toml            app metadata and stable identity
Makefile                build, test, package and local install targets
scripts/                only if needed for bundle metadata/signing checks
```

UI → input interpreter → controller → audio device adapter. Controller → UI state snapshots. Export is a side operation reading an immutable recording snapshot. Persistent preferences contain only mode, auto-play and topmost. Do not store raw audio in Fyne preferences.

## 3. State and concurrency

- A single logical owner serializes start, stop, replay, discard, settings changes and completion events. Native operations may run outside the UI thread; publish completion back to the controller. Disable or reject conflicting commands while transitioning. Design quit to cancel/drain work safely.
- Each audio session carries a generation/token; ignore stale completion events. Keep the last valid buffer until a new start succeeds. Use explicit transitional state to avoid assuming a device started merely because a button was pressed.
- Prefer separate capture and playback device lifecycles. Keep a context with clear ownership and release it after all devices are stopped/uninitialized. Do not leave a duplex input device running during playback. Stop/uninit outside native data callbacks to avoid deadlock; callbacks must not wait for the GUI or controller.
- Capture callback copies callback-owned input into app-owned bounded memory; never retain borrowed slices. Preallocate or use bounded chunks; do not perform file/network I/O, logging, GUI calls or unbounded allocations from callbacks. At capacity, signal one completion outside the callback and stop capture; trim to complete frames.
- Freeze completed audio before playback/export. Use immutable snapshots and synchronized lifetime. Playback callback copies available frames and zero-fills remaining output; signal completion once, then stop outside the callback. Verify completion timing so queued output is not truncated. Stop playback before capture starts, including on rapid input.
- Use Fyne's documented main-runtime dispatch (e.g. `fyne.Do` for versions supporting it) for background UI updates. Verify against the pinned version. Do not perform blocking device operations or large writes on the UI thread.
- Do not promise zeroization or absence of OS swap. Releasing references suffices for the product's disposable-buffer model; keep ownership bounded so old recordings do not accumulate.

## 4. Audio format and export

Preferred stored format is signed 16-bit little-endian mono at 48,000 samples/s (96,000 bytes/s). Ten minutes = 57,600,000 bytes (~54.9 MiB) of sample payload. Temporary copies and native buffers add overhead; this is not a whole-process memory estimate. Respect complete frame boundaries and record actual application-facing format metadata, not assumptions about device hardware sample rate.

A plain PCM RIFF/WAVE writer can use `encoding/binary` and `io.Writer`: RIFF/WAVE, fmt chunk (PCM format tag 1, channel count, sample rate, byte rate, block alignment, bits/sample), data chunk, raw PCM bytes. For 48 kHz mono S16, block alignment = 2, byte rate = 96,000. Validate sizes, alignment, short writes and close errors. Header/data lengths must describe actual bytes. No dependency on an external encoder.

Use a save dialog with a timestamp filename and `.wav` handling. Verify the pinned Fyne API's cancellation, overwrite and file-opening semantics before relying on it. Some APIs return an already-open writer; do not assume it preserves an old file after a failed write. If needed, use a path-selection/native save adapter and explicit overwrite confirmation. For a selected local path, prefer a same-directory staging file and atomic replacement after success (only as part of explicit export; clean staging on failure). Never stage routine recordings. Avoid silently overwriting a destination that changed after confirmation. Report any non-cleanable partial file; preserve recording for retry. Saving does not consume the recording or interrupt playback.

Current implementation note: Fyne's `NewFileSave` returns an already-open writer, so the app uses a local folder picker followed by a filename form and a separate overwrite confirmation. The user approved this two-step selection for FR-06 on 2026-12-25. It writes a same-directory staging file, checks the confirmed destination's identity/size/modification time, and renames only after the staged WAV is synced and closed. A narrow race remains between the final destination check and replacement, so concurrent external modification needs more work before AC-13 can be signed off.

## 5. Input and preferences

Implement Toggle with one activation per deliberate click/key press. For Hold, use desktop key-down/up and mouse-down/up events; track the initiating source, ignore auto-repeat/duplicate down, handle lost focus/release, and avoid double firing a widget's tap callback. Test releasing outside the control, modal focus and window switching. Key events must remain local; no global hotkey hooks/accessibility permissions required. If Fyne lacks a reliable native focus/cancel event, use the smallest justified native bridge or raise the blocker before declaring Hold complete.

Use Fyne preferences with a stable unique ID (same as bundle identity where practical); use fallback reads and validation. Do not create a database. `desktop.Window.RequestAlwaysOnTop` is documented as a request before Show, subject to platform support. Do not assume it is a reversible live toggle; spike on macOS and decide whether a safe reopen or restart is required. Communicate any delay; no silent degradation. Keep audio state independent of window lifetime if a window is recreated.

## 6. Native package and microphone authorization

- Validate target OS version and architecture (`sw_vers`, `uname -m`, `go env GOOS GOARCH CGO_ENABLED`). Build on target Intel Mac with matching Go/SDK and verify actual output using `file` and `otool -L`. No Homebrew runtime assumption.
- A user denial check showed that Malgo/CoreAudio could enter capture while receiving silence. The app now calls AVFoundation microphone authorization on deliberate Start before opening Malgo capture. The bridge requests access only when status is not determined and returns a denial error without entering Recording otherwise. It uses the app's `NSMicrophoneUsageDescription`; denial/recovery must be rechecked on the signed package.
- Use pinned Fyne packaging tooling to create `.app` with stable bundle ID, icon, version and executable. Ensure final Info.plist contains `NSMicrophoneUsageDescription`, e.g., "Record your voice for local speaking practice." Configure microphone entitlement if required by selected signing/sandbox/hardened runtime mode. Verify actual macOS authorization path for Malgo; a plist alone is not proof that permission prompts or denial recovery work. A minimal native authorization bridge is acceptable if justified by spike results.
- The current local `Makefile` packages a Go-built x86_64 executable and custom `.icns` icon into `.app`, copies Info.plist, and applies an ad hoc signature. It targets macOS 26 with bundle ID `com.matheusmv.rehear`. Developer ID signing and notarization are not part of this personal local candidate.
- Validate final bundle metadata (`plutil -lint`, inspect plist), and any signing after metadata changes. Document signing/notarization scope: personal local installation versus public distribution; do not weaken Gatekeeper or system security to make the app launch. No claim of notarization without evidence.
- Provide repeatable build/package/install steps and launch from Finder/Spotlight, not merely `go run`. Confirm runtime dependencies only on macOS-provided libraries/frameworks or properly bundled resources. Test fresh process startup and first permission prompt on actual target; no Linux-only result can prove this.

## 7. Native feasibility spike (before feature work)

1. Compile a minimal Fyne + Malgo app for Intel macOS, package it, and launch outside Terminal.
2. Obtain microphone permission on intentional capture; record short PCM into RAM, stop, play once, exit. Test denial/recovery and no capture during playback.
3. Verify low-level key/mouse events, release outside widget, auto-repeat, focus loss, and ability to cancel Hold. Verify topmost setting support and its application timing.
4. Verify file chooser export semantics and preferences across relaunch.
5. Record exact pinned versions, commands, native outcomes, constraints and any design adjustments. If no Mac is available, perform build-independent work only and mark native items NOT RUN. Do not weaken product requirements to accommodate a library silently.

## 8. References (consulted 2026-12-24)

- Fyne desktop input: https://docs.fyne.io/api/v2/driver/desktop/keyable/ and https://docs.fyne.io/api/v2/driver/desktop/mouseable/
- Fyne desktop window behavior: https://docs.fyne.io/api/v2/driver/desktop/window/
- Fyne preferences: https://docs.fyne.io/explore/preferences/
- Fyne file dialog: https://docs.fyne.io/api/v2/dialog/filedialog/
- Fyne UI runtime dispatch: https://docs.fyne.io/api/v2/fyne/package/
- Fyne packaging and metadata: https://docs.fyne.io/started/packaging/ and https://docs.fyne.io/started/metadata/
- Malgo project and example: https://github.com/gen2brain/malgo and https://github.com/gen2brain/malgo/blob/master/_examples/capture/capture.go
- Apple media permission guidance: https://developer.apple.com/documentation/avfoundation/requesting-authorization-to-capture-and-save-media and https://developer.apple.com/documentation/BundleResources/Information-Property-List/NSMicrophoneUsageDescription

Documentation establishes the proposed APIs, not successful integration on the target machine.
