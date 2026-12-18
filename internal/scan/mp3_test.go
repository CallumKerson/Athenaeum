package scan

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CallumKerson/Athenaeum/internal/feed"
)

func TestLibraryPublishesMP3AndCachesDuration(t *testing.T) {
	root := t.TempDir()
	const name = "An Audio Book #1"
	writeMP3Book(t, root, name)
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".jpg"), nil, 0o600))

	// Check that the full path, including the spaces and hash, reaches the tool.
	t.Setenv("EXPECTED_INPUT", "file:"+filepath.Join(root, name+".mp3"))
	probe := writeFFprobeScript(t, `for arg do input="$arg"; done
[ "$input" = "$EXPECTED_INPUT" ] || exit 1
printf '125.250000\n'
`)

	cache := NewCache()
	books, err := Library(root, cache, testLogger())
	require.NoError(t, err)
	require.Len(t, books, 1)
	assert.Equal(t, 125*time.Second+250*time.Millisecond, books[0].Duration)
	assert.Equal(t, time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC), books[0].Added)
	assert.Equal(t, "/"+name+".jpg", books[0].ImagePath)
	assert.Equal(t, 1, cache.Misses)

	renderer, err := feed.New("https://books.example.com", feed.Channel{})
	require.NoError(t, err)
	rendered, err := renderer.Render(books, "Books", "Test library")
	require.NoError(t, err)
	const audioURL = "https://books.example.com/media/An%20Audio%20Book%20%231.mp3"
	assert.Contains(t, string(rendered), `<enclosure url="`+audioURL+`" length="3" type="audio/mpeg"`)
	assert.Contains(t, string(rendered), "<guid>"+audioURL+"</guid>")

	require.NoError(t, os.Remove(probe))
	cachedBooks, err := Library(root, cache, testLogger())
	require.NoError(t, err)
	assert.Equal(t, books, cachedBooks)
	assert.Equal(t, 1, cache.Hits)
}

func TestLibrarySkipsMP3WithUnreadableDuration(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		probe      string
		diagnostic string
	}{
		{"corrupt media", "echo 'Invalid data found' >&2; exit 1", "Invalid data found"},
		{"missing duration", "echo N/A", "invalid MP3 duration"},
		{"zero duration", "echo 0.000000", "invalid MP3 duration"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			writeMP3Book(t, root, "Broken")
			require.NoError(t, copyFile(earthseaM4B, filepath.Join(root, "Good.m4b")))
			require.NoError(t, os.WriteFile(filepath.Join(root, "Good.toml"), []byte("Title = \"Good\"\n"), 0o600))
			writeFFprobeScript(t, "[ \"$1\" = -version ] && exit 0\n"+testCase.probe)

			var log bytes.Buffer
			cache := NewCache()
			books, err := Library(root, cache, slog.New(slog.NewTextHandler(&log, nil)))
			require.NoError(t, err)
			require.Len(t, books, 1)
			assert.Equal(t, "audio/mp4a-latm", books[0].MIMEType)
			assert.NotContains(t, cache.entries, "/Broken.mp3")
			assert.Contains(t, log.String(), "Broken.mp3")
			assert.Contains(t, log.String(), testCase.diagnostic)
		})
	}
}

func TestLibraryRequiresFFprobeOnlyWhenProbingMP3(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	books, err := Library(mediaRoot, NewCache(), testLogger())
	require.NoError(t, err)
	require.Len(t, books, 2)

	root := t.TempDir()
	writeMP3Book(t, root, "Book")
	_, err = Library(root, NewCache(), testLogger())
	require.ErrorIs(t, err, errFFprobeUnavailable)
	assert.ErrorContains(t, err, "ffprobe from FFmpeg in PATH")
}

func TestLibraryFailsWhenFFprobeIsBroken(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		probe      string
		diagnostic string
	}{
		{"startup failure", "echo 'missing shared library' >&2; exit 127", "missing shared library"},
		{"signal", "[ \"$1\" = -version ] && exit 0; kill -TERM $$", "signal: terminated"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			writeMP3Book(t, root, "Book")
			require.NoError(t, copyFile(earthseaM4B, filepath.Join(root, "Good.m4b")))
			require.NoError(t, os.WriteFile(filepath.Join(root, "Good.toml"), []byte("Title = \"Good\"\n"), 0o600))
			writeFFprobeScript(t, testCase.probe)

			_, err := Library(root, NewCache(), testLogger())
			require.ErrorIs(t, err, errFFprobeUnavailable)
			assert.ErrorContains(t, err, testCase.diagnostic)
		})
	}
}

func TestLibrarySkipsMP3NamedPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a filesystem FIFO")
	}
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skip("requires mkfifo")
	}
	root := t.TempDir()
	writeMP3Book(t, root, "Pipe")
	pipe := filepath.Join(root, "Pipe.mp3")
	require.NoError(t, os.Remove(pipe))
	//nolint:noctx // The test creates the FIFO synchronously in its temporary directory.
	require.NoError(t, exec.Command(mkfifo, pipe).Run())
	t.Setenv("PATH", t.TempDir())

	var log bytes.Buffer
	cache := NewCache()
	books, err := Library(root, cache, slog.New(slog.NewTextHandler(&log, nil)))
	require.NoError(t, err)
	assert.Empty(t, books)
	assert.Zero(t, cache.Misses)
	assert.Contains(t, log.String(), "MP3 input is not a regular file")
}

func writeFFprobeScript(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake ffprobe requires a POSIX shell executable")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	probe := filepath.Join(bin, "ffprobe")
	require.NoError(t, os.WriteFile(probe, []byte("#!/bin/sh\n"+body+"\n"), 0o700))
	return probe
}

func writeMP3Book(t *testing.T, root, name string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".mp3"), []byte("mp3"), 0o600))
	const metadata = "Title = \"An Audio Book\"\nAdded = 2026-07-25T13:00:00+01:00\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".toml"), []byte(metadata), 0o600))
}
