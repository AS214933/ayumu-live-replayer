package supervisor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
		info, err = os.Stat(cfg.Fallback.ImageAudio.AudioFile)
		if err != nil {
			return fmt.Errorf("fallback audio_file: %w", err)
		}
		if info.IsDir() {
			return fmt.Errorf("fallback audio_file is a directory: %s", cfg.Fallback.ImageAudio.AudioFile)
		}
		if _, ok := ffmpeg.SupportedAudioExts[strings.ToLower(filepath.Ext(cfg.Fallback.ImageAudio.AudioFile))]; !ok {
			return fmt.Errorf("fallback audio_file has unsupported extension: %s", cfg.Fallback.ImageAudio.AudioFile)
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
		return ffmpeg.BuildImageAudioSourceArgs(cfg, localOutputs), nil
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
