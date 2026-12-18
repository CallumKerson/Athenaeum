package scan

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

var (
	errFFprobeUnavailable = errors.New("MP3 duration requires a working ffprobe from FFmpeg in PATH")
	errInvalidMP3Duration = errors.New("ffprobe returned an invalid MP3 duration")
)

func readMP3Duration(path string, _ int64) (time.Duration, error) {
	// Force the MP3 demuxer and use the local file protocol even when the
	// library path is relative and contains characters FFmpeg treats as a URL.
	//nolint:gosec,noctx // The path is a local-file argument and the scanner is synchronous.
	cmd := exec.Command("ffprobe", "-v", "error", "-f", "mp3",
		"-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", "-i", "file:"+path)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return 0, fmt.Errorf("ffprobe failed: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return 0, fmt.Errorf("%w: %w", errFFprobeUnavailable, err)
	}

	seconds := strings.TrimSpace(string(output))
	duration, err := time.ParseDuration(seconds + "s")
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%w %q", errInvalidMP3Duration, seconds)
	}
	return duration, nil
}
