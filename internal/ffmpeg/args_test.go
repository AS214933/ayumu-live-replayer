package ffmpeg

import (
	"strings"
	"testing"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
)

func testConfig() *config.Config {
	cfg := config.Default()
	cfg.Outputs = []string{
		"rtmp://127.0.0.1/live/a",
		"rtmp://127.0.0.1/live/b",
	}
	cfg.Fallback.ImageAudio.Image = "standby.png"
	cfg.Fallback.ImageAudio.AudioDir = "audio"
	return cfg
}

func TestBuildTeeOutput(t *testing.T) {
	got := BuildTeeOutput([]string{
		"rtmp://127.0.0.1/live/a",
		"rtmp://127.0.0.1/live/b",
	})
	if !strings.Contains(got, "[f=flv:onfail=ignore]rtmp://127.0.0.1/live/a") {
		t.Fatalf("missing first output: %s", got)
	}
	if !strings.Contains(got, "|[f=flv:onfail=ignore]rtmp://127.0.0.1/live/b") {
		t.Fatalf("missing tee separator/second output: %s", got)
	}
}

func TestBuildLiveArgs(t *testing.T) {
	args := strings.Join(BuildLiveArgs(testConfig()), " ")
	for _, want := range []string{
		"-listen 1",
		"-progress pipe:1",
		"-f tee",
		"-use_fifo 1",
		"attempt_recovery=1",
		"libx264",
		"aac",
	} {
		if !strings.Contains(args, want) {
			t.Fatalf("args missing %q: %s", want, args)
		}
	}
}

func TestBuildFallbackArgs(t *testing.T) {
	cfg := testConfig()
	imageAudio := strings.Join(BuildImageAudioArgs(cfg, "audio.ffconcat"), " ")
	if !strings.Contains(imageAudio, "-loop 1") || !strings.Contains(imageAudio, "-stream_loop -1") {
		t.Fatalf("image audio args missing loop controls: %s", imageAudio)
	}

	video := strings.Join(BuildVideoDirArgs(cfg, "video.ffconcat"), " ")
	if !strings.Contains(video, "-f concat") || !strings.Contains(video, "video.ffconcat") {
		t.Fatalf("video args missing concat input: %s", video)
	}
}
