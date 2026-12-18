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
	t.Setenv("PATH", t.TempDir())
	const name = "An Audio Book #1"
	// MPEG-1 Layer III, 48 kHz, 128, 192 and 128 kb/s, 1152 samples each.
	data := append(mp3Frame(0xfb, 0x94, 384), mp3Frame(0xfb, 0xb6, 577)...)
	data = append(data, mp3Frame(0xfb, 0x94, 384)...)
	writeMP3Book(t, root, name, data)
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".jpg"), nil, 0o600))

	cache := NewCache()
	books, err := Library(root, cache, testLogger())
	require.NoError(t, err)
	require.Len(t, books, 1)
	assert.Equal(t, 72*time.Millisecond, books[0].Duration)
	assert.Equal(t, time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC), books[0].Added)
	assert.Equal(t, "/"+name+".jpg", books[0].ImagePath)
	assert.Equal(t, 1, cache.Misses)

	renderer, err := feed.New("https://books.example.com", feed.Channel{})
	require.NoError(t, err)
	rendered, err := renderer.Render(books, "Books", "Test library")
	require.NoError(t, err)
	const audioURL = "https://books.example.com/media/An%20Audio%20Book%20%231.mp3"
	assert.Contains(t, string(rendered), `<enclosure url="`+audioURL+`" length="1345" type="audio/mpeg"`)
	assert.Contains(t, string(rendered), "<guid>"+audioURL+"</guid>")

	cachedBooks, err := Library(root, cache, testLogger())
	require.NoError(t, err)
	assert.Equal(t, books, cachedBooks)
	assert.Equal(t, 1, cache.Hits)
}

func TestLibrarySkipsMP3WithUnreadableDuration(t *testing.T) {
	root := t.TempDir()
	writeMP3Book(t, root, "Broken", make([]byte, 500))
	require.NoError(t, copyFile(earthseaM4B, filepath.Join(root, "Good.m4b")))
	require.NoError(t, os.WriteFile(filepath.Join(root, "Good.toml"), []byte("Title = \"Good\"\n"), 0o600))

	var log bytes.Buffer
	cache := NewCache()
	books, err := Library(root, cache, slog.New(slog.NewTextHandler(&log, nil)))
	require.NoError(t, err)
	require.Len(t, books, 1)
	assert.Equal(t, "audio/mp4a-latm", books[0].MIMEType)
	assert.NotContains(t, cache.entries, "/Broken.mp3")
	assert.Contains(t, log.String(), "Broken.mp3")
	assert.Contains(t, log.String(), "invalid or unsupported MP3 frame")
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
	writeMP3Book(t, root, "Pipe", nil)
	pipe := filepath.Join(root, "Pipe.mp3")
	require.NoError(t, os.Remove(pipe))
	//nolint:noctx // The test creates the FIFO synchronously in its temporary directory.
	require.NoError(t, exec.Command(mkfifo, pipe).Run())

	var log bytes.Buffer
	cache := NewCache()
	books, err := Library(root, cache, slog.New(slog.NewTextHandler(&log, nil)))
	require.NoError(t, err)
	assert.Empty(t, books)
	assert.Zero(t, cache.Misses)
	assert.Contains(t, log.String(), "MP3 input is not a regular file")
}

func writeMP3Book(t *testing.T, root, name string, data []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".mp3"), data, 0o600))
	const metadata = "Title = \"An Audio Book\"\nAdded = 2026-07-25T13:00:00+01:00\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, name+".toml"), []byte(metadata), 0o600))
}

func mp3Frame(versionAndLayer, bitrateAndRate byte, size int) []byte {
	frame := make([]byte, size)
	copy(frame, []byte{0xff, versionAndLayer, bitrateAndRate, 0})
	return frame
}
