package rehear

import (
	"encoding/binary"
	"errors"
	"io"
)

var ErrPCM = errors.New("invalid PCM format or frame alignment")

// WriteWAV writes canonical mono/stereo 16-bit PCM. The caller owns closing
// and staging the destination; this function never writes outside its writer.
func WriteWAV(w io.Writer, pcm []byte, sampleRate, channels int) error {
	if sampleRate <= 0 || channels <= 0 || channels > 2 || len(pcm)%(channels*BytesPerSample) != 0 || uint64(len(pcm)) > 0xffffffff-36 || uint64(sampleRate)*uint64(channels*BytesPerSample) > 0xffffffff {
		return ErrPCM
	}
	blockAlign := channels * BytesPerSample
	header := [44]byte{}
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(36+len(pcm)))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], 1)
	binary.LittleEndian.PutUint16(header[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(header[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(header[28:32], uint32(sampleRate*blockAlign))
	binary.LittleEndian.PutUint16(header[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(header[34:36], 16)
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(len(pcm)))
	if err := writeFull(w, header[:]); err != nil {
		return err
	}
	return writeFull(w, pcm)
}

func writeFull(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, err := w.Write(b)
		if n < 0 || n > len(b) {
			return io.ErrShortWrite
		}
		b = b[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}
