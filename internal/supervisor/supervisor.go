package supervisor

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
	"github.com/xiexilin/ayumu-live-replayer/internal/ffmpeg"
)

type Supervisor struct {
	cfg    *config.Config
	logger *log.Logger
}

func New(cfg *config.Config, logger *log.Logger) *Supervisor {
	return &Supervisor{cfg: cfg, logger: logger}
}

func (s *Supervisor) Run(ctx context.Context) error {
	tempDir, err := os.MkdirTemp("", "ayumu-live-replayer-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	var fallback *streamGroup
	var live *streamGroup

	stopAll := func() {
		if live != nil {
			live.Stop(s.cfg.Timeouts.StopGrace.Duration)
			live = nil
		}
		if fallback != nil {
			fallback.Stop(s.cfg.Timeouts.StopGrace.Duration)
			fallback = nil
		}
	}
	defer stopAll()

	startFallback := func() error {
		if fallback != nil {
			return nil
		}
		group, err := startStreamGroup(ctx, "fallback", s.cfg, s.logger, func(localOutputs []string) ([]string, error) {
			return buildFallbackSourceArgs(s.cfg, tempDir, localOutputs)
		}, nil, true)
		if err != nil {
			return fmt.Errorf("start fallback: %w", err)
		}
		fallback = group
		return nil
	}

	stopFallback := func() {
		if fallback == nil {
			return
		}
		fallback.Stop(s.cfg.Timeouts.StopGrace.Duration)
		fallback = nil
	}

	if err := startFallback(); err != nil {
		return err
	}

	for {
		if ctx.Err() != nil {
			return nil
		}

		progress := make(chan ffmpeg.ProgressEvent, 64)
		liveGroup, err := startStreamGroup(ctx, "live", s.cfg, s.logger, func(localOutputs []string) ([]string, error) {
			return ffmpeg.BuildLiveSourceArgs(s.cfg, localOutputs), nil
		}, progress, false)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			s.logger.Printf("WARN: start live source: %v", err)
			if err := sleepContext(ctx, s.cfg.Retry.RestartWait.Duration); err != nil {
				return nil
			}
			continue
		}
		live = liveGroup

		liveActive := false
		lastProgress := time.Time{}
		ticker := time.NewTicker(1 * time.Second)
		restartLive := false

		for !restartLive {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return nil
			case event := <-progress:
				lastProgress = event.At
				if !liveActive {
					liveActive = true
					s.logger.Printf("live input detected; switching outputs to live")
					stopFallback()
					live.StartOutputs(ctx)
				}
			case err := <-live.Done():
				ticker.Stop()
				live.stopOutputs(s.cfg.Timeouts.StopGrace.Duration)
				live = nil
				if liveActive {
					s.logger.Printf("live process ended; switching back to fallback: %v", err)
					if startErr := startFallback(); startErr != nil {
						return startErr
					}
				} else {
					s.logger.Printf("live listener ended before progress: %v", err)
				}
				restartLive = true
			case <-ticker.C:
				if fallback != nil {
					select {
					case err := <-fallback.Done():
						fallback.stopOutputs(s.cfg.Timeouts.StopGrace.Duration)
						fallback = nil
						if !liveActive {
							s.logger.Printf("WARN: fallback exited; restarting: %v", err)
							if startErr := startFallback(); startErr != nil {
								return startErr
							}
						}
					default:
						fallback.RestartExitedOutputs(ctx)
					}
				}

				if liveActive && live != nil {
					live.RestartExitedOutputs(ctx)
				}
				if liveActive && !lastProgress.IsZero() && time.Since(lastProgress) > s.cfg.Timeouts.NoProgress.Duration {
					ticker.Stop()
					s.logger.Printf("live no-progress timeout after %s; switching back to fallback", s.cfg.Timeouts.NoProgress.Duration)
					if live != nil {
						live.Stop(s.cfg.Timeouts.StopGrace.Duration)
						live = nil
					}
					if err := startFallback(); err != nil {
						return err
					}
					restartLive = true
				}
			}
		}

		if err := sleepContext(ctx, s.cfg.Retry.RestartWait.Duration); err != nil {
			return nil
		}
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
