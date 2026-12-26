package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	rehear "com.matheusmv.rehear"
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
	a := app.NewWithID("com.matheusmv.rehear")
	prefs := a.Preferences()
	raw := map[string]string{}
	for _, key := range []string{"mode", "autoplay", "topmost"} {
		raw[key] = prefs.String(key)
	}
	settings := rehear.ParseSettings(raw)
	m := rehear.NewModel(settings.AutoPlay)
	b := rehear.NewMalgoBackend()
	wf := rehear.NewWorkflow(m, b)
	input := rehear.NewInput(settings.Mode)
	w := a.NewWindow("Rehear")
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
	physicalDown := map[rehear.Source]bool{}
	send := func(fn func()) { work <- fn }
	var replay, stop, save, discard *widget.Button
	var mode *widget.Select
	var auto, top *widget.Check
	initializing := true
	update := func() {
		s := m.Snapshot()
		if s.Phase == rehear.Recording {
			s.Frames = b.CapturedFrames()
		}
		fyne.Do(func() {
			switch s.Phase {
			case rehear.Empty:
				status.SetText("Ready — no recording")
			case rehear.Ready:
				status.SetText("Ready — recording available")
			case rehear.Starting:
				status.SetText("Starting microphone…")
			case rehear.Recording:
				status.SetText("Recording")
			case rehear.Stopping:
				status.SetText("Stopping…")
			case rehear.Playing:
				status.SetText("Playing")
			}
			if s.Message != "" {
				status.SetText(status.Text + " — " + s.Message)
			}
			duration.SetText(fmt.Sprintf("%d:%02d", s.Frames/rehear.SampleRate/60, s.Frames/rehear.SampleRate%60))
			if s.Phase == rehear.Recording {
				record.SetText("Stop recording")
			} else {
				record.SetText("Record")
			}
			busy := s.Phase == rehear.Starting || s.Phase == rehear.Stopping || s.Saving
			if busy {
				record.Disable()
			} else {
				record.Enable()
			}
			if (s.Phase == rehear.Ready || s.Phase == rehear.Playing) && !s.Saving {
				replay.Enable()
				save.Enable()
				discard.Enable()
			} else {
				replay.Disable()
				save.Disable()
				discard.Disable()
			}
			if s.Phase == rehear.Playing && !s.Saving {
				stop.Enable()
			} else {
				stop.Disable()
			}
			if s.Phase == rehear.Recording || busy {
				mode.Disable()
				top.Disable()
			} else {
				mode.Enable()
				top.Enable()
			}
		})
	}
	act := func(a rehear.InputAction) {
		switch a {
		case rehear.StartAction:
			fyne.Do(func() { status.SetText("Starting microphone…") })
			if err := wf.Start(); err != nil {
				fyne.Do(func() { dialog.ShowError(rehear.ExplainCaptureError(err), w) })
			}
		case rehear.StopAction:
			fyne.Do(func() { status.SetText("Stopping…") })
			if err := wf.Stop(rehear.NormalStop); err != nil {
				fyne.Do(func() { dialog.ShowError(err, w) })
			}
		case rehear.InterruptedStopAction:
			_ = wf.Stop(rehear.FocusLossStop)
		}
		update()
	}
	press := func(src rehear.Source) {
		physicalMu.Lock()
		if physicalDown[src] {
			physicalMu.Unlock()
			return
		}
		physicalDown[src] = true
		physicalMu.Unlock()
		work <- func() { act(input.Press(src, m.Snapshot().Phase == rehear.Recording)) }
	}
	release := func(src rehear.Source) {
		physicalMu.Lock()
		if !physicalDown[src] {
			physicalMu.Unlock()
			return
		}
		delete(physicalDown, src)
		physicalMu.Unlock()
		work <- func() { act(input.Release(src)) }
	}
	record = newRecordButton(func() { press(rehear.Mouse) }, func() { release(rehear.Mouse) })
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
					entry.SetText(time.Now().Format("rehear-20060102-150405.wav"))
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
									saveErr = rehear.SaveNewWAV(path, pcm, rehear.SampleRate, rehear.Channels)
								} else {
									saveErr = rehear.SaveConfirmedWAV(path, confirmed, pcm, rehear.SampleRate, rehear.Channels)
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
			next := rehear.Toggle
			if value == "Hold" {
				next = rehear.Hold
			}
			s := m.Snapshot()
			blocked := s.Saving || s.Phase == rehear.Starting || s.Phase == rehear.Recording || s.Phase == rehear.Stopping
			if !blocked && input.SetMode(next, false) {
				prefs.SetString("mode", strings.ToLower(value))
			} else {
				current := "Toggle"
				if input.Mode == rehear.Hold {
					current = "Hold"
				}
				fyne.Do(func() { initializing = true; mode.SetSelected(current); initializing = false })
			}
		})
	})
	if settings.Mode == rehear.Hold {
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
			if s.Saving || s.Phase == rehear.Starting || s.Phase == rehear.Recording || s.Phase == rehear.Stopping {
				current := prefs.String("topmost") == "true"
				fyne.Do(func() { initializing = true; top.SetChecked(current); initializing = false })
				return
			}
			prefs.SetString("topmost", fmt.Sprint(on))
			fyne.Do(func() { dialog.ShowInformation("Restart required", "Restart Rehear to apply always on top.", w) })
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
				press(rehear.Space)
			case fyne.KeyR:
				send(func() { _ = wf.Replay(); update() })
			case fyne.KeyEscape:
				send(func() {
					if m.Snapshot().Phase == rehear.Playing {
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
				release(rehear.Space)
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
				if s.Phase == rehear.Recording {
					if b.AtLimit() {
						input.LimitReached()
						_ = wf.Stop(rehear.LimitStop)
					} else if b.CaptureInterrupted() {
						_ = wf.CaptureInterrupted()
					}
				}
				if s.Phase == rehear.Playing && b.PlaybackInterrupted() {
					wf.PlaybackEnded(wf.PlaybackToken(), fmt.Errorf("playback device interrupted"))
					playbackEnd = time.Time{}
				} else if s.Phase == rehear.Playing && b.PlaybackFilled() {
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
