# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

This project uses [mise](https://mise.jdx.dev/) for task running and tool version management.
Run `mise tasks` to see all available tasks.
Go modules are downloaded automatically before `mise run` when `go.mod` or `go.sum` change, through mise's experimental `go` deps provider.

### Building and Testing

- **Compile**: `mise run golang:compile` - Compiles the binary for the current OS/architecture
- **Test**: `mise run test` or `go test ./...` - Run all tests
- **Fix**: `mise run fix-all` - Runs all formatters and auto-fixable linters via [hk](https://hk.jdx.dev/)
- **Check**: `mise run check-all` - Runs all linters without fixing
- **CI**: `mise run ci` - Runs `check-auto` and `test` (used in CI pipeline).
  `check-auto` checks all files on main or when a branch changes mise, hk or linter config, otherwise only the files the branch changed

Run `mise run fix-all` and `mise run test` before committing.
Linters are also wired to git hooks through `.config/hk.pkl`: fast formatters on pre-commit, golangci-lint as well on pre-push.

## Architecture Overview

Athenaeum is a static site generator.
`athenaeum build` scans a library of `.m4b` and `.mp3` audiobooks and writes a tree of podcast feeds, which any web server can serve.
There is no server process, no database and no request path.

### Packages

- `pkg/audiobooks` - The `Audiobook` entity, the `Genre` enum and description formatting
- `internal/scan` - Walks the media root, reads `.toml` metadata and caches audio durations.
  It parses the M4B movie header directly and uses `ffprobe` for MP3 durations, counting audio frames when the probe cannot run.
  A book's `Added` time comes from its `.toml`, normalised to UTC (local datetimes and dates are read as UTC), falling back to the audio file's mtime when the key is missing or names no date, which is logged rather than skipping the book; nothing renders it yet, so it does not affect feed or HTML output
- `internal/cover` - Makes the square JPEG thumbnails the HTML pages show, with a cache of thumbnails keyed by each cover's path, size and mtime
- `internal/feed` - Renders a list of audiobooks as an iTunes-compatible RSS 2.0 feed
- `internal/site` - Decides which feeds and pages exist at which paths (`plan.go`), builds the browsable HTML pages from that plan (`html.go`) and writes the tree (`build.go`)
- `internal/fsutil` - Atomic and write-if-changed file helpers
- `cmd/athenaeum` - Cobra commands and config loading
- `static`, `templates` - Embedded assets (artwork, stylesheet, self-hosted Literata and Figtree fonts under the OFL in `fonts-OFL.txt`, the headphones icon) and the HTML page templates

### Data Flow

1. `scan.Library` walks the media root for `.m4b` or `.mp3` files with matching `.toml` sidecars
2. `site.Plan` returns the main feed and a section each for authors, narrators, genres and tags.
   Every name in a section carries its feed paths, the feed path pages link to, and the slug of its HTML page.
   Colliding slugs get `-2`, `-3` in the section's sort order: authors, narrators and tags by normalised name (lowercase, whitespace removed), so `Ann-Leckie` keeps `ann-leckie` and `Ann Leckie` gets `ann-leckie-2`; genres in `Genre` enum order.
   Each section also maps every spelling a book lists to its page's slug, so pages link books to names without normalising them again
3. `site.Build` renders each feed with the `feed.Renderer` that `feed.New` built from the config, and writes it to every path in its plan.
   It then writes a thumbnail of each cover to the path the plan gave it (`covers/` plus a hash of the cover's library path); a cover that cannot be decoded is logged and left out
4. `site.buildHTML` turns the plan into the browsable pages: a home page (library totals, a cover mosaic, the latest releases and genre tiles, all drawn from the main feed's books), `/books/` with client-side search, genre and length filters, sorting and a list view (`static/filter.js`, which reads data attributes on each row and keeps its state in the URL; without script the page shows the full list), a page per book at `/books/<slug>/` (slugs from the plan, numbered by library path when titles collide), an index plus a page per series at `/series/<slug>/` (HTML only, no feed; `Plan` groups books by series title and shared author, so two authors' series with one title get separate pages), an index plus a page per name for each section, and `/stats/` (totals, hours by genre, top narrators, books by decade and the longest book, drawn as CSS bars with the numbers as text).
   Book pages play audio from `feed.Renderer.AudioURL`, the enclosure URL, and show descriptions as plain-text paragraphs from `Description.Paragraphs`, never as the library's own HTML.
   Names marked `Hidden` (an excluded genre, or a name whose books are all in genres under `ExclusionsFromSite`) get no page, though their feeds are still written; books in those genres get no page, cover or series entry either
5. Stale files from previous builds are swept, and Overcast is optionally notified

### Constraints that must not be broken

- **A feed item's `<guid>` is its enclosure URL.**
  Changing how either is built makes every subscriber re-download the whole library.
  The feed package owns every published URL: `feed.New` validates the Host and trims its trailing slash once, the media prefix and artwork path are private to it, and `cmd` only passes config in.
  `feed.mediaURL` is the only place media URLs are constructed, and file paths are assigned to `url.URL.Path` so that `?`, `#` and `%` in filenames are escaped rather than parsed.
- **Rebuilds must be idempotent.**
  Rendering is deterministic — no timestamps in the output — and `fsutil.WriteIfChanged` skips unchanged files so their mtimes, and therefore the web server's ETags, stay stable.
- **One book can be reachable under several spellings.**
  Names that normalise identically (`V.E. Schwab` / `V. E. Schwab`) each need their own feed path, and every genre gets a feed even when empty.
- **The build refuses to write into a directory it does not own**, recognised by the `.athenaeum-site` marker file.
  The sweep only removes paths listed in the previous build's `.athenaeum-manifest`, never other files in the site root.

### Configuration

- TOML config at `~/.config/athenaeum/athenaeum.toml` (XDG paths resolved by hand — `os.UserConfigDir()` returns
  `~/Library/...` on macOS and ignores `XDG_CONFIG_HOME`)
- Duration cache at `~/.cache/athenaeum/m4b.json`, and cover thumbnails beside it in `~/.cache/athenaeum/covers/`; `--no-cache` skips both
- Required: `Host` (external URL), `Media.Root` (library path) and `Site.Root` (output path)
- Audiobook layout: `$MEDIA_ROOT/Author/Audiobook/Audiobook.m4b` or `Audiobook.mp3`, alongside `Audiobook.toml`

### Testing

- Unit tests use testify/assert and testify/require
- `internal/feed/testdata` holds feeds captured from the previous server implementation; they are matched byte for byte
  as a parity guarantee for existing subscribers
- `internal/site/testdata/golden_manifest.txt` hashes the build plan rather than the output tree, because a case insensitive filesystem would fold distinct feed paths together and make a golden tree unportable.
  Regenerate with `go test ./internal/site -update`
- Test audiobooks live in the root `testdata/` directory

## Import Organization

- Standard library imports first
- Third-party imports second
- Local imports last with company prefix `github.com/CallumKerson`
- Project imports use full path: `github.com/CallumKerson/Athenaeum/internal/...`

## Code Patterns

- Prefer direct functions; structs are for data, not for behaviour that a function would express as well
- Comments explain why a thing is the way it is, not what the line does
