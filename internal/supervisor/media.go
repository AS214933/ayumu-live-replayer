package supervisor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
	"github.com/xiexilin/ayumu-live-replayer/internal/ffmpeg"
)

func ValidateMedia(cfg *config.Config) error {
	switch cfg.Fallback.Mode {
	case config.FallbackImageAudio:
		info, err := os.Stat(cfg.Fallback.ImageAudio.Image)
		if err != nil {
			return fmt.Errorf("fallback image: %w", err)
		}
		if info.IsDir() {
			return fmt.Errorf("fallback image is a directory: %s", cfg.Fallback.ImageAudio.Image)
		}
		files, err := ffmpeg.ScanSupportedFiles(cfg.Fallback.ImageAudio.AudioDir, ffmpeg.SupportedAudioExts)
		if err != nil {
			return fmt.Errorf("scan audio_dir: %w", err)
		}
		if len(files) == 0 {
			return fmt.Errorf("audio_dir contains no supported audio files: %s", cfg.Fallback.ImageAudio.AudioDir)
		}
	case config.FallbackVideoDir:
		files, err := ffmpeg.ScanSupportedFiles(cfg.Fallback.VideoDir.Dir, ffmpeg.SupportedVideoExts)
		if err != nil {
			return fmt.Errorf("scan video_dir: %w", err)
		}
		if len(files) == 0 {
			return fmt.Errorf("video_dir contains no supported video files: %s", cfg.Fallback.VideoDir.Dir)
		}
	default:
		return fmt.Errorf("unsupported fallback mode: %s", cfg.Fallback.Mode)
	}
	return nil
}

func buildFallbackSourceArgs(cfg *config.Config, tempDir string, localOutputs []string) ([]string, error) {
	switch cfg.Fallback.Mode {
	case config.FallbackImageAudio:
		files, err := ffmpeg.ScanSupportedFiles(cfg.Fallback.ImageAudio.AudioDir, ffmpeg.SupportedAudioExts)
		if err != nil {
			return nil, err
		}
		playlist := filepath.Join(tempDir, "audio.ffconcat")
		if err := ffmpeg.WriteConcatPlaylist(files, playlist); err != nil {
			return nil, err
		}
		return ffmpeg.BuildImageAudioSourceArgs(cfg, playlist, localOutputs), nil
	case config.FallbackVideoDir:
		files, err := ffmpeg.ScanSupportedFiles(cfg.Fallback.VideoDir.Dir, ffmpeg.SupportedVideoExts)
		if err != nil {
			return nil, err
		}
		playlist := filepath.Join(tempDir, "video.ffconcat")
		if err := ffmpeg.WriteConcatPlaylist(files, playlist); err != nil {
			return nil, err
		}
		return ffmpeg.BuildVideoDirSourceArgs(cfg, playlist, localOutputs), nil
	default:
		return nil, fmt.Errorf("unsupported fallback mode: %s", cfg.Fallback.Mode)
	}
}
