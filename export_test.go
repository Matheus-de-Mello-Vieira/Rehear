package rehear

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveNewWAVAndExistingDestination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "voice.wav")
	pcm := []byte{1, 2, 3, 4}
	if err := SaveNewWAV(path, pcm, SampleRate, Channels); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data[44:], pcm) {
		t.Fatal("invalid export", err)
	}
	if err := SaveNewWAV(path, []byte{9, 9}, SampleRate, Channels); err == nil {
		t.Fatal("overwrote existing file")
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(again, data) {
		t.Fatal("existing file changed")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("staging file remains")
	}
}

func TestSaveNewWAVFailureCleansStage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "voice.wav")
	if err := SaveNewWAV(path, []byte{1}, SampleRate, Channels); !errors.Is(err, ErrPCM) {
		t.Fatal("expected format error", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("partial export remains")
	}
}

func TestConfirmedOverwriteRequiresSameDestination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "voice.wav")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Lstat(path)
	if err := SaveConfirmedWAV(path, before, []byte{1, 2}, SampleRate, Channels); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if len(data) != 46 || string(data[:4]) != "RIFF" {
		t.Fatal("bad replacement")
	}
	if err := SaveConfirmedWAV(path, before, []byte{3, 4}, SampleRate, Channels); err == nil {
		t.Fatal("accepted changed file")
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(data, again) {
		t.Fatal("changed destination overwritten")
	}
}

func TestConfirmedOverwriteRejectsModifiedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "voice.wav")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	confirmed, _ := os.Lstat(path)
	if err := os.WriteFile(path, []byte("modified content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SaveConfirmedWAV(path, confirmed, []byte{1, 2}, SampleRate, Channels); err == nil {
		t.Fatal("accepted modified destination")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "modified content" {
		t.Fatal("modified destination destroyed")
	}
}

type failingCloser struct {
	bytes.Buffer
	syncErr, closeErr error
	closed            bool
}

func (f *failingCloser) Sync() error  { return f.syncErr }
func (f *failingCloser) Close() error { f.closed = true; return f.closeErr }

func TestExportReportsSyncAndCloseFailures(t *testing.T) {
	syncErr := errors.New("sync failed")
	closeErr := errors.New("close failed")
	f := &failingCloser{syncErr: syncErr, closeErr: closeErr}
	err := writeAndCloseWAV(f, []byte{1, 2}, SampleRate, Channels)
	if !errors.Is(err, syncErr) || !errors.Is(err, closeErr) || !f.closed {
		t.Fatal("lost write failure", err)
	}
}
