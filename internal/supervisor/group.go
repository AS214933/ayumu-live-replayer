package supervisor

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/xiexilin/ayumu-live-replayer/internal/config"
	"github.com/xiexilin/ayumu-live-replayer/internal/ffmpeg"
)

type sourceArgsBuilder func(localOutputs []string) ([]string, error)

type streamGroup struct {
	name          string
	cfg           *config.Config
	logger        *log.Logger
	source        *ffmpeg.Process
	outputInputs  []string
	outputProcs   []*ffmpeg.Process
	outputStarted bool
}

func startStreamGroup(ctx context.Context, name string, cfg *config.Config, logger *log.Logger, buildSourceArgs sourceArgsBuilder, progress chan<- ffmpeg.ProgressEvent, startOutputs bool) (*streamGroup, error) {
	outputInputs, localOutputs, err := localUDPRoutes(len(cfg.Outputs))
	if err != nil {
		return nil, err
	}

	group := &streamGroup{
		name:         name,
		cfg:          cfg,
		logger:       logger,
		outputInputs: outputInputs,
		outputProcs:  make([]*ffmpeg.Process, len(cfg.Outputs)),
	}

	if startOutputs {
		group.StartOutputs(ctx)
	}

	sourceArgs, err := buildSourceArgs(localOutputs)
	if err != nil {
		group.Stop(cfg.Timeouts.StopGrace.Duration)
		return nil, err
	}

	source, err := ffmpeg.StartProcess(ctx, name+"-source", cfg.FFmpeg.FFmpegPath, sourceArgs, logger, progress, cfg.SecretValues()...)
	if err != nil {
		group.Stop(cfg.Timeouts.StopGrace.Duration)
		return nil, err
	}
	group.source = source

	return group, nil
}

func (g *streamGroup) StartOutputs(ctx context.Context) {
	if g == nil || g.outputStarted {
		return
	}
	g.outputStarted = true
	for i := range g.cfg.Outputs {
		if err := g.startOutput(ctx, i); err != nil && g.logger != nil {
			g.logger.Printf("WARN: start %s output %d: %v", g.name, i+1, err)
		}
	}
}

func (g *streamGroup) RestartExitedOutputs(ctx context.Context) {
	if g == nil || !g.outputStarted {
		return
	}
	for i, proc := range g.outputProcs {
		if proc == nil {
			if err := g.startOutput(ctx, i); err != nil && g.logger != nil {
				g.logger.Printf("WARN: restart %s output %d: %v", g.name, i+1, err)
			}
			continue
		}

		select {
		case err := <-proc.Done():
			g.outputProcs[i] = nil
			if g.logger != nil {
				g.logger.Printf("WARN: %s output %d exited; restarting independently: %v", g.name, i+1, err)
			}
			if err := g.startOutput(ctx, i); err != nil && g.logger != nil {
				g.logger.Printf("WARN: restart %s output %d: %v", g.name, i+1, err)
			}
		default:
		}
	}
}

func (g *streamGroup) Done() <-chan error {
	if g == nil || g.source == nil {
		done := make(chan error)
		close(done)
		return done
	}
	return g.source.Done()
}

func (g *streamGroup) Stop(grace time.Duration) {
	if g == nil {
		return
	}
	if g.source != nil {
		_ = g.source.Stop(grace)
		g.source = nil
	}
	g.stopOutputs(grace)
}

func (g *streamGroup) stopOutputs(grace time.Duration) {
	for i, proc := range g.outputProcs {
		if proc == nil {
			continue
		}
		_ = proc.Stop(grace)
		g.outputProcs[i] = nil
	}
}

func (g *streamGroup) startOutput(ctx context.Context, index int) error {
	args := ffmpeg.BuildOutputArgs(g.outputInputs[index], g.cfg.Outputs[index].PushURL())
	proc, err := ffmpeg.StartProcess(ctx, fmt.Sprintf("%s-output-%d", g.name, index+1), g.cfg.FFmpeg.FFmpegPath, args, g.logger, nil, g.cfg.SecretValues()...)
	if err != nil {
		return err
	}
	g.outputProcs[index] = proc
	return nil
}

func localUDPRoutes(count int) ([]string, []string, error) {
	inputs := make([]string, 0, count)
	outputs := make([]string, 0, count)

	for i := 0; i < count; i++ {
		port, err := reserveUDPPort()
		if err != nil {
			return nil, nil, err
		}
		inputs = append(inputs, fmt.Sprintf("udp://127.0.0.1:%d?fifo_size=1000000&overrun_nonfatal=1", port))
		outputs = append(outputs, fmt.Sprintf("udp://127.0.0.1:%d?pkt_size=1316", port))
	}

	return inputs, outputs, nil
}

func reserveUDPPort() (int, error) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return 0, fmt.Errorf("unexpected UDP addr type %T", conn.LocalAddr())
	}
	return addr.Port, nil
}
