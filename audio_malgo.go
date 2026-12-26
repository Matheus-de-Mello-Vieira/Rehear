package echo

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/gen2brain/malgo"
)

// MalgoBackend owns at most one native device and its context at a time.
// Its callbacks only copy bounded PCM and set flags; device cleanup runs on
// the workflow worker, never inside a native callback.
type MalgoBackend struct {
	mu                  sync.Mutex
	context             *malgo.AllocatedContext
	device              *malgo.Device
	pcm                 []byte
	position            atomic.Int64
	kind                malgo.DeviceType
	limit               atomic.Bool
	interrupted         atomic.Bool
	playbackInterrupted atomic.Bool
	played              atomic.Bool
}

func NewMalgoBackend() *MalgoBackend { return &MalgoBackend{} }
func ExplainCaptureError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrMicrophoneDenied) {
		return fmt.Errorf("microphone access denied. Enable Echo for Mac in System Settings > Privacy & Security > Microphone, then retry: %w", err)
	}
	if errors.Is(err, malgo.ErrAccessDenied) {
		return fmt.Errorf("microphone access denied. Enable Echo for Mac in System Settings > Privacy & Security > Microphone, then retry: %w", err)
	}
	if errors.Is(err, malgo.ErrNoDevice) {
		return fmt.Errorf("no default microphone is available. Connect or select one in System Settings, then retry: %w", err)
	}
	return fmt.Errorf("could not start the microphone. Check its connection and Echo for Mac's access in System Settings > Privacy & Security > Microphone, then retry: %w", err)
}
func (b *MalgoBackend) AtLimit() bool             { return b.limit.Load() }
func (b *MalgoBackend) CaptureInterrupted() bool  { return b.interrupted.Load() }
func (b *MalgoBackend) PlaybackFilled() bool      { return b.played.Load() }
func (b *MalgoBackend) PlaybackInterrupted() bool { return b.playbackInterrupted.Load() }
func (b *MalgoBackend) CapturedFrames() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.kind != malgo.Capture || b.device == nil {
		return 0
	}
	return int(b.position.Load()) / BytesPerSample
}

func (b *MalgoBackend) StartCapture() error {
	if err := requestMicrophonePermission(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.device != nil {
		return ErrUnavailable
	}
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return err
	}
	config := malgo.DefaultDeviceConfig(malgo.Capture)
	config.Capture.Format = malgo.FormatS16
	config.Capture.Channels = Channels
	config.SampleRate = SampleRate
	buffer := make([]byte, MaxFrames*BytesPerSample)
	b.position.Store(0)
	b.limit.Store(false)
	b.interrupted.Store(false)
	callbacks := malgo.DeviceCallbacks{
		Data: func(_, input []byte, _ uint32) {
			framesBytes := len(input) - len(input)%BytesPerSample
			for {
				start := int(b.position.Load())
				if start == len(buffer) {
					b.limit.Store(true)
					return
				}
				n := framesBytes
				if n > len(buffer)-start {
					n = len(buffer) - start
				}
				if b.position.CompareAndSwap(int64(start), int64(start+n)) {
					copy(buffer[start:start+n], input[:n])
					if start+n == len(buffer) {
						b.limit.Store(true)
					}
					return
				}
			}
		},
		Stop: func() { b.interrupted.Store(true) },
	}
	device, err := malgo.InitDevice(ctx.Context, config, callbacks)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	// Start may invoke Data synchronously. Do not hold b.mu here.
	b.context = ctx
	b.device = device
	b.pcm = buffer
	b.kind = malgo.Capture
	b.mu.Unlock()
	err = device.Start()
	b.mu.Lock()
	if err != nil {
		device.Uninit()
		_ = ctx.Uninit()
		ctx.Free()
		b.device = nil
		b.context = nil
		b.pcm = nil
	}
	return err
}

func (b *MalgoBackend) StopCapture() ([]byte, error) {
	b.mu.Lock()
	if b.device == nil || b.kind != malgo.Capture {
		b.mu.Unlock()
		return nil, ErrUnavailable
	}
	device, ctx := b.device, b.context
	b.mu.Unlock()
	err := device.Stop()
	device.Uninit()
	ctxErr := ctx.Uninit()
	ctx.Free()
	b.mu.Lock()
	pcm := b.pcm[:int(b.position.Load())]
	b.device, b.context, b.pcm = nil, nil, nil
	b.mu.Unlock()
	return pcm, errors.Join(err, ctxErr)
}

func (b *MalgoBackend) StartPlayback(pcm []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.device != nil {
		return ErrUnavailable
	}
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return err
	}
	config := malgo.DefaultDeviceConfig(malgo.Playback)
	config.Playback.Format = malgo.FormatS16
	config.Playback.Channels = Channels
	config.SampleRate = SampleRate
	b.position.Store(0)
	b.played.Store(false)
	b.playbackInterrupted.Store(false)
	callbacks := malgo.DeviceCallbacks{Data: func(output, _ []byte, _ uint32) {
		for {
			start := int(b.position.Load())
			if start == len(pcm) {
				clear(output)
				b.played.Store(true)
				return
			}
			n := len(output)
			if n > len(pcm)-start {
				n = len(pcm) - start
			}
			if b.position.CompareAndSwap(int64(start), int64(start+n)) {
				copy(output[:n], pcm[start:start+n])
				clear(output[n:])
				if start+n == len(pcm) {
					b.played.Store(true)
				}
				return
			}
		}
	}, Stop: func() { b.playbackInterrupted.Store(true) }}
	device, err := malgo.InitDevice(ctx.Context, config, callbacks)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return err
	}
	b.context, b.device, b.kind = ctx, device, malgo.Playback
	b.mu.Unlock()
	err = device.Start()
	b.mu.Lock()
	if err != nil {
		device.Uninit()
		_ = ctx.Uninit()
		ctx.Free()
		b.device = nil
		b.context = nil
	}
	return err
}

func (b *MalgoBackend) StopPlayback() error {
	b.mu.Lock()
	if b.device == nil || b.kind != malgo.Playback {
		b.mu.Unlock()
		return ErrUnavailable
	}
	device, ctx := b.device, b.context
	b.mu.Unlock()
	err := device.Stop()
	device.Uninit()
	ctxErr := ctx.Uninit()
	ctx.Free()
	b.mu.Lock()
	b.device, b.context = nil, nil
	b.mu.Unlock()
	return errors.Join(err, ctxErr)
}
