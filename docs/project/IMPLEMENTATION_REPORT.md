# Rehear implementation status

Rehear 0.1 is an Intel macOS recorder candidate. This page describes the current Rehear source. The detailed tests and observations from the earlier Echo-named build are preserved in [the historical implementation report](../history/echo-implementation.md); they are not acceptance results for the renamed bundle.

## Current build evidence

On 2026-12-26, after the rename, `GOCACHE=/private/tmp/echo-go-cache make test`, `make check`, and `make package` passed on an Intel Mac running macOS 26.7.5 with Go 1.27.1 and Xcode Command Line Tools. Packaging checks included `codesign --verify`, `plutil -lint`, `file` (x86_64), and `otool -L` (macOS system libraries and frameworks). The Go test suite uses fake audio devices; it does not open a microphone unattended.

The resulting `dist/Rehear.app` has bundle ID `com.matheusmv.rehear`, version 0.1.0, build 3, and minimum macOS 26.0. It contains its Go runtime and is ad hoc signed for local use. It has not been Developer ID signed or notarized.

On 2026-12-27, `GOCACHE=/private/tmp/rehear-go-cache make package` passed again, including signing verification, plist lint, and x86_64 binary inspection. A shell `open dist/Rehear.app` attempt returned LaunchServices error `-10827` (`kLSNoExecutableErr`) despite the executable being present. A later Computer Use launch of the same package succeeded and showed the idle Rehear window with Record, playback, Save, Discard, mode, and preference controls. No microphone, playback, or permission action was performed. The differing launch results need investigation before release.

**No interactive microphone, playback, or permission test has been recorded for the renamed Rehear bundle.** The historical Echo build passed one user-reported record → stop → playback loop and several other partial native checks. Those checks do not automatically transfer to Rehear, especially because the bundle and preference identities changed.

## Open acceptance work

The release gate in [ACCEPTANCE.md](ACCEPTANCE.md) is still open. In particular:

- Retest microphone permission, recording, automatic playback, Replay, Hold, Save WAV, and preference persistence in the Rehear bundle.
- Investigate the shell LaunchServices `-10827` error and verify a Finder launch.
- Check playback tail, empty capture, Save dialog edge cases, quit during active work, light appearance, and keyboard navigation.
- Review native callback and device failure behavior; measure start and stop response on the target Mac. The overwrite check-to-rename race remains unresolved for AC-13.
- AC-19 actual device removal, AC-21 offline runtime, and the separate-runtime portion of AC-22 remain **NOT RUN**. Earlier user decisions declined those checks; they must not be inferred from mock tests.

See [TASKS.md](TASKS.md) for milestone status and [the historical report](../history/echo-implementation.md#echo-build-2-acceptance-case-status-historical) for the prior case-by-case evidence. Do not mark any acceptance case PASS for Rehear solely from that history.

## Publication status

The source repository can be published as a work in progress under [MIT](../../LICENSE). A public downloadable app release is a separate step: finish the applicable acceptance checks, document any unresolved limitations, and choose and verify a distribution signing path. The current ad hoc package is for local use only.
