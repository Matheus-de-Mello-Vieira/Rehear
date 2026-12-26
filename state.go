package rehear

import (
	"errors"
	"sync"
)

const (
	SampleRate     = 48000
	Channels       = 1
	BytesPerSample = 2
	MaxFrames      = SampleRate * 60 * 10
)

type Phase uint8

const (
	Empty Phase = iota
	Ready
	Starting
	Recording
	Stopping
	Playing
)

type StopReason uint8

const (
	NormalStop StopReason = iota
	LimitStop
	FocusLossStop
	CaptureErrorStop
)

var ErrUnavailable = errors.New("action unavailable in current state")

// Model owns one logical recording. All public methods serialize transitions.
// Native start/stop work belongs outside this lock; completions carry a token.
type Model struct {
	mu         sync.Mutex
	phase      Phase
	token      uint64
	previous   []byte
	current    []byte
	autoPlay   bool
	stopReason StopReason
	message    string
	saving     bool
	saveToken  uint64
}

type Snapshot struct {
	Phase   Phase
	Token   uint64
	Frames  int
	Message string
	Saving  bool
}

func NewModel(autoPlay bool) *Model { return &Model{autoPlay: autoPlay} }

func (m *Model) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	frames := len(m.previous) / BytesPerSample
	if m.phase == Recording || m.phase == Stopping {
		frames = len(m.current) / BytesPerSample
	}
	return Snapshot{m.phase, m.token, frames, m.message, m.saving}
}

func (m *Model) SetAutoPlay(on bool) { m.mu.Lock(); m.autoPlay = on; m.mu.Unlock() }

// BeginCapture returns a new token. The caller must stop playback before
// opening capture if the prior phase was Playing.
func (m *Model) BeginCapture() (uint64, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saving || (m.phase != Empty && m.phase != Ready && m.phase != Playing) {
		return 0, false, ErrUnavailable
	}
	wasPlaying := m.phase == Playing
	m.token++
	m.phase = Starting
	m.message = ""
	return m.token, wasPlaying, nil
}

func (m *Model) CaptureStarted(token uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token != token || m.phase != Starting {
		return false
	}
	m.previous = nil
	m.current = make([]byte, 0, MaxFrames*BytesPerSample)
	m.phase = Recording
	return true
}

func (m *Model) CaptureStartFailed(token uint64, err error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token != token || m.phase != Starting {
		return false
	}
	m.phase = m.retainedPhase()
	m.message = err.Error()
	return true
}

// AppendFrames copies complete frames into bounded app-owned memory. A true
// return means the cap was reached and the device should stop outside callback.
func (m *Model) AppendFrames(token uint64, pcm []byte) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token != token || (m.phase != Recording && m.phase != Stopping) {
		return false
	}
	space := MaxFrames*BytesPerSample - len(m.current)
	n := len(pcm) - len(pcm)%BytesPerSample
	if n > space {
		n = space
	}
	m.current = append(m.current, pcm[:n]...)
	return len(m.current) == MaxFrames*BytesPerSample
}

func (m *Model) BeginStop(token uint64, reason StopReason) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if token != m.token || m.phase != Recording {
		return false
	}
	m.phase = Stopping
	m.stopReason = reason
	return true
}

func (m *Model) SetStopReason(token uint64, reason StopReason) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if token != m.token || m.phase != Stopping {
		return false
	}
	m.stopReason = reason
	return true
}

// CaptureStopped returns whether automatic playback should start. The caller
// must report playback start/completion with the same token.
func (m *Model) CaptureStopped(token uint64, stopErr error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if token != m.token || m.phase != Stopping {
		return false
	}
	m.previous = m.current
	m.current = nil
	m.phase = m.retainedPhase()
	if stopErr != nil {
		m.message = stopErr.Error()
	} else if m.stopReason == CaptureErrorStop {
		m.message = "Recording interrupted; check the microphone and retry"
	} else if m.stopReason == FocusLossStop {
		m.message = "Recording stopped when the window lost focus"
	}
	if m.stopReason == CaptureErrorStop || m.stopReason == FocusLossStop || stopErr != nil {
		return false
	}
	if m.stopReason == LimitStop {
		m.message = "Maximum recording duration reached"
	}
	return m.phase == Ready && m.autoPlay
}

func (m *Model) BeginPlayback() (uint64, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saving || (m.phase != Ready && m.phase != Playing) {
		return 0, nil, ErrUnavailable
	}
	m.token++
	m.phase = Playing
	return m.token, m.previous, nil // immutable until a new capture successfully starts
}

func (m *Model) PlaybackEnded(token uint64, err error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if token != m.token || m.phase != Playing {
		return false
	}
	m.phase = Ready
	if err != nil {
		m.message = err.Error()
	}
	return true
}

func (m *Model) StopPlayback() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saving || m.phase != Playing {
		return false
	}
	m.token++
	m.phase = Ready
	return true
}

func (m *Model) Discard() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saving || (m.phase != Ready && m.phase != Playing) {
		return false
	}
	m.token++
	m.previous = nil
	m.phase = Empty
	m.message = ""
	return true
}

// BeginSave gates conflicting commands while the dialog and write are active.
// PlaybackEnded remains allowed so audio can finish naturally during Save.
func (m *Model) BeginSave() (uint64, []byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saving || (m.phase != Ready && m.phase != Playing) {
		return 0, nil, ErrUnavailable
	}
	m.saveToken++
	m.saving = true
	return m.saveToken, m.previous, nil
}

func (m *Model) EndSave(token uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.saving || token != m.saveToken {
		return false
	}
	m.saving = false
	return true
}

func (m *Model) SaveActive(token uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saving && m.saveToken == token
}

func (m *Model) retainedPhase() Phase {
	if len(m.previous) == 0 {
		return Empty
	}
	return Ready
}

// Close invalidates pending device and save completions and releases audio.
func (m *Model) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.token++
	m.saveToken++
	m.previous = nil
	m.current = nil
	m.phase = Empty
	m.saving = false
	m.message = ""
}
