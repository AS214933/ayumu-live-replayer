package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	FallbackImageAudio = "image_audio"
	FallbackVideoDir   = "video_dir"
)

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
	default:
		return fmt.Errorf("duration must be a scalar")
	}

	raw := strings.TrimSpace(value.Value)
	if raw == "" {
		d.Duration = 0
		return nil
	}

	parsed, err := time.ParseDuration(raw)
	if err == nil {
		d.Duration = parsed
		return nil
	}

	return fmt.Errorf("parse duration %q: %w", raw, err)
}

func (d Duration) String() string {
	return d.Duration.String()
}

type Config struct {
	Ingest   IngestConfig   `yaml:"ingest"`
	Outputs  []string       `yaml:"outputs"`
	Fallback FallbackConfig `yaml:"fallback"`
	Encode   EncodeConfig   `yaml:"encode"`
	Timeouts TimeoutConfig  `yaml:"timeouts"`
	Retry    RetryConfig    `yaml:"retry"`
	FFmpeg   FFmpegConfig   `yaml:"ffmpeg"`
}

type IngestConfig struct {
	Listen string `yaml:"listen"`
}

type FallbackConfig struct {
	Mode       string             `yaml:"mode"`
	ImageAudio ImageAudioFallback `yaml:"image_audio"`
	VideoDir   VideoDirFallback   `yaml:"video_dir"`
}

type ImageAudioFallback struct {
	Image    string `yaml:"image"`
	AudioDir string `yaml:"audio_dir"`
}

type VideoDirFallback struct {
	Dir string `yaml:"dir"`
}

type EncodeConfig struct {
	Width        int    `yaml:"width"`
	Height       int    `yaml:"height"`
	FPS          int    `yaml:"fps"`
	VideoBitrate string `yaml:"video_bitrate"`
	AudioBitrate string `yaml:"audio_bitrate"`
	GOP          int    `yaml:"gop"`
	Preset       string `yaml:"preset"`
}

type TimeoutConfig struct {
	NoProgress Duration `yaml:"no_progress"`
	StopGrace  Duration `yaml:"stop_grace"`
}

type RetryConfig struct {
	RecoveryWait Duration `yaml:"recovery_wait"`
	RestartWait  Duration `yaml:"restart_wait"`
}

type FFmpegConfig struct {
	FFmpegPath  string `yaml:"path"`
	FFprobePath string `yaml:"ffprobe_path"`
}

func Default() *Config {
	return &Config{
		Ingest: IngestConfig{
			Listen: "rtmp://0.0.0.0:1935/live/input",
		},
		Fallback: FallbackConfig{
			Mode: FallbackImageAudio,
		},
		Encode: EncodeConfig{
			Width:        1280,
			Height:       720,
			FPS:          30,
			VideoBitrate: "2500k",
			AudioBitrate: "128k",
			GOP:          60,
			Preset:       "veryfast",
		},
		Timeouts: TimeoutConfig{
			NoProgress: Duration{Duration: 10 * time.Second},
			StopGrace:  Duration{Duration: 5 * time.Second},
		},
		Retry: RetryConfig{
			RecoveryWait: Duration{Duration: 5 * time.Second},
			RestartWait:  Duration{Duration: 2 * time.Second},
		},
		FFmpeg: FFmpegConfig{
			FFmpegPath:  "ffmpeg",
			FFprobePath: "ffprobe",
		},
	}
}

func LoadFile(path string) (*Config, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return Load(data)
}

func Load(data []byte) (*Config, []string, error) {
	cfg := Default()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, nil, err
	}
	warnings, err := cfg.Validate()
	if err != nil {
		return nil, warnings, err
	}
	return cfg, warnings, nil
}

func (c *Config) Validate() ([]string, error) {
	if c == nil {
		return nil, errors.New("config is nil")
	}

	var warnings []string
	c.Fallback.Mode = strings.TrimSpace(c.Fallback.Mode)
	c.Ingest.Listen = strings.TrimSpace(c.Ingest.Listen)
	c.Encode.VideoBitrate = strings.TrimSpace(c.Encode.VideoBitrate)
	c.Encode.AudioBitrate = strings.TrimSpace(c.Encode.AudioBitrate)
	c.Encode.Preset = strings.TrimSpace(c.Encode.Preset)
	c.FFmpeg.FFmpegPath = strings.TrimSpace(c.FFmpeg.FFmpegPath)
	c.FFmpeg.FFprobePath = strings.TrimSpace(c.FFmpeg.FFprobePath)

	if c.Ingest.Listen == "" {
		return warnings, errors.New("ingest.listen is required")
	}
	if len(c.Outputs) == 0 {
		return warnings, errors.New("outputs must contain at least one RTMP URL")
	}

	seen := make(map[string]struct{}, len(c.Outputs))
	for i := range c.Outputs {
		c.Outputs[i] = strings.TrimSpace(c.Outputs[i])
		if c.Outputs[i] == "" {
			return warnings, fmt.Errorf("outputs[%d] is empty", i)
		}
		if !strings.HasPrefix(strings.ToLower(c.Outputs[i]), "rtmp://") &&
			!strings.HasPrefix(strings.ToLower(c.Outputs[i]), "rtmps://") {
			warnings = append(warnings, fmt.Sprintf("outputs[%d] does not look like RTMP/RTMPS: %s", i, c.Outputs[i]))
		}
		if _, ok := seen[c.Outputs[i]]; ok {
			warnings = append(warnings, fmt.Sprintf("duplicate output URL: %s", c.Outputs[i]))
		}
		seen[c.Outputs[i]] = struct{}{}
	}

	switch c.Fallback.Mode {
	case FallbackImageAudio:
		if strings.TrimSpace(c.Fallback.ImageAudio.Image) == "" {
			return warnings, errors.New("fallback.image_audio.image is required when mode is image_audio")
		}
		if strings.TrimSpace(c.Fallback.ImageAudio.AudioDir) == "" {
			return warnings, errors.New("fallback.image_audio.audio_dir is required when mode is image_audio")
		}
	case FallbackVideoDir:
		if strings.TrimSpace(c.Fallback.VideoDir.Dir) == "" {
			return warnings, errors.New("fallback.video_dir.dir is required when mode is video_dir")
		}
	default:
		return warnings, fmt.Errorf("fallback.mode must be %q or %q", FallbackImageAudio, FallbackVideoDir)
	}

	if c.Encode.Width <= 0 {
		return warnings, errors.New("encode.width must be greater than zero")
	}
	if c.Encode.Height <= 0 {
		return warnings, errors.New("encode.height must be greater than zero")
	}
	if c.Encode.FPS <= 0 {
		return warnings, errors.New("encode.fps must be greater than zero")
	}
	if c.Encode.GOP <= 0 {
		return warnings, errors.New("encode.gop must be greater than zero")
	}
	if c.Encode.VideoBitrate == "" {
		return warnings, errors.New("encode.video_bitrate is required")
	}
	if c.Encode.AudioBitrate == "" {
		return warnings, errors.New("encode.audio_bitrate is required")
	}
	if c.Encode.Preset == "" {
		return warnings, errors.New("encode.preset is required")
	}
	if c.Timeouts.NoProgress.Duration <= 0 {
		return warnings, errors.New("timeouts.no_progress must be greater than zero")
	}
	if c.Timeouts.StopGrace.Duration <= 0 {
		return warnings, errors.New("timeouts.stop_grace must be greater than zero")
	}
	if c.Retry.RecoveryWait.Duration <= 0 {
		return warnings, errors.New("retry.recovery_wait must be greater than zero")
	}
	if c.Retry.RestartWait.Duration <= 0 {
		return warnings, errors.New("retry.restart_wait must be greater than zero")
	}
	if c.FFmpeg.FFmpegPath == "" {
		return warnings, errors.New("ffmpeg.path is required")
	}
	if c.FFmpeg.FFprobePath == "" {
		return warnings, errors.New("ffmpeg.ffprobe_path is required")
	}

	return warnings, nil
}
