package ffmpeg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanSupportedFilesSortsByName(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.mp3", "ignore.txt", "A.wav"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	files, err := ScanSupportedFiles(dir, SupportedAudioExts)
	if err != nil {
		t.Fatalf("ScanSupportedFiles() error = %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %v", files)
	}
	if filepath.Base(files[0]) != "A.wav" || filepath.Base(files[1]) != "b.mp3" {
		t.Fatalf("unexpected order: %v", files)
	}
}

func TestWriteConcatPlaylistEscapesPaths(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "playlist.ffconcat")
	file := filepath.Join(dir, "we'ird.mp3")

	if err := WriteConcatPlaylist([]string{file}, out); err != nil {
		t.Fatalf("WriteConcatPlaylist() error = %v", err)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "file '") {
		t.Fatalf("playlist missing file line: %q", text)
	}
	if !strings.Contains(text, "'\\''") {
		t.Fatalf("playlist did not escape quote: %q", text)
	}
}
