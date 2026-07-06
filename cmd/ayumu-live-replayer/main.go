package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
	"github.com/xiexilin/ayumu-live-replayer/internal/ffmpeg"
	"github.com/xiexilin/ayumu-live-replayer/internal/supervisor"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to YAML configuration")
	checkOnly := flag.Bool("check", false, "validate configuration and dependencies, then exit")
	flag.Parse()

	logger := log.New(os.Stdout, "", log.LstdFlags)

	cfg, warnings, err := config.LoadFile(*configPath)
	if err != nil {
		fatalf("load config: %v", err)
	}
	for _, warning := range warnings {
		logger.Printf("WARN: %s", warning)
	}

	if err := ffmpeg.CheckTools(cfg.FFmpeg.FFmpegPath, cfg.FFmpeg.FFprobePath); err != nil {
		fatalf("check ffmpeg tools: %v", err)
	}
	if err := supervisor.ValidateMedia(cfg); err != nil {
		fatalf("validate media: %v", err)
	}

	if *checkOnly {
		fmt.Println("configuration OK")
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runner := supervisor.New(cfg, logger)
	if err := runner.Run(ctx); err != nil {
		fatalf("run supervisor: %v", err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ayumu-live-replayer: "+format+"\n", args...)
	os.Exit(1)
}
