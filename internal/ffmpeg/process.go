package ffmpeg

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type Process struct {
	name   string
	cmd    *exec.Cmd
	done   chan error
	logger *log.Logger
	once   sync.Once
}

func StartProcess(ctx context.Context, name string, exe string, args []string, logger *log.Logger, progress chan<- ProgressEvent, redactValues ...string) (*Process, error) {
	cmd := exec.CommandContext(ctx, exe, args...)
	applyProcessGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if logger != nil {
		logger.Printf("starting %s: %s %s", name, exe, redactText(strings.Join(args, " "), redactValues))
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	p := &Process{
		name:   name,
		cmd:    cmd,
		done:   make(chan error, 1),
		logger: logger,
	}

	go scanProgress(stdout, progress, logger, name)
	go scanLog(stderr, logger, name, redactValues)
	go func() {
		err := cmd.Wait()
		p.done <- err
		close(p.done)
	}()

	return p, nil
}

func (p *Process) Done() <-chan error {
	return p.done
}

func (p *Process) Stop(grace time.Duration) error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}

	var stopErr error
	p.once.Do(func() {
		if p.logger != nil {
			p.logger.Printf("stopping %s", p.name)
		}

		if err := terminateProcessTree(p.cmd.Process.Pid); err != nil && p.logger != nil {
			p.logger.Printf("WARN: terminate %s: %v", p.name, err)
		}

		select {
		case err := <-p.done:
			stopErr = normalizeProcessExit(err)
			return
		case <-time.After(grace):
		}

		if p.logger != nil {
			p.logger.Printf("force killing %s after %s", p.name, grace)
		}
		if err := killProcessTree(p.cmd.Process.Pid); err != nil {
			stopErr = err
		}

		select {
		case err := <-p.done:
			if stopErr == nil {
				stopErr = normalizeProcessExit(err)
			}
		case <-time.After(2 * time.Second):
			if stopErr == nil {
				stopErr = fmt.Errorf("%s did not exit after force kill", p.name)
			}
		}
	})
	return stopErr
}

func scanProgress(r io.Reader, progress chan<- ProgressEvent, logger *log.Logger, name string) {
	scanner := bufio.NewScanner(r)
	parser := ProgressParser{}
	for scanner.Scan() {
		line := scanner.Text()
		if event, ok := parser.Feed(line); ok && progress != nil {
			select {
			case progress <- event:
			default:
			}
		}
	}
	if err := scanner.Err(); err != nil && logger != nil {
		logger.Printf("WARN: scan %s progress: %v", name, err)
	}
}

func scanLog(r io.Reader, logger *log.Logger, name string, redactValues []string) {
	if logger == nil {
		return
	}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		logger.Printf("[%s] %s", name, redactText(scanner.Text(), redactValues))
	}
	if err := scanner.Err(); err != nil {
		logger.Printf("WARN: scan %s log: %v", name, err)
	}
}

func redactText(text string, values []string) string {
	for _, value := range values {
		if value == "" {
			continue
		}
		text = strings.ReplaceAll(text, value, "***")
	}
	return text
}

func normalizeProcessExit(err error) error {
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return nil
	}
	return err
}
