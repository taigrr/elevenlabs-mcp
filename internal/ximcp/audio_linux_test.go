package ximcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestPlaybackRejectsNamedPipe(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "audio.mp3")
	if err := syscall.Mkfifo(filePath, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateAudioFilePath(filePath); err == nil {
		t.Fatal("expected named pipe to be rejected before playback can block opening it")
	}
	server := &Server{}
	result, _, err := server.play(context.Background(), nil, PlayArgs{FilePath: filePath})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected play tool to report invalid audio file")
	}
	if err := server.PlayAudio(filePath); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("expected regular file validation error, got %v", err)
	}
}

func TestPlaybackRejectsSymlinkToNamedPipe(t *testing.T) {
	directory := t.TempDir()
	pipePath := filepath.Join(directory, "pipe")
	if err := syscall.Mkfifo(pipePath, 0600); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(directory, "audio.mp3")
	if err := os.Symlink(pipePath, linkPath); err != nil {
		t.Fatal(err)
	}
	if err := validateAudioFilePath(linkPath); err == nil {
		t.Fatal("expected symlink to named pipe to be rejected")
	}
	server := &Server{}
	result, _, err := server.play(context.Background(), nil, PlayArgs{FilePath: linkPath})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || !result.IsError {
		t.Fatal("expected play tool to report invalid audio file")
	}
	if err := server.PlayAudio(linkPath); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("expected regular file validation error, got %v", err)
	}
}
