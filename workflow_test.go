package rehear

import (
	"errors"
	"reflect"
	"testing"
)

type fakeBackend struct {
	log              []string
	pcm              []byte
	startCaptureErr  error
	stopCaptureErr   error
	startPlaybackErr error
	stopPlaybackErr  error
}

func (f *fakeBackend) StartCapture() error {
	f.log = append(f.log, "start capture")
	return f.startCaptureErr
}
func (f *fakeBackend) StopCapture() ([]byte, error) {
	f.log = append(f.log, "stop capture")
	return f.pcm, f.stopCaptureErr
}
func (f *fakeBackend) StartPlayback([]byte) error {
	f.log = append(f.log, "start playback")
	return f.startPlaybackErr
}
func (f *fakeBackend) StopPlayback() error {
	f.log = append(f.log, "stop playback")
	return f.stopPlaybackErr
}

func TestWorkflowOrderAndRepeatedCapture(t *testing.T) {
	f := &fakeBackend{pcm: []byte{1, 2}}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	if err := w.Start(); err != nil || m.Snapshot().Phase != Recording {
		t.Fatal("start", err)
	}
	if err := w.Stop(NormalStop); err != nil || m.Snapshot().Phase != Playing {
		t.Fatal("auto play", err)
	}
	old := w.PlaybackToken()
	if err := w.Start(); err != nil {
		t.Fatal("repeat", err)
	}
	if w.PlaybackEnded(old, nil) {
		t.Fatal("stale playback event")
	}
	want := []string{"start capture", "stop capture", "start playback", "stop playback", "start capture"}
	if !reflect.DeepEqual(f.log, want) {
		t.Fatalf("order %v", f.log)
	}
}

func TestWorkflowStartAndPlaybackFailures(t *testing.T) {
	f := &fakeBackend{pcm: []byte{1, 2}}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	w.Start()
	w.Stop(NormalStop)
	f.startCaptureErr = errors.New("mic absent")
	if err := w.Start(); err == nil || m.Snapshot().Phase != Ready || m.Snapshot().Frames != 1 {
		t.Fatal("start failure lost recording")
	}
	f.startPlaybackErr = errors.New("speaker absent")
	if err := w.Replay(); err == nil || m.Snapshot().Phase != Ready || m.Snapshot().Frames != 1 {
		t.Fatal("playback failure lost recording")
	}
}

func TestWorkflowInterruptionAndSaveGate(t *testing.T) {
	f := &fakeBackend{pcm: []byte{1, 2}}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	w.Start()
	f.stopCaptureErr = errors.New("mic disconnected")
	if err := w.CaptureInterrupted(); err == nil || m.Snapshot().Phase != Ready || m.Snapshot().Frames != 1 {
		t.Fatal("interruption")
	}
	if len(f.log) != 2 {
		t.Fatal("interruption auto-played")
	}
	id, _, _ := m.BeginSave()
	if err := w.Discard(); err == nil {
		t.Fatal("discard during save")
	}
	if err := w.Start(); err == nil {
		t.Fatal("capture during save")
	}
	m.EndSave(id)
	if err := w.Discard(); err != nil || m.Snapshot().Phase != Empty {
		t.Fatal("discard", err)
	}
}

func TestWorkflowShutdownInvalidatesEvents(t *testing.T) {
	f := &fakeBackend{pcm: []byte{1, 2}}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	w.Start()
	w.Stop(NormalStop)
	token := w.PlaybackToken()
	if err := w.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().Phase != Empty || m.Snapshot().Frames != 0 || w.PlaybackEnded(token, nil) {
		t.Fatal("late event or retained audio")
	}
	if err := w.Start(); err == nil {
		t.Fatal("restarted after shutdown")
	}
	if err := w.Shutdown(); err != nil {
		t.Fatal("second shutdown", err)
	}
	want := []string{"start capture", "stop capture", "start playback", "stop playback"}
	if !reflect.DeepEqual(f.log, want) {
		t.Fatal(f.log)
	}
}

func TestWorkflowShutdownDuringCaptureDiscardsFrames(t *testing.T) {
	f := &fakeBackend{pcm: []byte{1, 2, 3, 4}}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	if err := w.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().Phase != Empty || m.Snapshot().Frames != 0 {
		t.Fatal("audio retained after quit")
	}
	if !reflect.DeepEqual(f.log, []string{"start capture", "stop capture"}) {
		t.Fatal(f.log)
	}
}

func TestWorkflowRepeatedCyclesRetainOnlyLatest(t *testing.T) {
	f := &fakeBackend{}
	m := NewModel(true)
	w := NewWorkflow(m, f)
	for n := 1; n <= 25; n++ {
		f.pcm = make([]byte, n*BytesPerSample)
		if err := w.Start(); err != nil {
			t.Fatal(n, err)
		}
		if err := w.Stop(NormalStop); err != nil {
			t.Fatal(n, err)
		}
		if m.Snapshot().Frames != n {
			t.Fatal("old audio retained", n, m.Snapshot())
		}
		if !w.PlaybackEnded(w.PlaybackToken(), nil) || m.Snapshot().Phase != Ready {
			t.Fatal("completion", n)
		}
	}
}
