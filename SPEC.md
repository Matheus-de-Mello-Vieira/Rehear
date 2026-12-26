# Product specification — Echo for Mac

- Version: 0.1 local baseline
- Date: 2026-12-26
- Status: baseline choices approved; release acceptance in progress
- Scope: personal desktop application on Intel macOS

Keywords MUST and MUST NOT are mandatory; SHOULD is a recommended behavior with documented exceptions. Requirement IDs are stable. Technical mechanisms belong in DESIGN.md.

## 1. Purpose

Enable a user practicing speech or vocal expression to listen to their own voice repeatedly, with minimal interaction. The normal loop is record → stop → automatic playback → record again. Saving audio is an exception, not a prerequisite for listening.

## 2. Scope

In scope: microphone capture, playback, one latest in-memory recording, toggle and hold recording modes, automatic playback preference, replay, stop playback, discard, explicit WAV export, keyboard controls, duration/status display, persistent preferences, optional always-on-top window, offline installation and operation.

Out of scope: pitch or voice analysis, transcription, AI, accounts, cloud, telemetry, file import, audio editing, recording history, automatic saving, background services, global shortcuts, effects, continuous live microphone monitoring, and compressed audio exports. Cross-platform distribution beyond Intel macOS is not a release requirement.

## 3. Interaction model

### FR-01 — Toggle mode
- The default mode is Toggle. One deliberate activation of the primary control starts capture; the next stops it. Releasing the mouse or key after the first activation does not stop capture.
- The same control starts a new capture from Ready or Playing. While recording, the control is clearly labeled Stop recording.
- Holding Space must not cause repeated start/stop transitions through keyboard auto-repeat.

### FR-02 — Hold mode
- The user can select Hold instead of Toggle. Pressing the primary control or Space starts capture; releasing that same input stops it. A second input source must not accidentally terminate or restart the active capture.
- Loss of input ownership (e.g., focus loss, canceled gesture, lost release event) must stop capture safely rather than leave the microphone active indefinitely. On focus loss, finalize the partial recording if valid and suppress automatic playback for that interrupted gesture. Toggle capture is not canceled by ordinary focus loss.
- A mode change is disabled during capture. On return to a non-recording state it may be changed; it applies to the next activation.

### FR-03 — Recording lifecycle
- Capture the default system microphone only after deliberate user activation. Do not monitor the microphone while idle or playing.
- Indicate when capture is starting, active, or stopping; display elapsed duration during active recording. Do not claim recording is active until capture has successfully started.
- Keep only the current/latest attempt; a successfully started new attempt replaces the previous one. If capture fails to start, preserve the previous valid recording. No undo or history is required.
- A successfully stopped capture containing at least one complete audio frame becomes the latest recording. An empty capture results in no recording and no playback. If an active capture fails, retain complete captured frames if usable and report the interruption; do not auto-play after a capture error.
- A provisional 10-minute maximum per attempt bounds memory usage. On reaching the cap, finalize the recording, notify the user, and apply the normal automatic playback preference. Holding the input past the limit must not trigger a new recording; require release and a new activation.

### FR-04 — Automatic playback
- Enabled by default and configurable. After a normal stop with a valid recording, play it from the beginning once. If disabled, retain it without playing.
- The user can start recording again during playback. Stop playback before starting microphone capture; there must be no overlapping capture and playback initiated by the application.
- Natural playback completion retains the recording and returns to Ready. Playback failure retains the recording and presents a recoverable error. No automatic looping or live echo effect.

### FR-05 — Manual playback
- Replay starts the latest recording from the beginning, including when already playing. Provide a way to stop playback while preserving the recording.
- Replay and Stop playback are disabled when inapplicable. No recording is required to launch the app; playback controls must not produce audio without a valid recording.
- Play captured audio at its original speed and without app-added effects or normalization.

### FR-06 — Explicit export
- Save the latest completed recording only on explicit Save action (button or Cmd+S). Open local destination and filename selection dialogs (a two-step folder picker followed by a filename form is acceptable), suggest a timestamp-based `.wav` filename, and allow the user to choose the destination/name.
- Export a valid mono PCM WAV at the actual stored sample rate and sample format (target: 48 kHz, signed 16-bit little-endian). A different underlying hardware rate is acceptable if the stored/playback/export format stays correct.
- Existing destinations must not be overwritten without explicit confirmation. Canceling the dialog must not write audio or change the retained recording.
- Save is available while Ready with a recording or Playing, and disabled while capture is starting, active, or stopping. It does not itself stop playback or discard audio. While the modal save operation is active, prevent conflicting recording/discard actions.
- Report export success only after writing and closing the file successfully; report failures without losing the in-memory recording. Avoid leaving a misleading partial output when possible; report any remaining partial output explicitly. Do not silently destroy an existing file on a failed overwrite.

### FR-07 — Discard and exit
- Discard stops playback if active, releases the retained recording and resets duration. It is disabled during active capture and transitional states; stop capture first.
- A new recording requires no confirmation. Closing the app or quitting stops all active audio and discards unsaved recordings without a save prompt. No background microphone capture after exit.
- A saved WAV remains untouched by discard, a new recording or exit.

### FR-08 — Controls and keyboard
- Provide a compact main window with a prominent record control, status, elapsed/recorded duration, Replay, Stop playback, Save, Discard, and settings access. Use labels or accessible names for icon-only controls.
- When the main window has focus and no modal dialog or editable field owns the input: Space controls capture according to mode; R replays; Escape stops playback if playing, otherwise discards a retained recording when Ready; Cmd+S opens Save when eligible; Cmd+Q quits.
- Mouse and keyboard must offer equivalent recording actions. Disabled controls must not execute through shortcuts. A modal dialog handles its own keyboard events and Escape cancels the dialog rather than discarding audio.
- Status must distinguish Ready (empty or recording available), Recording, and Playing, including temporary busy or error conditions. Do not require waveform rendering; it is not a v0.1 acceptance requirement.

### FR-09 — Preferences
- Persist recording mode (default Toggle), automatic playback (default On), and always on top (default Off) between launches. No audio is stored in preferences. Invalid/missing values fall back safely to defaults.
- When enabled, the main window should remain above ordinary windows where macOS supports it. If the setting needs a window recreation or app restart, clearly communicate that before accepting the change; no silent no-op. It need not appear over full-screen apps, system dialogs or other privileged windows. Do not change this setting during recording; avoid unsafe window teardown during playback.

### FR-10 — Recovery and device access
- Request microphone access through macOS when recording is first requested if permission is not already granted. Handle denial, missing device, initialization failure, device interruption and playback failure without crashing or leaving stale active states.
- Explain denied permission and how to enable it in macOS Privacy & Security settings. Do not repeatedly request denied authorization automatically. A subsequent deliberate attempt can retry after permission/device recovery.
- Use default system input/output devices; no custom selector is required. On a device change during activity, fail or recover safely; automatic seamless switching is not required.

## 4. State contract

Stable states are Empty (no retained recording), Ready (valid recording), Recording and Playing. Starting, Stopping and Saving are transient conditions; Saving may overlay Ready or Playing. The UI reflects actual audio lifecycle, not just button presses.

| Current state | User/system event | Result |
|---|---|---|
| Empty / Ready | Start capture | Recording on successful start; previous Ready retained if start fails |
| Playing | Start capture | Stop playback, then start capture; preserve prior audio if start fails |
| Recording | Normal stop / limit | Ready if nonempty, then Playing if auto-play enabled; Empty if no frames |
| Recording | Capture interruption | Ready if usable frames remain, else Empty; visible error; no auto-play |
| Ready / Playing | Replay | Playing from beginning |
| Playing | Stop or natural completion | Ready |
| Ready / Playing | Save | Same retained audio; playback may complete naturally while dialog open |
| Ready / Playing | Discard | Empty (stop playback first) |
| Any | Quit | Stop capture/playback, release resources and exit |

Operations not valid in the current state are ignored or visibly disabled. Rapid or duplicate inputs must not create simultaneous sessions or late callbacks that change the state of a newer attempt.

## 5. Non-functional requirements

- NFR-01 Privacy: no intentional audio writes except explicit export; no audio in logs, temp files, caches, crash reports generated by the app, preferences, or telemetry. OS-managed swap, dumps and third-party system behavior are outside the app's control; do not promise forensic erasure.
- NFR-02 Offline: no network access required or initiated by app functionality; no external services, accounts, analytics or runtime downloads.
- NFR-03 Deployment: installable macOS `.app` targeting Intel (`darwin/amd64`), launchable from Finder/Spotlight. User does not need a terminal, Go SDK, Python, FFmpeg, Node, or separately installed audio library at runtime. Ordinary macOS frameworks are permitted. Exact minimum supported macOS version is to be established on the target machine.
- NFR-04 Responsiveness: UI remains interactive during capture, playback and export. Start/stop/replay should feel immediate on the target machine; measure actual delays and document them. A proposed target is start/stop response within 500 ms under ordinary conditions after permission is granted, excluding permission prompts and exceptional device initialization. No unsupported performance guarantee.
- NFR-05 Stability: no races or unbounded buffer growth during normal use; release devices on stop/exit; prevent stale audio callbacks and duplicate operations. Twenty consecutive normal record/play cycles must succeed on the target Mac without a crash or steadily accumulating retained recordings.
- NFR-06 Usability: one primary control and clear status, no mandatory file management, usable keyboard navigation and legible labels in default light/dark appearance.

## 6. Provisional decisions and review items

The requested core is fixed for this baseline: toggle default, configurable hold mode, automatic listening, no routine persistence, explicit save, no analysis, standalone Intel Mac app. The user approved the working defaults on 2026-12-26: 10-minute cap, 48 kHz mono S16 WAV, documented shortcuts, Hold focus-loss stop, and system default devices. Always-on-top defaults Off, and closing does not prompt to save. The 500 ms responsiveness target remains a proposed measurement target, not a proven guarantee.

The user selected macOS 26 as the minimum version, `com.matheusmv.echo` as bundle identifier, a custom app icon, and personal local installation with ad hoc signing for v0.1. Public distribution and notarization remain outside this baseline. Native always-on-top and Hold input support are tracked in the acceptance report. No audio features are to be added merely because the libraries make them available.
