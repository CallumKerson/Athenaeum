package scan

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

var (
	errInvalidMP3Frame     = errors.New("invalid or unsupported MP3 frame")
	errNoMP3Frames         = errors.New("MP3 has no audio frames")
	errUnsupportedID3Major = errors.New("unsupported ID3v2 version")
	errInvalidID3Size      = errors.New("invalid ID3v2 size")
)

// readMP3FrameDuration counts samples without decoding audio. Frame sizes
// come from each header so changes in bitrate do not skew the duration.
func readMP3FrameDuration(path string, size int64) (time.Duration, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	start, err := mp3AudioStart(file, size)
	if err != nil {
		return 0, err
	}

	reader := bufio.NewReaderSize(io.NewSectionReader(file, start, size-start), 64*1024)
	var totalSamples int64
	var sampleRate int
	var header [4]byte
	for remaining := size - start; remaining > 0; {
		if _, err := io.ReadFull(reader, header[:]); err != nil {
			return 0, err
		}
		if remaining == 128 && string(header[:3]) == "TAG" {
			// ID3v1 occupies exactly 128 bytes at the end of the file.
			if _, err := reader.Discard(128 - len(header)); err != nil {
				return 0, err
			}
			break
		}
		frameSize, samples, rate := mp3FrameInfo(header)
		if frameSize == 0 || (sampleRate != 0 && rate != sampleRate) {
			return 0, fmt.Errorf("%w at byte %d", errInvalidMP3Frame, size-remaining)
		}
		if int64(frameSize) > remaining {
			return 0, io.ErrUnexpectedEOF
		}
		if _, err := reader.Discard(frameSize - len(header)); err != nil {
			return 0, err
		}

		totalSamples += int64(samples)
		sampleRate = rate
		remaining -= int64(frameSize)
	}
	if totalSamples == 0 {
		return 0, errNoMP3Frames
	}

	// Divide first to avoid overflowing nanoseconds on long audiobooks.
	rate := int64(sampleRate)
	return time.Duration(totalSamples/rate)*time.Second +
		time.Duration(totalSamples%rate)*time.Second/time.Duration(rate), nil
}

func mp3AudioStart(file *os.File, size int64) (int64, error) {
	var header [10]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return 0, err
	}
	if string(header[:3]) != "ID3" {
		return 0, nil
	}
	if header[3] < 2 || header[3] > 4 {
		return 0, errUnsupportedID3Major
	}

	var tagSize int64
	for _, octet := range header[6:] {
		if octet&0x80 != 0 {
			return 0, errInvalidID3Size
		}
		tagSize = tagSize<<7 | int64(octet)
	}
	start := int64(len(header)) + tagSize
	if header[3] == 4 && header[5]&0x10 != 0 {
		start += 10 // The optional ID3v2.4 footer is outside the tag size.
	}
	if start > size {
		return 0, io.ErrUnexpectedEOF
	}
	return start, nil
}

func mp3FrameInfo(header [4]byte) (size, samples, sampleRate int) {
	version := header[1] >> 3 & 3
	layer := header[1] >> 1 & 3
	bitrateIndex := header[2] >> 4
	rateIndex := header[2] >> 2 & 3
	if header[0] != 0xff || header[1]&0xe0 != 0xe0 || version == 1 || layer != 1 ||
		bitrateIndex == 0 || bitrateIndex == 15 || rateIndex == 3 || header[3]&3 == 2 {
		return 0, 0, 0
	}

	rate := [...]int{44100, 48000, 32000}[rateIndex]
	var bitrate int
	if version == 3 { // MPEG-1
		bitrate = [...]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bitrateIndex]
		samples = 1152
	} else { // MPEG-2 and MPEG-2.5
		bitrate = [...]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bitrateIndex]
		samples = 576
		rate /= 2
		if version == 0 {
			rate /= 2
		}
	}
	padding := int(header[2] >> 1 & 1)
	return (samples/8)*bitrate*1000/rate + padding, samples, rate
}
