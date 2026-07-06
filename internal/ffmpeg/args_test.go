package ffmpeg

import (
	"strings"
	"testing"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
)

func testConfig() *config.Config {
	cfg := config.Default()
	cfg.Outputs = []config.OutputConfig{
		{URL: "rtmp://127.0.0.1/live/a"},
		{URL: "rtmp://127.0.0.1/live/b"},
	}
	cfg.Fallback.ImageAudio.Image = "standby.png"
	cfg.Fallback.ImageAudio.AudioFile = "standby.mp3"
	return cfg
}

func TestBuildLocalTeeOutput(t *testing.T) {
	got := BuildLocalTeeOutput([]string{
		"udp://127.0.0.1:15000?pkt_size=1316",
		"udp://127.0.0.1:15001?pkt_size=1316",
	})
	if !strings.Contains(got, "[f=mpegts:onfail=ignore]udp://127.0.0.1:15000?pkt_size=1316") {
		t.Fatalf("missing first output: %s", got)
	}
	if !strings.Contains(got, "|[f=mpegts:onfail=ignore]udp://127.0.0.1:15001?pkt_size=1316") {
		t.Fatalf("missing tee separator/second output: %s", got)
	}
}

func TestBuildLiveSourceArgs(t *testing.T) {
	args := strings.Join(BuildLiveSourceArgs(testConfig(), []string{"udp://127.0.0.1:15000?pkt_size=1316"}), " ")
	for _, want := range []string{
		"-listen 1",
		"-progress pipe:1",
		"-f tee",
		"[f=mpegts:onfail=ignore]udp://127.0.0.1:15000?pkt_size=1316",
		"libx264",
		"aac",
	} {
		if !strings.Contains(args, want) {
			t.Fatalf("args missing %q: %s", want, args)
		}
	}
}

func TestBuildLiveArgsUsesAuthenticatedIngestURL(t *testing.T) {
	cfg := testConfig()
	cfg.Ingest.Listen = "rtmp://0.0.0.0:1935/live"
	cfg.Ingest.Auth.Enabled = true
	cfg.Ingest.Auth.StreamKey = "secret_123"

	args := strings.Join(BuildLiveSourceArgs(cfg, []string{"udp://127.0.0.1:15000?pkt_size=1316"}), " ")
	if !strings.Contains(args, "rtmp://0.0.0.0:1935/live/secret_123") {
		t.Fatalf("args missing authenticated ingest URL: %s", args)
	}
}

func TestBuildArgsUsesAuthenticatedOutputURL(t *testing.T) {
	cfg := testConfig()
	cfg.Outputs = []config.OutputConfig{
		{
			URL: "rtmp://push.example/live",
			Auth: config.OutputAuthConfig{
				Enabled:   true,
				Username:  "user",
				Password:  "pass",
				StreamKey: "stream_123",
			},
		},
	}

	args := strings.Join(BuildOutputArgs("udp://127.0.0.1:15000?fifo_size=1000000&overrun_nonfatal=1", cfg.Outputs[0].PushURL()), " ")
	if !strings.Contains(args, "rtmp://user:pass@push.example/live/stream_123") {
		t.Fatalf("args missing authenticated output URL: %s", args)
	}
	if !strings.Contains(args, "-c copy") {
		t.Fatalf("output worker should stream copy encoded local input: %s", args)
	}
}

func TestRedactText(t *testing.T) {
	got := redactText("rtmp://0.0.0.0:1935/live/secret_123", []string{"secret_123"})
	if got != "rtmp://0.0.0.0:1935/live/***" {
		t.Fatalf("redactText() = %q", got)
	}
}

func TestBuildFallbackArgs(t *testing.T) {
	cfg := testConfig()
	imageAudio := strings.Join(BuildImageAudioSourceArgs(cfg, []string{"udp://127.0.0.1:15000?pkt_size=1316"}), " ")
	if !strings.Contains(imageAudio, "-loop 1") || !strings.Contains(imageAudio, "-stream_loop -1") {
		t.Fatalf("image audio args missing loop controls: %s", imageAudio)
	}
	if !strings.Contains(imageAudio, "standby.mp3") {
		t.Fatalf("image audio args missing audio file: %s", imageAudio)
	}
	if strings.Contains(imageAudio, "-f concat") || strings.Contains(imageAudio, "audio.ffconcat") {
		t.Fatalf("image audio args should not use concat playlist: %s", imageAudio)
	}

	video := strings.Join(BuildVideoDirSourceArgs(cfg, "video.ffconcat", []string{"udp://127.0.0.1:15000?pkt_size=1316"}), " ")
	if !strings.Contains(video, "-f concat") || !strings.Contains(video, "video.ffconcat") {
		t.Fatalf("video args missing concat input: %s", video)
	}
}
