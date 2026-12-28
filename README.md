# Rehear

Rehear is a small, offline macOS app for voice practice. Record a short attempt, hear it back automatically, and repeat. It keeps only the latest recording in memory; audio is written to disk only when you choose **Save WAV**.

![Rehear idle window with Record, playback controls, and preferences](docs/images/rehear-window.png)

Screenshot from a local session. Settings shown may differ from a fresh install.

**Status:** Source publication candidate, work in progress. The renamed Rehear app has not completed interactive microphone and playback acceptance checks. There is no public binary release yet. See [current status](docs/project/IMPLEMENTATION_REPORT.md).

## Use Rehear

1. Open the app and allow microphone access when you first choose **Record**.
2. In the default **Toggle** mode, click **Record** to start and **Stop recording** to finish. Playback starts automatically.
3. Click **Record** again for a new attempt. The previous attempt is replaced when the new capture starts successfully.
4. Use **Replay** to listen again, **Stop playback** to stop listening, or **Discard** to clear the recording.
5. Use **Save WAV** only if you want to keep a file. Choose a local folder, then a filename. Rehear asks before replacing an existing file.

Select **Hold** to record only while holding the Record button or Space. **Play after recording** can be turned off. **Always on top** takes effect after restarting the app. Preferences persist; recordings do not. Each attempt has a 10-minute limit.

### Keyboard shortcuts

Shortcuts apply when the main window has focus and no dialog or text field is using the keyboard.

| Key | Action |
| --- | --- |
| Space | Start or stop in Toggle mode; hold to record in Hold mode |
| R | Replay the latest recording |
| Escape | Stop playback, or discard a recording when ready |
| Command-S | Open Save WAV when a recording is available |
| Command-Q | Quit |

## Build for local use

Build on an **Intel Mac running macOS 26 or later** with Go 1.27.1 and Xcode Command Line Tools:

```sh
make test
make check
make package
open dist/Rehear.app
```

The package contains the app runtime and links to macOS system libraries; the user does not need Go installed to run the packaged app. It uses bundle ID `com.matheusmv.rehear` and is **ad hoc signed for personal local use**. It is not Developer ID signed or notarized for public distribution. The current build and acceptance evidence are in [the implementation report](docs/project/IMPLEMENTATION_REPORT.md).

## Project documents

| Document | Purpose |
| --- | --- |
| [Project documents](docs/project/README.md) | Specification, design, acceptance, tasks, and current status |
| [docs/history/](docs/history/README.md) | Initial prompt and earlier Echo build evidence |
| [AGENTS.md](AGENTS.md) | Repository instructions for coding agents |

## License

Rehear's source, documentation, screenshot, and app icon are released under the [MIT License](LICENSE). The icon was generated with ChatGPT. Third-party dependencies retain their own licenses; a future binary release must include any required notices.
