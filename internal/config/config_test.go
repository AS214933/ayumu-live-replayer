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
    audio_file: standby.mp3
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
	if got, want := cfg.Outputs[0].PushURL(), "rtmp://127.0.0.1/live/out"; got != want {
		t.Fatalf("Outputs[0].PushURL() = %q, want %q", got, want)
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

func TestLoadRejectsMissingImageAudioFile(t *testing.T) {
	_, _, err := Load([]byte(`
outputs:
  - rtmp://127.0.0.1/live/out
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
`))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "fallback.image_audio.audio_file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestIngestAuthBuildsEffectiveListenURL(t *testing.T) {
	cfg, _, err := Load([]byte(`
ingest:
  listen: rtmp://0.0.0.0:1935/live
  auth:
    enabled: true
    stream_key: "secret_123?txSecret=a&txTime=b"
outputs:
  - rtmp://127.0.0.1/live/out
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_file: standby.mp3
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.Ingest.ListenURL(), "rtmp://0.0.0.0:1935/live/secret_123?txSecret=a&txTime=b"; got != want {
		t.Fatalf("ListenURL() = %q, want %q", got, want)
	}
	if got, want := cfg.Ingest.RedactedListenURL(), "rtmp://0.0.0.0:1935/live/***"; got != want {
		t.Fatalf("RedactedListenURL() = %q, want %q", got, want)
	}
}

func TestIngestAuthAcceptsRawStreamKey(t *testing.T) {
	cfg, _, err := Load([]byte(`
ingest:
  auth:
    enabled: true
    stream_key: "bad/key?token=a+b&expires=1"
outputs:
  - rtmp://127.0.0.1/live/out
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_file: standby.mp3
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.Ingest.ListenURL(), "rtmp://0.0.0.0:1935/live/input/bad/key?token=a+b&expires=1"; got != want {
		t.Fatalf("ListenURL() = %q, want %q", got, want)
	}
}

func TestOutputAuthBuildsEffectivePushURL(t *testing.T) {
	cfg, warnings, err := Load([]byte(`
outputs:
  - url: rtmp://push.example/live
    auth:
      enabled: true
      stream_key: "out_123?txSecret=a&txTime=b"
      username: alice
      password: p@ss
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_file: standby.mp3
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}

	output := cfg.Outputs[0]
	if got, want := output.PushURL(), "rtmp://alice:p%40ss@push.example/live/out_123?txSecret=a&txTime=b"; got != want {
		t.Fatalf("PushURL() = %q, want %q", got, want)
	}
	if got, want := output.RedactedPushURL(), "rtmp://***:***@push.example/live/***"; got != want {
		t.Fatalf("RedactedPushURL() = %q, want %q", got, want)
	}
	secrets := strings.Join(cfg.SecretValues(), ",")
	for _, want := range []string{"alice", "p@ss", "p%40ss", "out_123?txSecret=a&txTime=b"} {
		if !strings.Contains(secrets, want) {
			t.Fatalf("SecretValues() missing %q in %q", want, secrets)
		}
	}
}

func TestOutputAuthAcceptsRawStreamKey(t *testing.T) {
	cfg, _, err := Load([]byte(`
outputs:
  - url: rtmp://push.example/live
    auth:
      enabled: true
      stream_key: "bad/key?token=a+b&expires=1"
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_file: standby.mp3
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.Outputs[0].PushURL(), "rtmp://push.example/live/bad/key?token=a+b&expires=1"; got != want {
		t.Fatalf("PushURL() = %q, want %q", got, want)
	}
}

func TestOutputAuthRejectsPasswordWithoutUsername(t *testing.T) {
	_, _, err := Load([]byte(`
outputs:
  - url: rtmp://push.example/live
    auth:
      enabled: true
      password: secret
fallback:
  mode: image_audio
  image_audio:
    image: standby.png
    audio_file: standby.mp3
`))
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "outputs[0].auth.username") {
		t.Fatalf("unexpected error: %v", err)
	}
}
