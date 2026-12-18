package scan

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

var (
	errFFprobeUnavailable = errors.New("ffprobe unavailable")
	errInvalidMP3Duration = errors.New("ffprobe returned an invalid MP3 duration")
	errNonRegularMP3      = errors.New("MP3 input is not a regular file")
)

func readMP3Duration(path string, size int64) (time.Duration, error) {
	duration, probeErr := probeMP3Duration(path)
	if !errors.Is(probeErr, errFFprobeUnavailable) {
		return duration, probeErr
	}
	duration, err := readMP3FrameDuration(path, size)
	if err != nil {
		return 0, fmt.Errorf("%w; MP3 frame scan failed: %w", probeErr, err)
	}
	return duration, nil
}

func probeMP3Duration(path string) (time.Duration, error) {
	// Force the MP3 demuxer and use the local file protocol even when the
	// library path is relative and contains characters FFmpeg treats as a URL.
	//nolint:gosec,noctx // The path is a local-file argument and the scanner is synchronous.
	cmd := exec.Command("ffprobe", "-v", "error", "-f", "mp3",
		"-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", "-i", "file:"+path)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			// A loader or wrapper failure can produce an ordinary exit status.
			// Check whether the same executable can run without the input file.
			//nolint:gosec,noctx // The path was resolved by exec.Command above and the scanner is synchronous.
			version := exec.Command(cmd.Path, "-version")
			err = fmt.Errorf("ffprobe failed: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
			if exitErr.ExitCode() >= 0 && version.Run() == nil {
				return 0, err
			}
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
