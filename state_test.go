package rehear

import (
	"errors"
	"testing"
)

func TestCaptureLifecycleAndStaleEvents(t *testing.T) {
	m := NewModel(true)
	id, _, err := m.BeginCapture()
	if err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().Phase != Starting {
		t.Fatal("false active state")
	}
	if !m.CaptureStarted(id) {
		t.Fatal("start rejected")
	}
	m.AppendFrames(id, []byte{1, 2, 3})
	if !m.BeginStop(id, NormalStop) || !m.CaptureStopped(id, nil) {
		t.Fatal("normal stop should auto-play")
	}
	if m.Snapshot().Frames != 1 {
		t.Fatal("incomplete frame retained")
	}
	playID, pcm, err := m.BeginPlayback()
	if err != nil || len(pcm) != 2 {
		t.Fatal("playback", err)
	}
	newID, wasPlaying, err := m.BeginCapture()
	if err != nil || !wasPlaying {
		t.Fatal("record during playback", err)
	}
	if m.PlaybackEnded(playID, nil) {
		t.Fatal("stale playback completion accepted")
	}
	m.CaptureStartFailed(newID, errors.New("device unavailable"))
	if m.Snapshot().Phase != Ready || m.Snapshot().Frames != 1 {
		t.Fatal("failed start lost prior recording")
	}
}

func TestInterruptedEmptyAndLimit(t *testing.T) {
	m := NewModel(true)
	id, _, _ := m.BeginCapture()
	m.CaptureStarted(id)
	m.BeginStop(id, NormalStop)
	if m.CaptureStopped(id, nil) || m.Snapshot().Phase != Empty {
		t.Fatal("empty capture played")
	}
	id, _, _ = m.BeginCapture()
	m.CaptureStarted(id)
	m.AppendFrames(id, []byte{1, 2})
	m.BeginStop(id, CaptureErrorStop)
	if m.CaptureStopped(id, errors.New("input lost")) || m.Snapshot().Phase != Ready {
		t.Fatal("interruption policy")
	}
	id, _, _ = m.BeginCapture()
	m.CaptureStarted(id)
	pcm := make([]byte, MaxFrames*BytesPerSample+2)
	if !m.AppendFrames(id, pcm) {
		t.Fatal("limit not signaled")
	}
	if m.Snapshot().Frames != MaxFrames {
		t.Fatal("buffer exceeded cap")
	}
	m.BeginStop(id, LimitStop)
	if !m.CaptureStopped(id, nil) {
		t.Fatal("limit should honor auto-play")
	}
}

func TestCaptureInterruptionReportsErrorWithoutPlayback(t *testing.T) {
	m := NewModel(true)
	id, _, _ := m.BeginCapture()
	m.CaptureStarted(id)
	m.AppendFrames(id, []byte{1, 2})
	m.BeginStop(id, CaptureErrorStop)
	if m.CaptureStopped(id, nil) {
		t.Fatal("interruption auto-played")
	}
	if m.Snapshot().Phase != Ready || m.Snapshot().Message == "" {
		t.Fatal("interruption not reported")
	}
}

func TestUnavailableActions(t *testing.T) {
	m := NewModel(false)
	if _, _, err := m.BeginSave(); err == nil {
		t.Fatal("exported empty")
	}
	if m.Discard() {
		t.Fatal("discarded empty")
	}
	id, _, _ := m.BeginCapture()
	if _, _, err := m.BeginCapture(); err == nil {
		t.Fatal("duplicate start")
	}
	if m.CaptureStarted(id + 1) {
		t.Fatal("stale start")
	}
}

func TestSaveGatesCommandsAndAllowsNaturalCompletion(t *testing.T) {
	m := NewModel(false)
	id, _, _ := m.BeginCapture()
	m.CaptureStarted(id)
	m.AppendFrames(id, []byte{1, 2})
	m.BeginStop(id, NormalStop)
	m.CaptureStopped(id, nil)
	playID, _, _ := m.BeginPlayback()
	saveID, pcm, err := m.BeginSave()
	if err != nil || len(pcm) != 2 || !m.Snapshot().Saving {
		t.Fatal("save did not start")
	}
	if _, _, err := m.BeginCapture(); err == nil || m.Discard() || m.StopPlayback() {
		t.Fatal("conflicting action during save")
	}
	if _, _, err := m.BeginPlayback(); err == nil {
		t.Fatal("replay during save")
	}
	if !m.PlaybackEnded(playID, nil) || m.Snapshot().Phase != Ready {
		t.Fatal("natural completion blocked")
	}
	if m.EndSave(saveID+1) || !m.Snapshot().Saving {
		t.Fatal("stale save completion accepted")
	}
	m.EndSave(saveID)
	if !m.Discard() {
		t.Fatal("save gate remained")
	}
}
