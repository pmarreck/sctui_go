# Prior plan context

Migrated from PLAN.md at d7d484e on 2026-12-02. Completed checklist items
are in ../PLAN_LOG.md; active tasks are in ../../PLAN.md. This file preserves
prior acceptance criteria, alternatives, holds, and historical design notes.
Statements about releases, APIs, and proposed code reflect their original dates;
they are not newly verified facts or authorization to resume held work.
The recurring requirement to run tests before code commits is an operating rule,
not an unfinished feature. The original wrapped text remains in Git at d7d484e.

# Implementation Plan for Open-Source SoundCloud TUI Client in Go

## Current Work: Distinct Go Executable Name (2026-08-14 EDT)

Goal: install this Go implementation as `sctui-go` so it can coexist with the
separate Rust `sctui` executable.

Done criteria:

Next small behavior:

## Current Work: Browser-Session Favorite Authorization (2026-08-14 EDT)

Goal: make current-track favorite toggling work through the browser session when
SoundCloud rejects the public single-track endpoint.

Done criteria:
- A failing client fixture reproduces the `GET /tracks/<id>` 403 and proves `f` can still send the correct authenticated favorite mutation.
- Player feedback reports the confirmed favorite state without relying on an endpoint the recovered browser session cannot access.
- A visible-browser write adapter handles a SoundCloud DataDome challenge, or Peter explicitly decides to leave favorite mutation browser-only.

Next small behavior:

## Current Work: Page Navigation for Track and Library Lists (2026-08-14 EDT)

Goal: make Page Up and Page Down navigate Search results, Playlists, playlist
tracks, and Favorites by the currently visible list page.

Done criteria:

Next small behavior:

## Current Work: Search Playback and Track Favoriting (2026-08-14 EDT)

Goal: make Search track double-clicks play the selected result and let `f`
toggle the current track's favorite state with clear playback feedback.

Done criteria:

Next small behavior:

## Current Work: Search Result Mouse Selection (2026-08-14 EDT)

Goal: let a left click on a visible Search result select that result, matching
the existing keyboard and mouse-wheel selection semantics.

Done criteria:

Next small behavior:

## Deferred TBD: Reusable TUI Text Input (2026-07-24 EDT)

Goal: replace Search's hand-rolled query editing with a deterministic reusable
text-input control, then use that control for the personal-library filters.

Status: deferred to preserve Peter's remaining Codex budget. No implementation
or dependency update is authorized until this becomes a priority again.

Done criteria:
- The control accepts UTF-8 text editing and reports every handled key plus submit/clear/value-change state to its owning controller.
- Focus and tab-order metadata are explicit; focused and blurred rendering can use different configurable Lipgloss styles.
- The control supports no-border, fixed-width, and bounded percentage-of-terminal-width rendering without I/O or clock reads.
- Search migrates without changing its established submit, clear, or result-selection behavior.
- Playlists and Favorites filters use the control rather than duplicating text-editing logic.

TBD design decision:
- **A. Bubbles v0.20 adapter (recommended when resumed):** add the maintained, Bubble Tea v1-compatible `textinput` control behind a small local pure adapter that supplies parent event results, bounded percentage widths, and configurable outer borders. Pros: Unicode editing, cursor positioning, and overflow behavior are maintained upstream. Cons: a new dependency and a small adapter remain necessary for this fork's contract.
- **B. Fully local pure model:** implement editing and rendering in sctui. Pros: no dependency and an exact minimal API. Cons: sctui owns mature Unicode cursor, deletion, and overflow behavior already supplied by Bubbles.
- **C. Bubble Tea v2 migration:** upstream is now v2.0.6, but this changes import paths, `View`'s return type, key/mouse APIs, and terminal-feature declaration across the entire app. Pros: current renderer and input protocol support. Cons: disproportionate app-wide migration risk for this feature. The actual UI surface is only four interactive tabs, boxes, a progress bar, and lists, so do not reject this option on assumed complexity alone. When resumed, start with a compile-only migration spike that counts the affected interfaces and test changes before choosing it over the adapter.
- Decide whether active Library filters keep text focus for cursor editing or pass left/right arrows through to playlist navigation. The current product requirement for right-arrow playlist entry makes automatic text focus a meaningful interaction tradeoff.

Resume point:
- Define the control's pure configuration, width resolution, edit result, and focus contract with failing unit tests. Curiosity poke: can parent components schedule live/debounced filtering from a key result without giving the input control asynchronous responsibilities?

## Deferred TBD: Virtual Terminal Interaction Tests (2026-07-24 EDT)

Goal: make scripted keyboard, mouse, text-input, and rendering interactions
testable against `sctui`'s Bubble Tea model without a real terminal session.

Status: deferred with the text-input work. The installed Bubble Tea v1.3.5
offers `WithInput`, `WithOutput`, `WithoutRenderer`, and `Program.Send`, but
does not provide a virtual-terminal test harness.

Done criteria:
- A deterministic test harness can drive an application model with scripted key, mouse, and resize messages and expose the pure rendered frame after each step.
- The harness reuses Bubble Tea's supported test/headless API where it covers the requirement and owns only the missing adapter logic.
- Existing interaction tests migrate one representative keyboard, mouse, and text-entry flow to the harness.
- The harness rejects unsupported asynchronous commands explicitly rather than hiding timing dependencies in tests.

TBD design decision:
- **A. Semantic scripted-model harness (recommended):** feed explicit `tea.KeyMsg`, `tea.MouseMsg`, and `tea.WindowSizeMsg` values into `Model.Update`, capture `View()` after each step, and reject asynchronous commands unless a test provides an explicit deterministic executor. Pros: fast, no escape-sequence parser, and directly tests sctui's behavior. Cons: it does not test Bubble Tea's raw terminal input decoder.
- **B. Raw virtual-terminal adapter:** use `Program` I/O and synthesize terminal escape sequences before asserting rendered frames. Pros: covers raw input decoding. Cons: asynchronous renderer behavior and terminal protocol emulation add substantial complexity with little current product value.

Resume point:
- Audit the installed Bubble Tea testing and headless APIs before designing a project harness. Curiosity poke: can direct `Model.Update` calls give us all deterministic semantics without emulating terminal escape-sequence parsing?

## Deferred TBD: Bubble Tea Capability and Upgrade Audit (2026-07-24 EDT)

Goal: determine whether a maintained Bubble Tea release or its official
component ecosystem already provides the input control or deterministic
interaction-testing support required by this fork.

Audit result: Bubble Tea v2.0.6 is current, while sctui uses v1.3.5. The
official Bubbles v0.20.0 package supplies a Bubble Tea v1-compatible
`textinput` control. Its static-cursor mode can avoid timer-driven blink state,
but it does not by itself provide sctui's requested parent event contract or
percentage/bounded layout policy.

Done criteria:
- Compare the pinned Bubble Tea version with the current upstream release and its official component packages using primary sources.
- Record whether an update would replace local code or merely add API churn and migration risk.
- If an upgrade is justified, add a failing compatibility test and complete the smallest supported update before building local equivalents.

TBD decision:
- Preserve the current Bubble Tea v1 pin until a separately scoped v2 migration proves its benefit. Revisit Bubbles v0.20.0 only when input work resumes and option A above is selected.

## Current Work: Wheel Navigation Granularity (2026-07-24 EDT)

Goal: make ordinary mouse-wheel navigation move one visible selection at a
time, with Shift+wheel moving five selections at a time.

Done criteria:

Next small behavior:

## Deferred TBD: Personal Library Filters (2026-07-24 EDT)

Goal: let Peter narrow the Playlists and Favorites lists from a field at the
top of each list.

Status: deferred behind the input-control decision. The intended matching
policy is case-insensitive playlist title/owner and favorite title/artist,
while selection and playback retain original collection indices. Entering
playlist detail clears the top-level playlist filter rather than filtering
tracks.

Done criteria:
- Playlists and Favorites each render an editable filter field above their current list content.
- Filtering preserves keyboard, wheel, mouse, and playback behavior for the matching visible items.
- Entering playlist detail clears the top-level Playlists filter before tracks render.
- Empty-match and filter-clear states are deterministic and documented by focused tests.

Next small behavior:
- Identify the current library renderer and input ownership boundaries. Curiosity poke answered: match playlist title/owner and favorite title/artist while retaining original collection indices. Playlist detail always clears the top-level filter rather than applying it to tracks.

## Completed Work: Pointer Seek (2026-07-27 10:45 EDT)

Goal: let Player-view clicks on the playback progress bar seek directly to the
corresponding track position.

Done criteria:

Design notes:
- `PlayerComponent.SeekToFraction(fraction)` maps 0.0–1.0 onto the track and reuses the existing async Seek command; clamps out-of-range fractions.
- `PlayerComponent.ProgressBarViewport()` reports the bar's (row, startX, width) relative to the player View, computed from the same pieces renderPlayingView lays out. `handleMouse` adds the header height for the absolute row.
- Geometry is pinned to real rendered output by `TestProgressBarViewport_MatchesRender` (the rendered █ run is the independent oracle), so any future layout drift fails the test rather than silently mis-seeking. Compact layouts (height <= 8) disable click-seek for now.
- Not done: a controls-line hint ("Click bar: Seek") — deferred to avoid help text overflow on narrow terminals.

## Current Work: Tab Hover Highlight (2026-07-24 EDT)

Goal: give tabs a subtle rollover state in terminals that support all-motion
mouse reporting, without changing the active view until an explicit click or
keyboard action.

Done criteria:

Next small behavior:

## Current Work: Protected Playback Architecture Spike (2026-07-23 EDT)

Goal: determine whether representative SoundCloud+ tracks use a browser CDM/EME
playback path or an ordinary authenticated streaming path, without extracting
credentials, licenses, keys, encrypted media, or decoded audio.

Done criteria:

Next small behavior:

## Current Work: Fork Documentation Catch-up (2026-07-22 EDT)

Goal: document the behavior this fork added beyond `barnabasJ/sctui` and make
the documented development workflow match the reproducible Nix build.

Done criteria:

Next small behavior:

## Current Work: Library Refresh Shortcut (2026-07-21 EDT)

Goal: let the user explicitly refresh their SoundCloud library without leaving
the current TUI context.

Done criteria:

Next small behavior:

## Current Work: Terminal Playback Indicator (2026-07-20 EDT)

Goal: make active SoundCloud playback visible in the terminal tab title.

Done criteria:

Next small behavior:

## Current Work: Mechatron Prime CI (2026-07-17 EDT)

Goal: move repository CI from retired Garnix assumptions to the Thelio-hosted
Mechatron Prime exact-commit workflow.

Done criteria:

Next small behavior:

## Current Work: Spaces in Search Input (2026-07-17 EDT)

Goal: let search queries contain spaces without toggling active playback.

Done criteria:

Next small behavior:

## Current Work: Seek Before First Progress Update (2026-07-10 EDT)

Goal: prevent `→` from seeking to zero when the audio backend knows the track
duration but the UI has not received its first duration update yet.

Done criteria:

## Current Work: Ctrl+Q Quit Shortcut (2026-07-10 EDT)

Goal: accept the conventional `Ctrl+Q` quit shortcut alongside `Ctrl+C`.

Done criteria:

## Current Work: Visible Unplayable-Track Skips (2026-07-10 EDT)

Goal: make automatic playlist/Favorites skipping visible and explain why a
track was skipped, without delaying the TUI event loop.

Done criteria:

Next small behavior:

## Current Work: Mouse Wheel Selection (2026-07-10 EDT)

Goal: restore wheel-based list navigation after mouse click handling began
consuming all Bubble Tea mouse messages.

Done criteria:

Next small behavior:

## Previous Work: Collection Playback and Reliable Seeking (2026-07-10 EDT)

Goal: make repeated seeks reliable, continue through the active
playlist or Favorites collection after a track completes or cannot be played,
and make the library usable with mouse or long collections.

Done criteria:

Next small behaviors:

## Current Work: SoundCloud+ DRM Stream Detection (2026-07-08 EDT)

Goal: stop reporting misleading transcoding 404s for major-label SoundCloud+
tracks that only expose DRM-protected HLS streams.

Done criteria:

Next small behaviors:

## Previous Work: Interruptible Playback + Timeout Alignment (2026-07-08 EDT)

Goal: make selecting a second track interrupt current playback before SoundCloud
stream resolution, preserve private playlist context through playback, and remove
the mismatched TUI/CLI startup timeouts.

Done criteria:

Next small behaviors:

## Previous Work: Playback Reuse + Large Playlist Fixes (2026-07-08 EDT)

Goal: make repeated track playback and very large personal playlists reliable.

Done criteria:

Next small behaviors:

## Previous Work: AAC/HLS Playback via ffmpeg (2026-07-07 EDT)

Goal: decode SoundCloud AAC/HLS streams reliably by shelling out to ffmpeg,
loading decoded PCM into memory so seeking/skipping is local once playback
starts.

Done criteria:

Next small behaviors:

## Previous Work: Personal Playlist TUI Integration (2026-07-07 EDT)

Goal: let a signed-in SoundCloud browser session browse personal/private playlists
inside the interactive TUI and play selected tracks.

Done criteria:
- `./test` and `./build` pass before each commit.

Next small behaviors:

## Current Status (December 2024)

### ✅ COMPLETED PHASES
- **Phase 1-4**: Complete TUI implementation with working audio playback
- **Phase 5**: Real audio implementation with HTTP streaming
- **Recent Fix**: Audio playback reliability and user feedback system
- **Phase 6**: Direct URL playback feature with auto-restart functionality
- **Phase 7**: Audio streaming responsiveness improvements

#### Latest Improvements (Audio Streaming & UI Responsiveness)
- ✅ **Direct Play Feature**: Added `--play <url>` flag for immediate track playback
- ✅ **Debug Tools**: Implemented `--test-audio` and `--test-tui` for troubleshooting
- ✅ **Auto-Restart**: Position-preserving restart for premature playback stops
- ✅ **Error Investigation**: Deep analysis of Beep library premature stopping issues
- ✅ **State Management**: Enhanced premature stop detection and recovery
- ✅ **Buffered Streaming**: Implemented BufferedStreamPlayer with progressive download
- ✅ **Audio/UI Coordination**: Fixed blocking issues between audio loading and UI responsiveness
- ✅ **Timeout Management**: Added proper timeout protection to prevent hanging
- ✅ **Error Handling**: Enhanced error recovery and state transitions for audio playback

#### Technical Architecture Achieved
- Complete Bubble Tea TUI with Search/Player/Playlists/Favorites views
- Real SoundCloud API integration via github.com/zackradisic/soundcloud-api
- Beep audio library with streaming MP3/WAV support
- Comprehensive error handling and state management
- Test-driven development with unit and integration tests

### 🎯 NEXT PHASE: Production Readiness

## OAuth 2.0 Browser-Based Authentication

### SoundCloud API registration challenges mean you cannot get official API access

The SoundCloud API v1 is **currently closed for new registrations** as of 2024,
presenting a fundamental challenge for new open-source projects. The unofficial
API v2 violates Terms of Service and is unreliable. For a legitimate open-source
implementation, you'll need to implement one of these strategies:

1. **User-provided API credentials** - Transfer responsibility to users who have existing access
2. **Contact SoundCloud directly** - Request special developer access for your open-source project
3. **Implement OAuth with placeholder credentials** - Allow users to configure their own client ID/secret

### Secure OAuth implementation pattern

Using the GitHub CLI approach as a reference, implement a dual-flow OAuth
strategy:

```go
// Core OAuth flow structure
type OAuthFlow struct {
    config      *oauth2.Config
    keyring     keyring.Keyring
    deviceFlow  bool
    verifier    string // For PKCE
}

// Implement browser-based flow with PKCE
func (f *OAuthFlow) AuthorizeBrowser(ctx context.Context) (*oauth2.Token, error) {
    // Generate PKCE verifier
    f.verifier = oauth2.GenerateVerifier()

    // Start local callback server
    redirectURL := "http://127.0.0.1:8888/callback"
    f.config.RedirectURL = redirectURL

    // Generate authorization URL with PKCE challenge
    authURL := f.config.AuthCodeURL("state",
        oauth2.AccessTypeOffline,
        oauth2.S256ChallengeOption(f.verifier))

    // Open browser
    if err := browser.OpenURL(authURL); err != nil {
        return nil, fmt.Errorf("failed to open browser: %w", err)
    }

    // Start callback server and wait for code
    code := f.waitForCallback()

    // Exchange code for token with PKCE verifier
    return f.config.Exchange(ctx, code, oauth2.VerifierOption(f.verifier))
}
```

### Token storage security

Use **99designs/keyring** for cross-platform secure storage with fallback to
encrypted config file:

```go
type TokenManager struct {
    keyring keyring.Keyring
    appName string
}

func (tm *TokenManager) StoreToken(token *oauth2.Token) error {
    // Try keyring first
    data, _ := json.Marshal(token)
    err := tm.keyring.Set(keyring.Item{
        Key:  "soundcloud_token",
        Data: data,
        Label: "SoundCloud OAuth Token",
    })

    if err != nil {
        // Fallback to encrypted file with user warning
        log.Warn("Failed to store token securely, using encrypted file")
        return tm.storeEncryptedFile(token)
    }
    return nil
}
```

## API Integration Architecture

### Rate limiting implementation

SoundCloud enforces **15,000 requests per day** - implement aggressive rate
limiting:

```go
type RateLimitedClient struct {
    httpClient *http.Client
    limiter    *rate.Limiter
    cache      *ttlcache.Cache
}

func NewSoundCloudClient() *RateLimitedClient {
    return &RateLimitedClient{
        httpClient: &http.Client{Timeout: 30 * time.Second},
        limiter:    rate.NewLimiter(rate.Every(24*time.Hour/15000), 10), // burst of 10
        cache:      ttlcache.NewCache(),
    }
}

func (c *RateLimitedClient) Get(ctx context.Context, url string) (*http.Response, error) {
    // Check cache first
    if cached, exists := c.cache.Get(url); exists {
        return cached.(*http.Response), nil
    }

    // Rate limit
    if err := c.limiter.Wait(ctx); err != nil {
        return nil, err
    }

    // Make request with exponential backoff
    return c.doWithRetry(ctx, url)
}
```

### Error handling with retry logic

```go
func (c *RateLimitedClient) doWithRetry(ctx context.Context, url string) (*http.Response, error) {
    backoff := []time.Duration{1 * time.Second, 3 * time.Second, 10 * time.Second}

    var lastErr error
    for attempt, delay := range backoff {
        resp, err := c.httpClient.Get(url)

        if err == nil && resp.StatusCode < 500 {
            if resp.StatusCode == 429 { // Rate limited
                retryAfter := resp.Header.Get("Retry-After")
                time.Sleep(parseRetryAfter(retryAfter))
                continue
            }
            return resp, nil
        }

        lastErr = err
        if attempt < len(backoff)-1 {
            time.Sleep(delay)
        }
    }

    return nil, fmt.Errorf("request failed after retries: %w", lastErr)
}
```

## Audio Streaming Architecture

### Streaming buffer management

Implement progressive download with intelligent buffering:

```go
type AudioStreamer struct {
    url         string
    buffer      *ring.Ring
    bufferSize  int
    preloadSize int
    client      *http.Client
    mu          sync.RWMutex
}

func (s *AudioStreamer) Stream(ctx context.Context) (beep.StreamCloser, beep.Format, error) {
    // Start progressive download in background
    go s.downloadInBackground(ctx)

    // Wait for initial buffer fill
    s.waitForPreload()

    // Create custom streamer that reads from ring buffer
    return &BufferedStreamer{
        buffer: s.buffer,
        format: s.detectFormat(),
    }, s.format, nil
}

func (s *AudioStreamer) downloadInBackground(ctx context.Context) {
    req, _ := http.NewRequestWithContext(ctx, "GET", s.url, nil)
    req.Header.Set("Range", fmt.Sprintf("bytes=%d-", s.currentPos))

    resp, err := s.client.Do(req)
    if err != nil {
        return
    }
    defer resp.Body.Close()

    buffer := make([]byte, 32*1024) // 32KB chunks
    for {
        n, err := resp.Body.Read(buffer)
        if n > 0 {
            s.mu.Lock()
            s.buffer.Value = buffer[:n]
            s.buffer = s.buffer.Next()
            s.mu.Unlock()
        }

        if err == io.EOF {
            break
        }
    }
}
```

### Beep audio integration

```go
type Player struct {
    ctrl     *beep.Ctrl
    volume   *effects.Volume
    format   beep.Format
    speaker  *sync.Once
}

func (p *Player) Play(streamer beep.StreamCloser, format beep.Format) error {
    // Initialize speaker once
    p.speaker.Do(func() {
        speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
    })

    // Wrap with control and volume
    p.ctrl = &beep.Ctrl{Streamer: streamer}
    p.volume = &effects.Volume{
        Streamer: p.ctrl,
        Base:     2,
        Volume:   0,
    }

    speaker.Play(p.volume)
    return nil
}
```

## TUI Architecture with Bubble Tea

### Project structure

```
soundcloud-tui/
├── cmd/
│   └── sctui/
│       └── main.go
├── internal/
│   ├── ui/
│   │   ├── app/
│   │   │   └── app.go         # Main app model
│   │   ├── components/
│   │   │   ├── player/        # Player controls
│   │   │   ├── search/        # Search interface
│   │   │   └── playlist/      # Playlist view
│   │   └── styles/
│   │       └── theme.go        # Lipgloss styles
│   ├── audio/
│   │   ├── player.go          # Audio player interface
│   │   ├── beep.go            # Beep implementation
│   │   └── stream.go          # Streaming logic
│   ├── api/
│   │   ├── client.go          # SoundCloud API client
│   │   ├── auth.go            # OAuth implementation
│   │   └── models.go          # API data models
│   └── config/
│       ├── config.go          # Configuration management
│       └── keyring.go         # Secure storage
└── pkg/
    └── soundcloud/            # Public API wrapper
```

### Main application model

```go
type App struct {
    // Sub-components
    player   player.Model
    search   search.Model
    playlist playlist.Model

    // Audio state
    audioPlayer audio.Player
    nowPlaying  *api.Track

    // UI state
    activeView  View
    windowSize  tea.WindowSizeMsg

    // Business logic
    client *api.Client
    config *config.Config
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return a.handleKeypress(msg)

    case tea.WindowSizeMsg:
        a.windowSize = msg
        return a, a.propagateResize()

    case player.PlaybackMsg:
        return a.handlePlayback(msg)

    case api.SearchResultMsg:
        a.search.SetResults(msg.Tracks)
        return a, nil
    }

    // Delegate to active component
    return a.delegateUpdate(msg)
}
```

### Component communication pattern

Use commands for all async operations and cross-component communication:

```go
// Audio state updates
func audioProgressTick() tea.Cmd {
    return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
        return progressUpdateMsg{time: t}
    })
}

// API requests
func searchTracks(query string, client *api.Client) tea.Cmd {
    return func() tea.Msg {
        tracks, err := client.Search(query)
        if err != nil {
            return errMsg{err}
        }
        return searchResultMsg{tracks}
    }
}
```

## Testing Strategy

### Unit testing with mocks

```go
// Mock audio player for testing
type MockPlayer struct {
    mock.Mock
}

func (m *MockPlayer) Play(url string) error {
    args := m.Called(url)
    return args.Error(0)
}

// Test model updates
func TestPlayerModel_PlayTrack(t *testing.T) {
    mockPlayer := new(MockPlayer)
    mockPlayer.On("Play", "http://example.com/track.mp3").Return(nil)

    model := player.New(mockPlayer)
    _, cmd := model.Update(player.PlayMsg{URL: "http://example.com/track.mp3"})

    require.NotNil(t, cmd)
    mockPlayer.AssertExpectations(t)
}
```

### Integration testing with teatest

```go
func TestAppIntegration(t *testing.T) {
    // Create test model with mocked dependencies
    app := createTestApp()

    tm := teatest.NewTestModel(t, app,
        teatest.WithInitialTermSize(80, 24))

    // Simulate user interaction
    tm.Send(tea.KeyMsg{Type: tea.KeyCtrlS}) // Open search
    tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("test song")})
    tm.Send(tea.KeyMsg{Type: tea.KeyEnter})

    // Wait for search to complete
    teatest.WaitFor(t, tm.Output(), func(out []byte) bool {
        return strings.Contains(string(out), "Search Results")
    })

    // Verify output
    golden := filepath.Join("testdata", "search_results.golden")
    teatest.RequireEqualOutput(t, tm.FinalOutput(t), golden)
}
```

## CI/CD Configuration

### GitHub Actions workflow

```yaml
name: Build and Release

on:
  push:
    branches: [main]
    tags: ["v*"]
  pull_request:

jobs:
  test:
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
        go: ["1.21", "1.22"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go }}

      - name: Install dependencies
        run: |
          if [ "$RUNNER_OS" == "Linux" ]; then
            sudo apt-get update
            sudo apt-get install -y libasound2-dev
          fi
        shell: bash

      - name: Run tests
        run: go test -v -race ./...

      - name: Run linter
        uses: golangci/golangci-lint-action@v3

  release:
    if: startsWith(github.ref, 'refs/tags/')
    needs: test
    runs-on: ubuntu-latest
    strategy:
      matrix:
        include:
          - goos: linux
            goarch: amd64
          - goos: linux
            goarch: arm64
          - goos: darwin
            goarch: amd64
          - goos: darwin
            goarch: arm64
          - goos: windows
            goarch: amd64

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"

      - name: Build binary
        env:
          GOOS: ${{ matrix.goos }}
          GOARCH: ${{ matrix.goarch }}
          CGO_ENABLED: 0
        run: |
          go build -ldflags="-s -w" -o sctui-${{ matrix.goos }}-${{ matrix.goarch }} ./cmd/sctui

      - name: Upload release assets
        uses: softprops/action-gh-release@v1
        with:
          files: sctui-*
```

## Key Implementation Considerations

### Security best practices

1. **Never embed SoundCloud API secrets** in open source code
2. **Use PKCE for all OAuth flows** to prevent authorization code interception
3. **Store tokens in system keyring** with encrypted file fallback
4. **Validate all API responses** and handle rate limiting gracefully

### Performance optimization

1. **Aggressive caching** to minimize API calls (15k/day limit)
2. **Progressive audio download** with ring buffer for smooth playback
3. **Concurrent component updates** using Bubble Tea commands
4. **Lazy loading** for search results and playlists

### User experience

1. **Vim-style keybindings** for navigation
2. **Real-time search** with debouncing
3. **Progress bars** for playback and downloads
4. **Responsive layout** that adapts to terminal size

### Distribution strategy

1. **go install** support: `go install github.com/yourusername/soundcloud-tui@latest`
2. **Homebrew formula** for macOS users
3. **Snap package** for Linux with audio permissions
4. **GitHub releases** with pre-built binaries

This implementation plan provides a solid foundation for building a
production-ready SoundCloud TUI client while navigating the API access
limitations and ensuring security, performance, and excellent user experience.
