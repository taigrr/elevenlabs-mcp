package ximcp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateAudioFilePathSymlinks(t *testing.T) {
	directory := t.TempDir()
	regularPath := filepath.Join(directory, "regular.mp3")
	if err := os.WriteFile(regularPath, []byte("validation fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		target  string
		wantErr bool
	}{
		{name: "regular file", target: regularPath},
		{name: "directory", target: directory, wantErr: true},
		{name: "missing target", target: filepath.Join(directory, "missing.mp3"), wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			linkPath := filepath.Join(t.TempDir(), "audio.mp3")
			if err := os.Symlink(test.target, linkPath); err != nil {
				t.Fatal(err)
			}
			if err := validateAudioFilePath(linkPath); (err != nil) != test.wantErr {
				t.Fatalf("validateAudioFilePath() error = %v, want error = %v", err, test.wantErr)
			}
		})
	}
}
