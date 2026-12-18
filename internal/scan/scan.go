// Package scan walks a media root and turns audio files with matching TOML
// metadata into audiobooks.
package scan

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/alfg/mp4"
	"github.com/pelletier/go-toml/v2"

	"github.com/CallumKerson/Athenaeum/pkg/audiobooks"
)

type audioFormat struct {
	mimeType     string
	readDuration func(path string, size int64) (time.Duration, error)
}

const mp3Extension = ".mp3"

var audioFormats = map[string]audioFormat{
	".m4b":       {mimeType: "audio/mp4a-latm", readDuration: readM4BDuration},
	mp3Extension: {mimeType: "audio/mpeg", readDuration: readMP3Duration},
}

// errNoDuration marks an m4b without a movie header, usually a truncated or
// still-downloading file. Publishing it would hand subscribers a broken episode,
// and caching it would keep the zero duration even after the file is fixed.
var errNoDuration = errors.New("m4b has no readable duration")

// coverExtensions are probed in order; the first that exists wins.
var coverExtensions = []string{".jpg", ".jpeg", ".png"}

// Library walks mediaRoot and returns every audiobook under it, sorted by
// release date then title.
//
// An audiobook is an `.m4b` or `.mp3` file with a sibling `.toml` of the same base name.
// A file missing its companion, or one that cannot be parsed, is logged and
// skipped: one malformed book should not take the whole library offline.
//
// The cache is consulted for durations and updated in place; entries for files
// that no longer exist are pruned.
func Library(mediaRoot string, cache *Cache, logger *slog.Logger) ([]audiobooks.Audiobook, error) {
	var books []audiobooks.Audiobook
	seen := map[string]bool{}

	err := filepath.WalkDir(mediaRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Without the root there is no library at all; anything below it is
			// one unreadable corner of it, which costs only the books inside.
			if path == mediaRoot {
				return walkErr
			}
			logger.Warn("could not read path in the media root, skipping", "path", path, "error", walkErr)
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(entry.Name())
		format, supported := audioFormats[ext]
		if entry.IsDir() || !supported {
			return nil
		}

		tomlPath := strings.TrimSuffix(path, ext) + ".toml"
		if _, statErr := os.Stat(tomlPath); statErr != nil {
			logger.Warn("audiobook has no .toml metadata file, skipping", "path", path)
			return nil
		}

		// WalkDir normalises the paths it emits, so they are not always literally
		// prefixed by mediaRoot as written — a root of "./books" yields
		// "books/x.m4b". Trimming the string would leave the root in the path, and
		// from there in every enclosure URL and GUID.
		relPath, relErr := filepath.Rel(mediaRoot, path)
		if relErr != nil {
			logger.Warn("audiobook is not under the media root, skipping", "path", path, "error", relErr)
			return nil
		}
		relPath = "/" + filepath.ToSlash(relPath)
		seen[relPath] = true

		book, bookErr := readAudiobook(path, tomlPath, relPath, format, cache, logger)
		if bookErr != nil {
			// If ffprobe is unavailable and the frame reader cannot recover
			// the duration, keep the previous site intact. The file may be a
			// playable MP3 that the fallback reader cannot handle.
			if errors.Is(bookErr, errFFprobeUnavailable) {
				return fmt.Errorf("read audiobook %q: %w", path, bookErr)
			}
			logger.Warn("could not read audiobook, skipping", "path", path, "error", bookErr)
			return nil
		}
		books = append(books, book)
		return nil
	})
	if err != nil {
		return nil, err
	}

	cache.Prune(seen)
	sortByReleaseThenTitle(books)
	return books, nil
}

// readAudiobook fills an audiobook from its metadata file, then overwrites the
// fields derived from the media file itself. The TOML is parsed first so that
// hand-written values can never shadow the real duration or file size.
func readAudiobook(
	audioPath, tomlPath, relPath string,
	format audioFormat,
	cache *Cache,
	logger *slog.Logger,
) (audiobooks.Audiobook, error) {
	// Added shadows the book's own field so that any TOML value decodes, and
	// addedTime decides what it means: a bad Added must cost only the date,
	// never the whole book.
	var metadata struct {
		audiobooks.Audiobook
		Added any
	}

	tomlFile, err := os.Open(tomlPath)
	if err != nil {
		return metadata.Audiobook, err
	}
	defer tomlFile.Close()
	if err := toml.NewDecoder(tomlFile).Decode(&metadata); err != nil {
		return metadata.Audiobook, err
	}
	book := metadata.Audiobook

	info, err := os.Stat(audioPath)
	if err != nil {
		return book, err
	}
	// Opening a named pipe can block ffprobe while it waits for a writer.
	if filepath.Ext(audioPath) == mp3Extension && !info.Mode().IsRegular() {
		return book, errNonRegularMP3
	}

	duration, cached := cache.Lookup(relPath, info.Size(), info.ModTime())
	// Caches written before errNoDuration existed can hold a zero for a broken
	// file, which would otherwise stay published until the file changed.
	if !cached || duration == 0 {
		if duration, err = format.readDuration(audioPath, info.Size()); err != nil {
			return book, err
		}
		cache.Store(relPath, info.Size(), info.ModTime(), duration)
	}

	book.Path = relPath
	book.FileSize = uint64(info.Size()) //nolint:gosec // file sizes are never negative
	book.Duration = duration
	book.MIMEType = format.mimeType
	// The metadata's Added is the record to trust: re-imports and retags reset
	// the file's mtime. The mtime is only a fallback for books without a usable
	// Added, so that every scanned book has an added time.
	added, ok := addedTime(metadata.Added)
	if !ok {
		if metadata.Added != nil {
			logger.Warn("audiobook has an unusable Added, using the file's modification time",
				"toml", tomlPath, "added", metadata.Added)
		}
		added = info.ModTime().UTC()
	}
	book.Added = added
	// The cover sits beside the book, so its path is the book's with the
	// extension swapped — derived from relPath so it cannot disagree with it.
	if coverPath := findCover(audioPath); coverPath != "" {
		book.ImagePath = strings.TrimSuffix(relPath, filepath.Ext(relPath)) + filepath.Ext(coverPath)
	}

	return book, nil
}

// addedTime reads a decoded Added value as an instant in UTC. Local datetimes
// and dates are taken as UTC rather than the host's zone, so the same file
// gives the same instant on every machine. A bare time of day, a string or
// anything else names no date, so it reports false.
func addedTime(value any) (time.Time, bool) {
	switch added := value.(type) {
	case time.Time:
		return added.UTC(), true
	case toml.LocalDateTime:
		return added.AsTime(time.UTC), true
	case toml.LocalDate:
		return added.AsTime(time.UTC), true
	default:
		return time.Time{}, false
	}
}

func readM4BDuration(m4bPath string, size int64) (time.Duration, error) {
	file, err := os.Open(m4bPath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	info, err := mp4.OpenFromReader(file, size)
	if err != nil {
		return 0, err
	}
	if info.Moov == nil || info.Moov.Mvhd == nil || info.Moov.Mvhd.Timescale == 0 {
		return 0, errNoDuration
	}
	return time.Duration(
		(float32(info.Moov.Mvhd.Duration) / float32(info.Moov.Mvhd.Timescale)) * float32(time.Second),
	), nil
}

func findCover(audioPath string) string {
	basePath := strings.TrimSuffix(audioPath, filepath.Ext(audioPath))
	for _, ext := range coverExtensions {
		coverPath := basePath + ext
		if _, err := os.Stat(coverPath); err == nil {
			return coverPath
		}
	}
	return ""
}

// sortByReleaseThenTitle gives the build a deterministic item order. Books with
// no release date sort first, matching how they are treated in feeds.
func sortByReleaseThenTitle(books []audiobooks.Audiobook) {
	slices.SortStableFunc(books, func(a, b audiobooks.Audiobook) int {
		if order := releaseTime(&a).Compare(releaseTime(&b)); order != 0 {
			return order
		}
		return cmp.Compare(a.Title, b.Title)
	})
}

func releaseTime(book *audiobooks.Audiobook) time.Time {
	if book.ReleaseDate == nil {
		return time.Time{}
	}
	return book.ReleaseDate.AsTime(time.UTC)
}
