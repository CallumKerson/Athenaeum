package scan

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadMP3FrameDurationWithID3Tags(t *testing.T) {
	// ID3v2.4 with a 129-byte tag body and a footer.
	data := append([]byte{'I', 'D', '3', 4, 0, 0x10, 0, 0, 1, 1}, make([]byte, 129)...)
	data = append(data, '3', 'D', 'I', 4, 0, 0x10, 0, 0, 1, 1)
	// MPEG-2 Layer III, 24 kHz, 64 kb/s, 576 samples per frame.
	data = append(data, mp3Frame(0xf3, 0x84, 192)...)
	data = append(data, mp3Frame(0xf3, 0x84, 192)...)
	data = append(data, 'T', 'A', 'G')
	data = append(data, make([]byte, 125)...)

	path := filepath.Join(t.TempDir(), "tagged.mp3")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	duration, err := readMP3FrameDuration(path, int64(len(data)))
	require.NoError(t, err)
	assert.Equal(t, 48*time.Millisecond, duration)
}

func TestReadMP3FrameDurationRejectsBadInput(t *testing.T) {
	frame := mp3Frame(0xfb, 0x94, 384)
	for _, testCase := range []struct {
		name       string
		data       []byte
		diagnostic string
	}{
		{"non-MP3", make([]byte, 500), "invalid or unsupported MP3 frame"},
		{"truncated frame", append(frame, frame[:len(frame)-1]...), io.ErrUnexpectedEOF.Error()},
		{"truncated tag", []byte{'I', 'D', '3', 4, 0, 0, 0, 0, 1, 1}, io.ErrUnexpectedEOF.Error()},
		{"invalid tag size", []byte{'I', 'D', '3', 4, 0, 0, 0, 0, 0, 0x80}, "invalid ID3v2 size"},
		{"tag only", []byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 0}, "MP3 has no audio frames"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.mp3")
			require.NoError(t, os.WriteFile(path, testCase.data, 0o600))
			duration, err := readMP3FrameDuration(path, int64(len(testCase.data)))
			require.ErrorContains(t, err, testCase.diagnostic)
			assert.Zero(t, duration)
		})
	}
}
