package ffmpeg

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
)

func BuildLiveArgs(cfg *config.Config) []string {
	args := baseArgs()
	args = append(args,
		"-listen", "1",
		"-timeout", strconv.Itoa(int(cfg.Timeouts.NoProgress.Duration.Seconds())),
		"-i", cfg.Ingest.ListenURL(),
	)
	args = append(args, encodeArgs(cfg, "0:v:0", "0:a:0?")...)
	args = append(args, teeArgs(cfg)...)
	return args
}

func BuildImageAudioArgs(cfg *config.Config, audioPlaylist string) []string {
	args := baseArgs()
	args = append(args,
		"-re",
		"-loop", "1",
		"-framerate", strconv.Itoa(cfg.Encode.FPS),
		"-i", cfg.Fallback.ImageAudio.Image,
		"-re",
		"-stream_loop", "-1",
		"-f", "concat",
		"-safe", "0",
		"-i", audioPlaylist,
	)
	args = append(args, encodeArgs(cfg, "0:v:0", "1:a:0")...)
	args = append(args, teeArgs(cfg)...)
	return args
}

func BuildVideoDirArgs(cfg *config.Config, videoPlaylist string) []string {
	args := baseArgs()
	args = append(args,
		"-re",
		"-stream_loop", "-1",
		"-f", "concat",
		"-safe", "0",
		"-i", videoPlaylist,
	)
	args = append(args, encodeArgs(cfg, "0:v:0", "0:a:0?")...)
	args = append(args, teeArgs(cfg)...)
	return args
}

func BuildTeeOutput(outputs []string) string {
	parts := make([]string, 0, len(outputs))
	for _, output := range outputs {
		parts = append(parts, "[f=flv:onfail=ignore]"+escapeTeeURL(output))
	}
	return strings.Join(parts, "|")
}

func baseArgs() []string {
	return []string{
		"-hide_banner",
		"-nostdin",
		"-loglevel", "info",
		"-progress", "pipe:1",
	}
}

func encodeArgs(cfg *config.Config, videoMap string, audioMap string) []string {
	filter := fmt.Sprintf(
		"scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,fps=%d,format=yuv420p",
		cfg.Encode.Width,
		cfg.Encode.Height,
		cfg.Encode.Width,
		cfg.Encode.Height,
		cfg.Encode.FPS,
	)

	args := []string{
		"-map", videoMap,
		"-map", audioMap,
		"-vf", filter,
		"-c:v", "libx264",
		"-preset", cfg.Encode.Preset,
		"-b:v", cfg.Encode.VideoBitrate,
		"-maxrate", cfg.Encode.VideoBitrate,
		"-bufsize", bitrateBufSize(cfg.Encode.VideoBitrate),
		"-g", strconv.Itoa(cfg.Encode.GOP),
		"-keyint_min", strconv.Itoa(cfg.Encode.GOP),
		"-sc_threshold", "0",
		"-c:a", "aac",
		"-b:a", cfg.Encode.AudioBitrate,
		"-ar", "44100",
		"-ac", "2",
		"-flvflags", "no_duration_filesize",
	}
	return args
}

func teeArgs(cfg *config.Config) []string {
	return []string{
		"-f", "tee",
		"-use_fifo", "1",
		"-fifo_options", fifoOptions(cfg.Retry.RecoveryWait.Duration),
		BuildTeeOutput(cfg.OutputPushURLs()),
	}
}

func fifoOptions(recoveryWait time.Duration) string {
	wait := recoveryWait.Seconds()
	if wait <= 0 {
		wait = 5
	}
	return strings.Join([]string{
		"attempt_recovery=1",
		"recover_any_error=1",
		"restart_with_keyframe=1",
		"drop_pkts_on_overflow=1",
		"queue_size=120",
		"recovery_wait_time=" + strconv.FormatFloat(wait, 'f', -1, 64),
	}, ":")
}

func bitrateBufSize(videoBitrate string) string {
	lower := strings.ToLower(strings.TrimSpace(videoBitrate))
	if strings.HasSuffix(lower, "k") {
		num, err := strconv.Atoi(strings.TrimSuffix(lower, "k"))
		if err == nil && num > 0 {
			return strconv.Itoa(num*2) + "k"
		}
	}
	if strings.HasSuffix(lower, "m") {
		num, err := strconv.Atoi(strings.TrimSuffix(lower, "m"))
		if err == nil && num > 0 {
			return strconv.Itoa(num*2) + "m"
		}
	}
	return videoBitrate
}

func escapeTeeURL(url string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"|", "\\|",
		"[", "\\[",
		"]", "\\]",
	)
	return replacer.Replace(url)
}
