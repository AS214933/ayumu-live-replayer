package supervisor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
)

func TestValidateMediaImageAudioUsesSingleAudioFile(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "standby.png")
	audio := filepath.Join(dir, "standby.mp3")
	text := filepath.Join(dir, "standby.txt")

	for _, path := range []string{image, audio, text} {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cfg := config.Default()
	cfg.Fallback.Mode = config.FallbackImageAudio
	cfg.Fallback.ImageAudio.Image = image
	cfg.Fallback.ImageAudio.AudioFile = audio

	if err := ValidateMedia(cfg); err != nil {
		t.Fatalf("ValidateMedia() error = %v", err)
	}

	cfg.Fallback.ImageAudio.AudioFile = dir
	if err := ValidateMedia(cfg); err == nil || !strings.Contains(err.Error(), "audio_file is a directory") {
		t.Fatalf("ValidateMedia() directory error = %v", err)
	}

	cfg.Fallback.ImageAudio.AudioFile = text
	if err := ValidateMedia(cfg); err == nil || !strings.Contains(err.Error(), "unsupported extension") {
		t.Fatalf("ValidateMedia() extension error = %v", err)
	}
}
