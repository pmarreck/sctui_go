package soundcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	soundcloudapi "github.com/zackradisic/soundcloud-api"

	"soundcloud-tui/internal/session"
)

const apiV2 = "https://api-v2.soundcloud.com"
const trackHydrationBatchSize = 50

// Client wraps the SoundCloud API client
type Client struct {
	api          *soundcloudapi.API
	httpClient   *http.Client
	authed       bool
	authSource   string
	apiV2BaseURL string
	clientID     string

	favoriteMu        sync.Mutex
	favoriteIDs       map[int64]struct{}
	favoriteIDsLoaded bool
}

// authTransport injects the web-session OAuth token on every request so the
// SoundCloud API treats us as the signed-in user.
type authTransport struct {
	token string
	base  http.RoundTripper
}

func (t *authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	r2.Header.Set("Authorization", "OAuth "+t.token)
	return t.base.RoundTrip(r2)
}

// Track represents a SoundCloud track
type Track struct {
	ID                  int64  `json:"id"`
	Title               string `json:"title"`
	Description         string `json:"description"`
	Duration            int64  `json:"duration"` // Duration in milliseconds
	ArtworkURL          string `json:"artwork_url"`
	StreamURL           string `json:"stream_url"`
	PermalinkURL        string `json:"permalink_url"`
	SecretToken         string `json:"secret_token"`
	PlaylistID          int64
	PlaylistSecretToken string
	Favorited           bool `json:"user_favorite"`
	User                User `json:"user"`
}

// Artist returns the artist name for the track
func (t Track) Artist() string {
	return t.User.FullName()
}

// DurationString returns a formatted duration string
func (t Track) DurationString() string {
	if t.Duration <= 0 {
		return "0:00"
	}

	totalSeconds := t.Duration / 1000
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60

	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

// User represents a SoundCloud user
type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// FullName returns the combined first and last name
func (u User) FullName() string {
	if u.FirstName == "" && u.LastName == "" {
		return u.Username
	}
	if u.FirstName == "" {
		return u.LastName
	}
	if u.LastName == "" {
		return u.FirstName
	}
	return u.FirstName + " " + u.LastName
}

// ClientInterface defines the interface for SoundCloud client
type ClientInterface interface {
	Search(query string) ([]Track, error)
	GetTrackInfo(url string) (*Track, error)
	GetDownloadURL(trackURL string, format string) (string, error)
}

// NewClient creates a SoundCloud client. It silently looks for a logged-in
// browser session; if found, requests authenticate as that user, otherwise it
// browses anonymously. Callers can use IsAuthenticated/AuthSource for a notice.
func NewClient() (*Client, error) {
	httpClient := &http.Client{}
	c := &Client{httpClient: httpClient, apiV2BaseURL: apiV2}

	if tok := session.Find(); tok != nil {
		httpClient.Transport = &authTransport{token: tok.Value, base: http.DefaultTransport}
		c.authed = true
		c.authSource = tok.Source
	}

	api, err := soundcloudapi.New(soundcloudapi.APIOptions{HTTPClient: httpClient})
	if err != nil {
		return nil, fmt.Errorf("failed to create SoundCloud API client: %w", err)
	}
	c.api = api
	c.clientID = api.ClientID()
	return c, nil
}

// IsAuthenticated reports whether a logged-in browser session was found.
func (c *Client) IsAuthenticated() bool { return c != nil && c.authed }

// AuthSource describes where the session came from (e.g. "Firefox (default)").
func (c *Client) AuthSource() string {
	if c == nil {
		return ""
	}
	return c.authSource
}

// GetTrackInfo retrieves track information by URL
func (c *Client) GetTrackInfo(url string) (*Track, error) {
	tracks, err := c.api.GetTrackInfo(soundcloudapi.GetTrackInfoOptions{
		URL: url,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get track info: %w", err)
	}

	if len(tracks) == 0 {
		return nil, fmt.Errorf("no track found for URL: %s", url)
	}

	// Use the first track from the results
	track := tracks[0]

	// Convert to our Track struct
	return &Track{
		ID:           track.ID,
		Title:        track.Title,
		Description:  track.Description,
		Duration:     track.DurationMS, // Use DurationMS field
		ArtworkURL:   track.ArtworkURL,
		PermalinkURL: track.PermalinkURL,
		SecretToken:  track.SecretToken,
		User: User{
			ID:        track.User.ID,
			Username:  track.User.Username,
			FirstName: track.User.FirstName,
			LastName:  track.User.LastName,
		},
	}, nil
}

// Search searches for tracks on SoundCloud
func (c *Client) Search(query string) ([]Track, error) {
	paginatedQuery, err := c.api.Search(soundcloudapi.SearchOptions{
		Query:  query,
		Kind:   soundcloudapi.KindTrack, // Search only for tracks
		Limit:  50,                      // Increase limit for more results
		Offset: 0,                       // Start from beginning
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	tracks, err := paginatedQuery.GetTracks()
	if err != nil {
		return nil, fmt.Errorf("failed to get tracks from search: %w", err)
	}

	// Convert to our Track structs
	result := make([]Track, len(tracks))
	for i, track := range tracks {
		result[i] = Track{
			ID:           track.ID,
			Title:        track.Title,
			Description:  track.Description,
			Duration:     track.DurationMS, // Use DurationMS field
			ArtworkURL:   track.ArtworkURL,
			PermalinkURL: track.PermalinkURL,
			SecretToken:  track.SecretToken,
			User: User{
				ID:        track.User.ID,
				Username:  track.User.Username,
				FirstName: track.User.FirstName,
				LastName:  track.User.LastName,
			},
		}
	}

	return result, nil
}

// GetDownloadURL gets a downloadable/streamable URL for a track
func (c *Client) GetDownloadURL(trackURL string, format string) (string, error) {
	// Use the SoundCloud API's GetDownloadURL method
	downloadURL, err := c.api.GetDownloadURL(trackURL, format)
	if err != nil {
		return "", fmt.Errorf("failed to get download URL: %w", err)
	}

	return downloadURL, nil
}

// GetTranscodingURL resolves an already-selected SoundCloud transcoding URL to
// the signed CDN media URL, avoiding a second permalink resolve during playback.
func (c *Client) GetTranscodingURL(ctx context.Context, transcodingURL string) (string, error) {
	if strings.TrimSpace(transcodingURL) == "" {
		return "", fmt.Errorf("transcoding URL cannot be empty")
	}

	u, err := url.Parse(transcodingURL)
	if err != nil {
		return "", fmt.Errorf("invalid transcoding URL: %w", err)
	}

	q := u.Query()
	if !q.Has("client_id") {
		clientID := c.soundCloudClientID()
		if clientID == "" {
			return "", fmt.Errorf("SoundCloud client ID unavailable")
		}
		q.Set("client_id", clientID)
		u.RawQuery = q.Encode()
	}

	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to create transcoding media request: %w", err)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("transcoding media request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		if len(body) > 0 {
			return "", fmt.Errorf("transcoding media request: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		return "", fmt.Errorf("transcoding media request: HTTP %d", resp.StatusCode)
	}

	var media struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&media); err != nil {
		return "", fmt.Errorf("failed to decode transcoding media response: %w", err)
	}
	if media.URL == "" {
		return "", fmt.Errorf("transcoding media response had no URL")
	}
	return media.URL, nil
}

func (c *Client) soundCloudClientID() string {
	if c == nil {
		return ""
	}
	if c.clientID != "" {
		return c.clientID
	}
	if c.api != nil {
		return c.api.ClientID()
	}
	return ""
}

// GetTrackInfoWithOptions gets track info using SoundCloud API options (for RealSoundCloudAPI compatibility)
func (c *Client) GetTrackInfoWithOptions(options soundcloudapi.GetTrackInfoOptions) ([]soundcloudapi.Track, error) {
	tracks, err := c.api.GetTrackInfo(options)
	if err != nil {
		return nil, fmt.Errorf("failed to get track info: %w", err)
	}

	return tracks, nil
}

// getV2 performs an authenticated GET against the SoundCloud v2 API and decodes
// the JSON body into v.
func (c *Client) getV2(path string, v any) error {
	return c.getV2URL(path, v)
}

// getV2URL follows a same-origin v2 URL. SoundCloud pagination returns an
// absolute next_href, which must not be allowed to redirect session credentials.
func (c *Client) getV2URL(path string, v any) error {
	requestURL, err := c.v2RequestURL(path)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Get(requestURL.String())
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("api-v2 %s: HTTP %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// v2RequestURL resolves an api-v2 path or cursor and adds the web client's
// public identity when available. Cursor URLs stay on SoundCloud's API origin.
func (c *Client) v2RequestURL(path string) (*url.URL, error) {
	baseURL := c.apiV2BaseURL
	if baseURL == "" {
		baseURL = apiV2
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse api-v2 base URL: %w", err)
	}
	reference, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("parse api-v2 URL %q: %w", path, err)
	}
	requestURL := base.ResolveReference(reference)
	if requestURL.Scheme != base.Scheme || requestURL.Host != base.Host {
		return nil, fmt.Errorf("api-v2 URL %q is outside configured host", path)
	}
	if clientID := c.soundCloudClientID(); clientID != "" && !requestURL.Query().Has("client_id") {
		query := requestURL.Query()
		query.Set("client_id", clientID)
		requestURL.RawQuery = query.Encode()
	}
	return requestURL, nil
}

// TrackFavorited checks the browser-compatible membership collection because
// the public single-track endpoint rejects recovered browser OAuth sessions.
func (c *Client) TrackFavorited(trackID int64) (bool, error) {
	if !c.authed {
		return false, fmt.Errorf("not signed in (no browser session found)")
	}
	if favorited, known := c.cachedFavorite(trackID); known {
		return favorited, nil
	}

	ids, err := c.fetchFavoriteIDs()
	if err != nil {
		return false, err
	}
	c.replaceFavoriteIDs(ids)
	_, favorited := ids[trackID]
	return favorited, nil
}

// ToggleTrackFavorite reads the server state before changing it so callers can
// safely bind a single toggle key even when local track metadata is incomplete.
func (c *Client) ToggleTrackFavorite(trackID int64) (bool, error) {
	favorited, err := c.TrackFavorited(trackID)
	if err != nil {
		return false, err
	}
	next := !favorited
	if err := c.setTrackFavorite(trackID, next); err != nil {
		return favorited, err
	}
	c.setCachedFavorite(trackID, next)
	return next, nil
}

func (c *Client) setTrackFavorite(trackID int64, favorited bool) error {
	me, err := c.Me()
	if err != nil {
		return err
	}
	if me.ID == 0 {
		return fmt.Errorf("signed-in user response had no ID")
	}

	method := http.MethodPut
	if !favorited {
		method = http.MethodDelete
	}
	path := fmt.Sprintf("/users/%d/track_likes/%d", me.ID, trackID)
	requestURL, err := c.v2RequestURL(path)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, requestURL.String(), nil)
	if err != nil {
		return fmt.Errorf("create favorite request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		bodyText := strings.TrimSpace(string(body))
		if strings.Contains(bodyText, "captcha-delivery.com/captcha") {
			return fmt.Errorf("SoundCloud requires a browser CAPTCHA before changing favorites")
		}
		return fmt.Errorf("api-v2 %s: HTTP %d: %s", path, resp.StatusCode, bodyText)
	}
	return nil
}

func (c *Client) cachedFavorite(trackID int64) (favorited bool, known bool) {
	c.favoriteMu.Lock()
	defer c.favoriteMu.Unlock()
	if !c.favoriteIDsLoaded {
		return false, false
	}
	_, favorited = c.favoriteIDs[trackID]
	return favorited, true
}

func (c *Client) replaceFavoriteIDs(ids map[int64]struct{}) {
	c.favoriteMu.Lock()
	defer c.favoriteMu.Unlock()
	c.favoriteIDs = ids
	c.favoriteIDsLoaded = true
}

func (c *Client) setCachedFavorite(trackID int64, favorited bool) {
	c.favoriteMu.Lock()
	defer c.favoriteMu.Unlock()
	if !c.favoriteIDsLoaded {
		return
	}
	if favorited {
		c.favoriteIDs[trackID] = struct{}{}
		return
	}
	delete(c.favoriteIDs, trackID)
}

// fetchFavoriteIDs follows SoundCloud's capped membership pages and returns a
// complete set for cheap repeated Player-state lookups.
func (c *Client) fetchFavoriteIDs() (map[int64]struct{}, error) {
	type likedTrackIDsPage struct {
		Collection []int64 `json:"collection"`
		NextHref   string  `json:"next_href"`
	}

	ids := map[int64]struct{}{}
	nextHref := "/me/track_likes/ids?limit=200&linked_partitioning=1"
	seenPages := map[string]struct{}{}
	for nextHref != "" {
		if _, seen := seenPages[nextHref]; seen {
			return nil, fmt.Errorf("api-v2 track-like membership pagination repeated %q", nextHref)
		}
		seenPages[nextHref] = struct{}{}

		var page likedTrackIDsPage
		if err := c.getV2URL(nextHref, &page); err != nil {
			return nil, err
		}
		for _, id := range page.Collection {
			ids[id] = struct{}{}
		}
		nextHref = page.NextHref
	}
	return ids, nil
}

// Me represents the authenticated SoundCloud user.
type Me struct {
	ID                    int64  `json:"id"`
	Username              string `json:"username"`
	FullName              string `json:"full_name"`
	FollowersCount        int    `json:"followers_count"`
	PrivatePlaylistsCount int    `json:"private_playlists_count"`
}

// Me returns the signed-in user, or an error if no browser session was found.
func (c *Client) Me() (*Me, error) {
	if !c.authed {
		return nil, fmt.Errorf("not signed in (no browser session found)")
	}
	var m Me
	if err := c.getV2("/me", &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Playlist is a SoundCloud playlist in the user's library.
type Playlist struct {
	ID           int64
	Title        string
	TrackCount   int
	Sharing      string // "public" | "private"
	Owner        string
	PermalinkURL string
	Kind         string // "owned" | "liked" | "system"
}

// IsPrivate reports whether the playlist is private.
func (p Playlist) IsPrivate() bool { return p.Sharing == "private" }

// Library returns the signed-in user's playlists: owned (including private),
// liked, and followed system playlists. It reads /me/library/all, since the
// older /me/playlists endpoint is gone (404).
func (c *Client) Library() ([]Playlist, error) {
	if !c.authed {
		return nil, fmt.Errorf("not signed in (no browser session found)")
	}
	var resp struct {
		Collection []struct {
			Type     string `json:"type"`
			Playlist *struct {
				ID           int64  `json:"id"`
				Title        string `json:"title"`
				Sharing      string `json:"sharing"`
				TrackCount   int    `json:"track_count"`
				PermalinkURL string `json:"permalink_url"`
				User         struct {
					Username string `json:"username"`
				} `json:"user"`
			} `json:"playlist"`
			SystemPlaylist *struct {
				Title        string `json:"title"`
				PermalinkURL string `json:"permalink_url"`
				TrackCount   int    `json:"track_count"`
			} `json:"system_playlist"`
		} `json:"collection"`
	}
	if err := c.getV2("/me/library/all?limit=200&linked_partitioning=1", &resp); err != nil {
		return nil, err
	}

	var out []Playlist
	for _, it := range resp.Collection {
		switch it.Type {
		case "playlist", "playlist-like":
			if it.Playlist == nil {
				continue
			}
			kind := "liked"
			if it.Type == "playlist" {
				kind = "owned"
			}
			out = append(out, Playlist{
				ID:           it.Playlist.ID,
				Title:        it.Playlist.Title,
				TrackCount:   it.Playlist.TrackCount,
				Sharing:      it.Playlist.Sharing,
				Owner:        it.Playlist.User.Username,
				PermalinkURL: it.Playlist.PermalinkURL,
				Kind:         kind,
			})
		case "system-playlist-like":
			if it.SystemPlaylist == nil {
				continue
			}
			out = append(out, Playlist{
				Title:        it.SystemPlaylist.Title,
				TrackCount:   it.SystemPlaylist.TrackCount,
				PermalinkURL: it.SystemPlaylist.PermalinkURL,
				Kind:         "system",
			})
		}
	}
	return out, nil
}

type v2Track struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Duration     int64  `json:"duration"`
	ArtworkURL   string `json:"artwork_url"`
	StreamURL    string `json:"stream_url"`
	PermalinkURL string `json:"permalink_url"`
	SecretToken  string `json:"secret_token"`
	UserFavorite bool   `json:"user_favorite"`
	User         User   `json:"user"`
}

func (t v2Track) toTrack() Track {
	return Track{
		ID:           t.ID,
		Title:        t.Title,
		Description:  t.Description,
		Duration:     t.Duration,
		ArtworkURL:   t.ArtworkURL,
		StreamURL:    t.StreamURL,
		PermalinkURL: t.PermalinkURL,
		SecretToken:  t.SecretToken,
		Favorited:    t.UserFavorite,
		User:         t.User,
	}
}

func applyPlaylistPlaybackContext(tracks []Track, playlistID int64, playlistSecretToken string) {
	if playlistID == 0 || playlistSecretToken == "" {
		return
	}
	for i := range tracks {
		tracks[i].PlaylistID = playlistID
		tracks[i].PlaylistSecretToken = playlistSecretToken
	}
}

func (t v2Track) isShallow() bool {
	return t.ID != 0 && t.Title == "" && t.Duration == 0 && t.PermalinkURL == ""
}

// PlaylistTracks returns tracks for a playlist, hydrating ID-only entries with
// the api-v2 batch track endpoint while preserving the playlist's track order.
func (c *Client) PlaylistTracks(playlistID int64) ([]Track, error) {
	if !c.authed {
		return nil, fmt.Errorf("not signed in (no browser session found)")
	}

	var playlist struct {
		Tracks      []v2Track `json:"tracks"`
		SecretToken string    `json:"secret_token"`
	}
	if err := c.getV2(fmt.Sprintf("/playlists/%d", playlistID), &playlist); err != nil {
		return nil, err
	}

	tracks := make([]Track, len(playlist.Tracks))
	shallowPositions := map[int64][]int{}
	var shallowIDs []int64
	for i, raw := range playlist.Tracks {
		tracks[i] = raw.toTrack()
		if raw.isShallow() {
			if _, ok := shallowPositions[raw.ID]; !ok {
				shallowIDs = append(shallowIDs, raw.ID)
			}
			shallowPositions[raw.ID] = append(shallowPositions[raw.ID], i)
		}
	}
	if len(shallowIDs) == 0 {
		applyPlaylistPlaybackContext(tracks, playlistID, playlist.SecretToken)
		return tracks, nil
	}

	byID := make(map[int64]Track, len(shallowIDs))
	for start := 0; start < len(shallowIDs); start += trackHydrationBatchSize {
		end := start + trackHydrationBatchSize
		if end > len(shallowIDs) {
			end = len(shallowIDs)
		}

		idParts := make([]string, end-start)
		for i, id := range shallowIDs[start:end] {
			idParts[i] = strconv.FormatInt(id, 10)
		}
		path := "/tracks?ids=" + strings.Join(idParts, ",")
		if playlist.SecretToken != "" {
			path += "&playlistId=" + strconv.FormatInt(playlistID, 10)
			path += "&playlistSecretToken=" + url.QueryEscape(playlist.SecretToken)
		}

		var hydrated []v2Track
		if err := c.getV2(path, &hydrated); err != nil {
			return nil, err
		}
		for _, raw := range hydrated {
			byID[raw.ID] = raw.toTrack()
		}
	}

	for id, positions := range shallowPositions {
		track, ok := byID[id]
		if !ok {
			continue
		}
		for _, pos := range positions {
			tracks[pos] = track
		}
	}

	applyPlaylistPlaybackContext(tracks, playlistID, playlist.SecretToken)
	return tracks, nil
}

// FavoriteTracks returns the signed-in user's liked tracks for the Favorites
// tab, using SoundCloud's api-v2 user-scoped track-likes collection.
func (c *Client) FavoriteTracks() ([]Track, error) {
	if !c.authed {
		return nil, fmt.Errorf("not signed in (no browser session found)")
	}

	me, err := c.Me()
	if err != nil {
		return nil, err
	}
	if me.ID == 0 {
		return nil, fmt.Errorf("signed-in user response had no ID")
	}

	type likedTracksPage struct {
		Collection []struct {
			Track *v2Track `json:"track"`
		} `json:"collection"`
		NextHref string `json:"next_href"`
	}

	out := []Track{}
	ids := map[int64]struct{}{}
	nextHref := fmt.Sprintf("/users/%d/track_likes?limit=200&linked_partitioning=1", me.ID)
	seenPages := map[string]struct{}{}
	for nextHref != "" {
		if _, seen := seenPages[nextHref]; seen {
			return nil, fmt.Errorf("api-v2 track-likes pagination repeated %q", nextHref)
		}
		seenPages[nextHref] = struct{}{}

		var page likedTracksPage
		if err := c.getV2URL(nextHref, &page); err != nil {
			return nil, err
		}
		for _, it := range page.Collection {
			if it.Track == nil {
				continue
			}
			track := it.Track.toTrack()
			track.Favorited = true
			out = append(out, track)
			ids[track.ID] = struct{}{}
		}
		nextHref = page.NextHref
	}
	c.replaceFavoriteIDs(ids)
	return out, nil
}
