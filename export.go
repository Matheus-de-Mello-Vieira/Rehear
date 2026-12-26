package rehear

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// SaveNewWAV publishes a complete explicit export only if path is absent.
// The caller must obtain path through a save dialog and keep Save active until
// this call returns. Overwrite confirmation and replacement remain UI work.
func SaveNewWAV(path string, pcm []byte, sampleRate, channels int) (err error) {
	if path == "" {
		return errors.New("empty export path")
	}
	staging, err := os.CreateTemp(filepath.Dir(path), ".rehear-export-*")
	if err != nil {
		return err
	}
	stagingPath := staging.Name()
	defer func() {
		if removeErr := os.Remove(stagingPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("export staging file remains at %s: %w", stagingPath, removeErr))
		}
	}()
	if err := writeAndCloseWAV(staging, pcm, sampleRate, channels); err != nil {
		return err
	}
	// A hard link fails atomically if the destination appeared meanwhile.
	if err := os.Link(stagingPath, path); err != nil {
		return err
	}
	return nil
}

// SaveConfirmedWAV replaces a destination only when it still refers to the
// file whose identity was confirmed in the UI. A same-directory staged WAV is
// fully written and closed before replacement. The caller must supply the
// os.FileInfo obtained before presenting the overwrite confirmation.
func SaveConfirmedWAV(path string, confirmed os.FileInfo, pcm []byte, sampleRate, channels int) (err error) {
	if path == "" || confirmed == nil {
		return errors.New("missing confirmed export destination")
	}
	staging, err := os.CreateTemp(filepath.Dir(path), ".rehear-export-*")
	if err != nil {
		return err
	}
	stagingPath := staging.Name()
	defer func() {
		if removeErr := os.Remove(stagingPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("export staging file remains at %s: %w", stagingPath, removeErr))
		}
	}()
	if err := writeAndCloseWAV(staging, pcm, sampleRate, channels); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !current.Mode().IsRegular() || !os.SameFile(current, confirmed) || current.Size() != confirmed.Size() || !current.ModTime().Equal(confirmed.ModTime()) {
		return errors.New("export destination changed after confirmation")
	}
	return os.Rename(stagingPath, path)
}

type syncedWriteCloser interface {
	io.Writer
	Sync() error
	Close() error
}

func writeAndCloseWAV(w syncedWriteCloser, pcm []byte, sampleRate, channels int) error {
	writeErr := WriteWAV(w, pcm, sampleRate, channels)
	if writeErr == nil {
		writeErr = w.Sync()
	}
	return errors.Join(writeErr, w.Close())
}
