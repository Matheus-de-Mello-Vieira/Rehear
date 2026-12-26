# Echo for Mac

A small, offline macOS desktop application for repeated voice practice: record, automatically listen, and repeat. Audio is disposable by default and can be exported explicitly as WAV. No speech analysis or recording library.

**Status:** packaged Intel recorder candidate. The user confirmed build 2's record → stop → playback loop and earlier checks of permission recovery, Hold gestures, Save, preferences, shortcuts, the 10-minute cap, and 20 cycles. Playback tail, several edge cases, and full release acceptance remain open. See [IMPLEMENTATION_REPORT.md](IMPLEMENTATION_REPORT.md).

## Build locally

On an Intel Mac with Go 1.27.1 and Xcode Command Line Tools:

```sh
make test
make check
make package
open dist/Echo.app
```

`dist/Echo.app` includes the executable and microphone usage description, uses bundle ID `com.matheusmv.echo`, and targets macOS 26 or later. Packaging applies a local ad hoc signature; it is not Developer ID signed or notarized for public distribution. Audio capture begins only when Record is activated. Saving requires an explicit Save WAV action.

For a personal install, copy `dist/Echo.app` into your Applications folder and open it from Finder. The package contains its Go runtime and links only to macOS system frameworks; no separate Go, Python, or audio executable is needed to run it.

The custom app icon is in `assets/`. The current Save flow asks for a local folder and then a filename; existing destinations require confirmation.

## Documents

| File | Purpose |
|---|---|
| [SPEC.md](SPEC.md) | Normative product behavior, constraints, and defaults |
| [DESIGN.md](DESIGN.md) | Proposed implementation, native risks, and build approach |
| [ACCEPTANCE.md](ACCEPTANCE.md) | Requirement-linked acceptance tests and release gate |
| [TASKS.md](TASKS.md) | Dependency-ordered implementation milestones |
| [AGENTS.md](AGENTS.md) | Repository instructions for coding agents |
| [IMPLEMENTATION_PROMPT.md](IMPLEMENTATION_PROMPT.md) | Initial Codex session prompt |
| [IMPLEMENTATION_REPORT.md](IMPLEMENTATION_REPORT.md) | Actual environment, test evidence, and blockers |

## Development process

1. Review the draft requirements and provisional decisions in SPEC.md.
2. Validate native dependencies and input/permission behavior before committing to the implementation.
3. Implement in the order of TASKS.md; maintain traceability to SPEC.md and ACCEPTANCE.md.
4. Run automated tests and record manual acceptance results on the target Intel Mac.
5. Treat changes to product behavior as specification changes first; update design and tests accordingly.

SPEC.md governs product behavior. DESIGN.md is a proposed implementation, not an override. ACCEPTANCE.md operationalizes the specification; discrepancies must be resolved rather than silently interpreted. A checked task is not proof of an acceptance pass.

The name is a working title for a personal project; no affiliation with the Android Echo app is implied. A public release, licensing decision, and final application identity are outside this baseline.
