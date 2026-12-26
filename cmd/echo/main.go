package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	echo "com.matheusmv.echo"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type recordButton struct {
	widget.Button
	down func()
	up   func()
}

func newRecordButton(down, up func()) *recordButton {
	b := &recordButton{down: down, up: up}
	b.Text = "Record"
	b.Importance = widget.HighImportance
	b.ExtendBaseWidget(b)
	return b
}
func (b *recordButton) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary && !b.Disabled() {
		b.down()
	}
}
func (b *recordButton) MouseUp(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		b.up()
	}
}
func (b *recordButton) Dragged(*fyne.DragEvent) {}
func (b *recordButton) DragEnd()                { b.up() }
func (b *recordButton) Tapped(*fyne.PointEvent) {}

func main() {
	a := app.NewWithID("com.matheusmv.echo")
	prefs := a.Preferences()
	raw := map[string]string{}
	for _, key := range []string{"mode", "autoplay", "topmost"} {
		raw[key] = prefs.String(key)
	}
	settings := echo.ParseSettings(raw)
	m := echo.NewModel(settings.AutoPlay)
	b := echo.NewMalgoBackend()
	wf := echo.NewWorkflow(m, b)
	input := echo.NewInput(settings.Mode)
	w := a.NewWindow("Echo for Mac")
	if settings.AlwaysOnTop {
		if dw, ok := w.(desktop.Window); ok {
			dw.RequestAlwaysOnTop()
		}
	}
	w.Resize(fyne.NewSize(360, 260))
	status := widget.NewLabel("Ready")
	duration := widget.NewLabel("0:00")
	var record *recordButton
	work := make(chan func(), 64)
	var physicalMu sync.Mutex
	physicalDown := map[echo.Source]bool{}
	send := func(fn func()) { work <- fn }
	var replay, stop, save, discard *widget.Button
	var mode *widget.Select
	var auto, top *widget.Check
	initializing := true
	update := func() {
		s := m.Snapshot()
		if s.Phase == echo.Recording {
			s.Frames = b.CapturedFrames()
		}
		fyne.Do(func() {
			switch s.Phase {
			case echo.Empty:
				status.SetText("Ready — no recording")
			case echo.Ready:
				status.SetText("Ready — recording available")
			case echo.Starting:
				status.SetText("Starting microphone…")
			case echo.Recording:
				status.SetText("Recording")
			case echo.Stopping:
				status.SetText("Stopping…")
			case echo.Playing:
				status.SetText("Playing")
			}
			if s.Message != "" {
				status.SetText(status.Text + " — " + s.Message)
			}
			duration.SetText(fmt.Sprintf("%d:%02d", s.Frames/echo.SampleRate/60, s.Frames/echo.SampleRate%60))
			if s.Phase == echo.Recording {
				record.SetText("Stop recording")
			} else {
				record.SetText("Record")
			}
			busy := s.Phase == echo.Starting || s.Phase == echo.Stopping || s.Saving
			if busy {
				record.Disable()
			} else {
				record.Enable()
			}
			if (s.Phase == echo.Ready || s.Phase == echo.Playing) && !s.Saving {
				replay.Enable()
				save.Enable()
				discard.Enable()
			} else {
				replay.Disable()
				save.Disable()
				discard.Disable()
			}
			if s.Phase == echo.Playing && !s.Saving {
				stop.Enable()
			} else {
				stop.Disable()
			}
			if s.Phase == echo.Recording || busy {
				mode.Disable()
				top.Disable()
			} else {
				mode.Enable()
				top.Enable()
			}
		})
	}
	act := func(a echo.InputAction) {
		switch a {
		case echo.StartAction:
			fyne.Do(func() { status.SetText("Starting microphone…") })
			if err := wf.Start(); err != nil {
				fyne.Do(func() { dialog.ShowError(echo.ExplainCaptureError(err), w) })
			}
		case echo.StopAction:
			fyne.Do(func() { status.SetText("Stopping…") })
			if err := wf.Stop(echo.NormalStop); err != nil {
				fyne.Do(func() { dialog.ShowError(err, w) })
			}
		case echo.InterruptedStopAction:
			_ = wf.Stop(echo.FocusLossStop)
		}
		update()
	}
	press := func(src echo.Source) {
		physicalMu.Lock()
		if physicalDown[src] {
			physicalMu.Unlock()
			return
		}
		physicalDown[src] = true
		physicalMu.Unlock()
		work <- func() { act(input.Press(src, m.Snapshot().Phase == echo.Recording)) }
	}
	release := func(src echo.Source) {
		physicalMu.Lock()
		if !physicalDown[src] {
			physicalMu.Unlock()
			return
		}
		delete(physicalDown, src)
		physicalMu.Unlock()
		work <- func() { act(input.Release(src)) }
	}
	record = newRecordButton(func() { press(echo.Mouse) }, func() { release(echo.Mouse) })
	replay = widget.NewButton("Replay", func() { send(func() { _ = wf.Replay(); update() }) })
	stop = widget.NewButton("Stop playback", func() { send(func() { _ = wf.StopPlayback(); update() }) })
	discard = widget.NewButton("Discard", func() { send(func() { _ = wf.Discard(); update() }) })
	finishSave := func(token uint64) { send(func() { m.EndSave(token); update() }) }
	startSave := func() {
		send(func() {
			token, pcm, err := m.BeginSave()
			if err != nil {
				return
			}
			update()
			fyne.Do(func() {
				folder := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
					if err != nil || uri == nil {
						finishSave(token)
						if err != nil {
							dialog.ShowError(err, w)
						}
						return
					}
					if uri.Scheme() != "file" {
						finishSave(token)
						dialog.ShowError(fmt.Errorf("choose a local folder"), w)
						return
					}
					entry := widget.NewEntry()
					entry.SetText(time.Now().Format("echo-20060102-150405.wav"))
					form := dialog.NewForm("Save WAV", "Save", "Cancel", []*widget.FormItem{widget.NewFormItem("File name", entry)}, func(ok bool) {
						if !ok {
							finishSave(token)
							return
						}
						name := strings.TrimSpace(entry.Text)
						if name == "" || filepath.Base(name) != name || name == "." || name == ".." {
							finishSave(token)
							dialog.ShowError(fmt.Errorf("enter a file name without a path"), w)
							return
						}
						if !strings.EqualFold(filepath.Ext(name), ".wav") {
							name += ".wav"
						}
						path := filepath.Join(uri.Path(), name)
						write := func(confirmed os.FileInfo) {
							send(func() {
								if !m.SaveActive(token) {
									return
								}
								var saveErr error
								if confirmed == nil {
									saveErr = echo.SaveNewWAV(path, pcm, echo.SampleRate, echo.Channels)
								} else {
									saveErr = echo.SaveConfirmedWAV(path, confirmed, pcm, echo.SampleRate, echo.Channels)
								}
								m.EndSave(token)
								update()
								fyne.Do(func() {
									if saveErr != nil {
										dialog.ShowError(saveErr, w)
									} else {
										dialog.ShowInformation("Saved", "WAV export completed.", w)
									}
								})
							})
						}
						info, statErr := os.Lstat(path)
						if os.IsNotExist(statErr) {
							write(nil)
							return
						}
						if statErr != nil {
							finishSave(token)
							dialog.ShowError(statErr, w)
							return
						}
						if !info.Mode().IsRegular() {
							finishSave(token)
							dialog.ShowError(fmt.Errorf("destination is not a regular file"), w)
							return
						}
						dialog.ShowConfirm("Replace file?", "Replace the existing WAV at this location?", func(yes bool) {
							if yes {
								write(info)
							} else {
								finishSave(token)
							}
						}, w)
					}, w)
					form.Show()
				}, w)
				folder.Show()
			})
		})
	}
	save = widget.NewButton("Save WAV", startSave)
	mode = widget.NewSelect([]string{"Toggle", "Hold"}, func(value string) {
		if initializing {
			return
		}
		send(func() {
			next := echo.Toggle
			if value == "Hold" {
				next = echo.Hold
			}
			s := m.Snapshot()
			blocked := s.Saving || s.Phase == echo.Starting || s.Phase == echo.Recording || s.Phase == echo.Stopping
			if !blocked && input.SetMode(next, false) {
				prefs.SetString("mode", strings.ToLower(value))
			} else {
				current := "Toggle"
				if input.Mode == echo.Hold {
					current = "Hold"
				}
				fyne.Do(func() { initializing = true; mode.SetSelected(current); initializing = false })
			}
		})
	})
	if settings.Mode == echo.Hold {
		mode.SetSelected("Hold")
	} else {
		mode.SetSelected("Toggle")
	}
	auto = widget.NewCheck("Play after recording", func(on bool) {
		if !initializing {
			send(func() { m.SetAutoPlay(on); prefs.SetString("autoplay", fmt.Sprint(on)) })
		}
	})
	auto.SetChecked(settings.AutoPlay)
	top = widget.NewCheck("Always on top (restart required)", func(on bool) {
		if initializing {
			return
		}
		send(func() {
			s := m.Snapshot()
			if s.Saving || s.Phase == echo.Starting || s.Phase == echo.Recording || s.Phase == echo.Stopping {
				current := prefs.String("topmost") == "true"
				fyne.Do(func() { initializing = true; top.SetChecked(current); initializing = false })
				return
			}
			prefs.SetString("topmost", fmt.Sprint(on))
			fyne.Do(func() { dialog.ShowInformation("Restart required", "Restart Echo to apply always on top.", w) })
		})
	})
	top.SetChecked(settings.AlwaysOnTop)
	initializing = false
	w.SetContent(container.NewVBox(status, duration, record, container.NewHBox(replay, stop, save, discard), mode, auto, top))
	w.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierSuper}, func(fyne.Shortcut) { startSave() })
	w.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierSuper}, func(fyne.Shortcut) { send(func() { _ = wf.Shutdown(); fyne.Do(a.Quit) }) })
	if c, ok := w.Canvas().(desktop.Canvas); ok {
		c.SetOnKeyDown(func(e *fyne.KeyEvent) {
			if m.Snapshot().Saving {
				return
			}
			switch e.Name {
			case fyne.KeySpace:
				press(echo.Space)
			case fyne.KeyR:
				send(func() { _ = wf.Replay(); update() })
			case fyne.KeyEscape:
				send(func() {
					if m.Snapshot().Phase == echo.Playing {
						_ = wf.StopPlayback()
					} else {
						_ = wf.Discard()
					}
					update()
				})
			}
		})
		c.SetOnKeyUp(func(e *fyne.KeyEvent) {
			if e.Name == fyne.KeySpace {
				release(echo.Space)
			}
		})
	}
	w.SetCloseIntercept(func() { send(func() { _ = wf.Shutdown(); fyne.Do(a.Quit) }) })
	a.Lifecycle().SetOnExitedForeground(func() {
		physicalMu.Lock()
		clear(physicalDown)
		physicalMu.Unlock()
		work <- func() { act(input.FocusLost()) }
	})
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		var playbackEnd time.Time
		var playbackToken uint64
		for {
			select {
			case fn := <-work:
				fn()
			case <-ticker.C:
				s := m.Snapshot()
				if s.Phase == echo.Recording {
					if b.AtLimit() {
						input.LimitReached()
						_ = wf.Stop(echo.LimitStop)
					} else if b.CaptureInterrupted() {
						_ = wf.CaptureInterrupted()
					}
				}
				if s.Phase == echo.Playing && b.PlaybackInterrupted() {
					wf.PlaybackEnded(wf.PlaybackToken(), fmt.Errorf("playback device interrupted"))
					playbackEnd = time.Time{}
				} else if s.Phase == echo.Playing && b.PlaybackFilled() {
					if token := wf.PlaybackToken(); token != playbackToken {
						playbackToken = token
						playbackEnd = time.Time{}
					}
					if playbackEnd.IsZero() {
						playbackEnd = time.Now().Add(200 * time.Millisecond)
					}
					if time.Now().After(playbackEnd) {
						wf.PlaybackEnded(wf.PlaybackToken(), nil)
						playbackEnd = time.Time{}
					}
				} else {
					playbackEnd = time.Time{}
				}
				update()
			}
		}
	}()
	update()
	w.ShowAndRun()
}
