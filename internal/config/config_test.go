package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, warnings, err := Load([]byte(`
outputs:
  - rtmp://127.0.0.1/live/out
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_dir: audio
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if cfg.Ingest.Listen != "rtmp://0.0.0.0:1935/live/input" {
		t.Fatalf("unexpected ingest default: %s", cfg.Ingest.Listen)
	}
	if cfg.Encode.Width != 1280 || cfg.Encode.Height != 720 || cfg.Encode.FPS != 30 {
		t.Fatalf("unexpected encode defaults: %+v", cfg.Encode)
	}
	if cfg.Timeouts.NoProgress.Duration != 10*time.Second {
		t.Fatalf("unexpected no_progress default: %s", cfg.Timeouts.NoProgress)
	}
}

func TestLoadParsesDurationAndWarnings(t *testing.T) {
	cfg, warnings, err := Load([]byte(`
outputs:
  - rtmp://127.0.0.1/live/out
  - rtmp://127.0.0.1/live/out
fallback:
  mode: video_dir
  video_dir:
    dir: videos
timeouts:
  no_progress: 3s
retry:
  recovery_wait: 750ms
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Timeouts.NoProgress.Duration != 3*time.Second {
		t.Fatalf("unexpected no_progress: %s", cfg.Timeouts.NoProgress)
	}
	if cfg.Retry.RecoveryWait.Duration != 750*time.Millisecond {
		t.Fatalf("unexpected recovery_wait: %s", cfg.Retry.RecoveryWait)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "duplicate output") {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
}

func TestLoadRejectsMissingFallbackFields(t *testing.T) {
	_, _, err := Load([]byte(`
outputs:
  - rtmp://127.0.0.1/live/out
fallback:
  mode: video_dir
`))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "fallback.video_dir.dir") {
		t.Fatalf("unexpected error: %v", err)
	}
}
