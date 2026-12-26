package rehear

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

func TestWAVHeaderAndSamples(t *testing.T) {
	pcm := []byte{0, 0, 255, 127, 0, 128}
	var b bytes.Buffer
	if err := WriteWAV(&b, pcm, SampleRate, Channels); err != nil {
		t.Fatal(err)
	}
	out := b.Bytes()
	if len(out) != 50 || string(out[:4]) != "RIFF" || string(out[8:12]) != "WAVE" || string(out[36:40]) != "data" {
		t.Fatal("invalid chunks")
	}
	if binary.LittleEndian.Uint32(out[4:8]) != 42 || binary.LittleEndian.Uint16(out[22:24]) != 1 || binary.LittleEndian.Uint32(out[24:28]) != SampleRate || binary.LittleEndian.Uint32(out[28:32]) != 96000 || binary.LittleEndian.Uint32(out[40:44]) != 6 {
		t.Fatal("invalid format")
	}
	if !bytes.Equal(out[44:], pcm) {
		t.Fatal("samples changed")
	}
}

type stalledWriter struct{}

func (stalledWriter) Write([]byte) (int, error) { return 0, nil }

func TestWAVErrors(t *testing.T) {
	if WriteWAV(io.Discard, []byte{1}, SampleRate, 1) != ErrPCM {
		t.Fatal("unaligned PCM")
	}
	if WriteWAV(stalledWriter{}, []byte{1, 2}, SampleRate, 1) != io.ErrShortWrite {
		t.Fatal("short write")
	}
}
