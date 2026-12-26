package rehear

import (
	"errors"
	"sync"
)

// Backend methods run on the workflow caller's worker goroutine, never on the
// GUI or an audio data callback. StopCapture returns the bounded PCM collected
// by the backend, including complete frames available after an interruption.
type Backend interface {
	StartCapture() error
	StopCapture() ([]byte, error)
	StartPlayback([]byte) error
	StopPlayback() error
}

// Workflow serializes user actions and backend lifecycle. A native adapter
// must queue callback completion events onto its worker, then call these
// methods there. Its data callback must not call Workflow or Model directly.
type Workflow struct {
	mu           sync.Mutex
	model        *Model
	backend      Backend
	captureToken uint64
	playToken    uint64
	closed       bool
}

func NewWorkflow(model *Model, backend Backend) *Workflow {
	return &Workflow{model: model, backend: backend}
}

func (w *Workflow) Start() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrUnavailable
	}
	token, wasPlaying, err := w.model.BeginCapture()
	if err != nil {
		return err
	}
	if wasPlaying {
		if err := w.backend.StopPlayback(); err != nil {
			w.playToken = 0
			w.model.CaptureStartFailed(token, err)
			return err
		}
		w.playToken = 0
	}
	if err := w.backend.StartCapture(); err != nil {
		w.model.CaptureStartFailed(token, err)
		return err
	}
	w.captureToken = token
	w.model.CaptureStarted(token)
	return nil
}

func (w *Workflow) Stop(reason StopReason) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrUnavailable
	}
	return w.stopLocked(reason)
}

func (w *Workflow) stopLocked(reason StopReason) error {
	token := w.captureToken
	if token == 0 || !w.model.BeginStop(token, reason) {
		return ErrUnavailable
	}
	pcm, stopErr := w.backend.StopCapture()
	w.captureToken = 0
	limit := w.model.AppendFrames(token, pcm)
	if limit && reason == NormalStop {
		reason = LimitStop
		w.model.SetStopReason(token, reason)
	}
	auto := w.model.CaptureStopped(token, stopErr)
	if auto {
		if err := w.playLocked(); err != nil {
			return errors.Join(stopErr, err)
		}
	}
	return stopErr
}

// CaptureInterrupted handles a device failure after capture started.
func (w *Workflow) CaptureInterrupted() error { return w.Stop(CaptureErrorStop) }

func (w *Workflow) Replay() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrUnavailable
	}
	if w.model.Snapshot().Saving {
		return ErrUnavailable
	}
	if w.model.Snapshot().Phase == Playing {
		if err := w.backend.StopPlayback(); err != nil {
			w.model.PlaybackEnded(w.playToken, err)
			w.playToken = 0
			return err
		}
		w.model.StopPlayback()
		w.playToken = 0
	}
	return w.playLocked()
}

func (w *Workflow) playLocked() error {
	token, pcm, err := w.model.BeginPlayback()
	if err != nil {
		return err
	}
	if err := w.backend.StartPlayback(pcm); err != nil {
		w.model.PlaybackEnded(token, err)
		return err
	}
	w.playToken = token
	return nil
}

func (w *Workflow) PlaybackEnded(token uint64, err error) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return false
	}
	if token != w.playToken {
		return false
	}
	err = errors.Join(err, w.backend.StopPlayback())
	w.playToken = 0
	return w.model.PlaybackEnded(token, err)
}

func (w *Workflow) PlaybackToken() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.playToken
}

func (w *Workflow) StopPlayback() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrUnavailable
	}
	if w.model.Snapshot().Saving || w.model.Snapshot().Phase != Playing {
		return ErrUnavailable
	}
	if err := w.backend.StopPlayback(); err != nil {
		w.model.PlaybackEnded(w.playToken, err)
		w.playToken = 0
		return err
	}
	w.model.StopPlayback()
	w.playToken = 0
	return nil
}

func (w *Workflow) Discard() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrUnavailable
	}
	if w.model.Snapshot().Saving {
		return ErrUnavailable
	}
	if w.model.Snapshot().Phase == Playing {
		if err := w.backend.StopPlayback(); err != nil {
			w.model.PlaybackEnded(w.playToken, err)
			w.playToken = 0
			return err
		}
		w.playToken = 0
	}
	if !w.model.Discard() {
		return ErrUnavailable
	}
	return nil
}

// Shutdown stops active devices before releasing the in-memory recording.
// Backend stop methods must release their native device even when they return
// an error. A late completion is ignored after the model token advances.
func (w *Workflow) Shutdown() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	var err error
	if w.captureToken != 0 {
		_, stopErr := w.backend.StopCapture()
		err = errors.Join(err, stopErr)
		w.captureToken = 0
	}
	if w.playToken != 0 {
		err = errors.Join(err, w.backend.StopPlayback())
		w.playToken = 0
	}
	w.model.Close()
	return err
}
