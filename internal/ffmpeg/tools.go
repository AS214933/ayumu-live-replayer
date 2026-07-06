package ffmpeg

import (
	"fmt"
	"os/exec"
)

func CheckTools(ffmpegPath string, ffprobePath string) error {
	if err := exec.Command(ffmpegPath, "-version").Run(); err != nil {
		return fmt.Errorf("%s -version failed: %w", ffmpegPath, err)
	}
	if err := exec.Command(ffprobePath, "-version").Run(); err != nil {
		return fmt.Errorf("%s -version failed: %w", ffprobePath, err)
	}
	return nil
}
