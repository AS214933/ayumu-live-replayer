package config

import (
	"errors"
	"fmt"
	"net/url"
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
	Outputs  []OutputConfig `yaml:"outputs"`
	Fallback FallbackConfig `yaml:"fallback"`
	Encode   EncodeConfig   `yaml:"encode"`
	Timeouts TimeoutConfig  `yaml:"timeouts"`
	Retry    RetryConfig    `yaml:"retry"`
	FFmpeg   FFmpegConfig   `yaml:"ffmpeg"`
}

type IngestConfig struct {
	Listen string           `yaml:"listen"`
	Auth   IngestAuthConfig `yaml:"auth"`
}

type IngestAuthConfig struct {
	Enabled   bool   `yaml:"enabled"`
	StreamKey string `yaml:"stream_key"`
}

type OutputConfig struct {
	URL  string           `yaml:"url"`
	Auth OutputAuthConfig `yaml:"auth"`
}

type OutputAuthConfig struct {
	Enabled   bool   `yaml:"enabled"`
	StreamKey string `yaml:"stream_key"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
}

func (c *OutputConfig) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		c.URL = strings.TrimSpace(value.Value)
		return nil
	case yaml.MappingNode:
		type outputConfig OutputConfig
		var decoded outputConfig
		if err := value.Decode(&decoded); err != nil {
			return err
		}
		*c = OutputConfig(decoded)
		return nil
	default:
		return errors.New("output must be a URL string or mapping")
	}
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
	c.Ingest.Auth.StreamKey = strings.TrimSpace(c.Ingest.Auth.StreamKey)
	for i := range c.Outputs {
		c.Outputs[i].trim()
	}
	c.Encode.VideoBitrate = strings.TrimSpace(c.Encode.VideoBitrate)
	c.Encode.AudioBitrate = strings.TrimSpace(c.Encode.AudioBitrate)
	c.Encode.Preset = strings.TrimSpace(c.Encode.Preset)
	c.FFmpeg.FFmpegPath = strings.TrimSpace(c.FFmpeg.FFmpegPath)
	c.FFmpeg.FFprobePath = strings.TrimSpace(c.FFmpeg.FFprobePath)

	if c.Ingest.Listen == "" {
		return warnings, errors.New("ingest.listen is required")
	}
	if c.Ingest.Auth.Enabled {
		if c.Ingest.Auth.StreamKey == "" {
			return warnings, errors.New("ingest.auth.stream_key is required when ingest.auth.enabled is true")
		}
		if !isSafeStreamKey(c.Ingest.Auth.StreamKey) {
			return warnings, errors.New("ingest.auth.stream_key may only contain letters, numbers, '.', '_', '-', and '~'")
		}
		if _, err := url.ParseRequestURI(c.Ingest.ListenURL()); err != nil {
			return warnings, fmt.Errorf("ingest.listen with stream key is invalid: %w", err)
		}
	}
	if len(c.Outputs) == 0 {
		return warnings, errors.New("outputs must contain at least one RTMP URL")
	}

	seen := make(map[string]struct{}, len(c.Outputs))
	for i := range c.Outputs {
		output := c.Outputs[i]
		if output.URL == "" {
			return warnings, fmt.Errorf("outputs[%d].url is required", i)
		}
		if output.Auth.Enabled {
			if output.Auth.StreamKey == "" && output.Auth.Username == "" && output.Auth.Password == "" {
				return warnings, fmt.Errorf("outputs[%d].auth requires at least one of stream_key, username, or password when enabled", i)
			}
			if output.Auth.StreamKey != "" && !isSafeStreamKey(output.Auth.StreamKey) {
				return warnings, fmt.Errorf("outputs[%d].auth.stream_key may only contain letters, numbers, '.', '_', '-', and '~'", i)
			}
			if output.Auth.Password != "" && output.Auth.Username == "" {
				return warnings, fmt.Errorf("outputs[%d].auth.username is required when auth.password is set", i)
			}
			if _, err := url.ParseRequestURI(output.PushURL()); err != nil {
				return warnings, fmt.Errorf("outputs[%d] with auth is invalid: %w", i, err)
			}
		}
		pushURL := output.PushURL()
		if !strings.HasPrefix(strings.ToLower(pushURL), "rtmp://") &&
			!strings.HasPrefix(strings.ToLower(pushURL), "rtmps://") {
			warnings = append(warnings, fmt.Sprintf("outputs[%d] does not look like RTMP/RTMPS: %s", i, output.RedactedPushURL()))
		}
		if _, ok := seen[pushURL]; ok {
			warnings = append(warnings, fmt.Sprintf("duplicate output URL: %s", output.RedactedPushURL()))
		}
		seen[pushURL] = struct{}{}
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

func (c IngestConfig) ListenURL() string {
	if !c.Auth.Enabled {
		return c.Listen
	}
	return appendURLPathSegment(c.Listen, c.Auth.StreamKey)
}

func (c IngestConfig) RedactedListenURL() string {
	if !c.Auth.Enabled {
		return c.Listen
	}
	return strings.ReplaceAll(c.ListenURL(), c.Auth.StreamKey, "***")
}

func (c IngestConfig) SecretValues() []string {
	if !c.Auth.Enabled || c.Auth.StreamKey == "" {
		return nil
	}
	return []string{c.Auth.StreamKey}
}

func (c OutputConfig) PushURL() string {
	rawURL := c.URL
	if !c.Auth.Enabled {
		return rawURL
	}

	if c.Auth.Username != "" {
		rawURL = setURLUser(rawURL, c.Auth.Username, c.Auth.Password)
	}
	if c.Auth.StreamKey != "" {
		rawURL = appendURLPathSegment(rawURL, c.Auth.StreamKey)
	}
	return rawURL
}

func (c OutputConfig) RedactedPushURL() string {
	redacted := c.PushURL()
	for _, secret := range c.SecretValues() {
		redacted = strings.ReplaceAll(redacted, secret, "***")
	}
	return redacted
}

func (c OutputConfig) SecretValues() []string {
	if !c.Auth.Enabled {
		return nil
	}

	var secrets []string
	if c.Auth.StreamKey != "" {
		secrets = appendSecretVariants(secrets, c.Auth.StreamKey)
	}
	if c.Auth.Username != "" {
		secrets = appendSecretVariants(secrets, c.Auth.Username)
	}
	if c.Auth.Password != "" {
		secrets = appendSecretVariants(secrets, c.Auth.Password)
	}
	return secrets
}

func (c *OutputConfig) trim() {
	c.URL = strings.TrimSpace(c.URL)
	c.Auth.StreamKey = strings.TrimSpace(c.Auth.StreamKey)
	c.Auth.Username = strings.TrimSpace(c.Auth.Username)
	c.Auth.Password = strings.TrimSpace(c.Auth.Password)
}

func (c *Config) OutputPushURLs() []string {
	outputs := make([]string, 0, len(c.Outputs))
	for _, output := range c.Outputs {
		outputs = append(outputs, output.PushURL())
	}
	return outputs
}

func (c *Config) SecretValues() []string {
	var secrets []string
	secrets = append(secrets, c.Ingest.SecretValues()...)
	for _, output := range c.Outputs {
		secrets = append(secrets, output.SecretValues()...)
	}
	return secrets
}

func appendURLPathSegment(rawURL string, segment string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return strings.TrimRight(rawURL, "/") + "/" + segment
	}

	basePath := strings.TrimRight(parsed.Path, "/")
	if basePath == "" {
		parsed.Path = "/" + segment
	} else {
		parsed.Path = basePath + "/" + segment
	}
	parsed.RawPath = ""
	return parsed.String()
}

func setURLUser(rawURL string, username string, password string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	if password == "" {
		parsed.User = url.User(username)
	} else {
		parsed.User = url.UserPassword(username, password)
	}
	return parsed.String()
}

func appendSecretVariants(secrets []string, secret string) []string {
	if secret == "" {
		return secrets
	}

	seen := make(map[string]struct{}, 3)
	for _, value := range []string{secret, url.PathEscape(secret), url.QueryEscape(secret)} {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		secrets = append(secrets, value)
	}
	return secrets
}

func isSafeStreamKey(key string) bool {
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-', r == '~':
		default:
			return false
		}
	}
	return true
}
