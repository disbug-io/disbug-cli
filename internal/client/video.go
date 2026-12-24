package client

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/disbug-io/disbug-cli/internal/errfmt"
	"github.com/disbug-io/disbug-cli/internal/ref"
)

// Recording is the playback metadata for a recording pin or an older recording report.
type Recording struct {
	CaptureID     string `json:"capture_id"`
	State         string `json:"state"`
	DurationMS    int64  `json:"duration_ms"`
	TrimStartMS   int64  `json:"trim_start_ms"`
	TrimEndMS     int64  `json:"trim_end_ms"`
	PlaybackURL   string `json:"playback_url"`
	PosterURL     string `json:"poster_url"`
	FailureCode   string `json:"failure_code"`
	FailureDetail string `json:"failure_detail,omitempty"`
	CaptureSource string `json:"capture_source,omitempty"`
	SourceURL     string `json:"source_url,omitempty"`
}

// DownloadedVideo is a local playable file and the fresh URL used to retrieve it.
type DownloadedVideo struct {
	Path        string     `json:"path"`
	PlaybackURL string     `json:"playback_url"`
	ExpiresAt   string     `json:"expires_at,omitempty"`
	ContentType string     `json:"content_type"`
	SizeBytes   int64      `json:"size_bytes"`
	PinNumber   int64      `json:"pin_number,omitempty"`
	Recording   *Recording `json:"recording,omitempty"`
}

// The playback transcode can be larger than the server's 250 MiB upload limit.
const maxVideoDownloadBytes int64 = 512 * 1024 * 1024

// DownloadVideo looks up fresh playback evidence using the authenticated scoped API
// and saves the bytes using a separate client with no API credentials.
func (c *Client) DownloadVideo(ctx context.Context, target ref.PinRef, output string) (*DownloadedVideo, error) {
	recording, asset, err := c.videoAsset(ctx, target)
	if err != nil {
		return nil, err
	}
	playbackURL, err := c.resolveVideoURL(asset.URL)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, playbackURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("invalid video playback URL")
	}
	// A fresh client has no authorization transport, cookie jar, or caller headers.
	storage := &http.Client{Timeout: 5 * time.Minute, CheckRedirect: checkVideoRedirect}
	resp, err := storage.Do(req) //nolint:gosec // The scoped API supplies the playback URL and redirects carry no API credentials.
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// The transport error can embed the full signed URL.
		return nil, fmt.Errorf("could not fetch video from storage")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("video storage returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxVideoDownloadBytes {
		return nil, fmt.Errorf("video exceeds the 512 MiB download limit")
	}

	contentType, extension := videoFileType(resp, playbackURL, asset.ContentType)
	if contentType == "" {
		return nil, fmt.Errorf("storage response is not a video")
	}
	destination, size, err := saveVideo(resp.Body, output, extension)
	if err != nil {
		return nil, err
	}

	return &DownloadedVideo{
		Path:        destination,
		PlaybackURL: playbackURL.String(),
		ExpiresAt:   asset.ExpiresAt,
		ContentType: contentType,
		SizeBytes:   size,
		PinNumber:   target.Pin,
		Recording:   recording,
	}, nil
}

func (c *Client) videoAsset(ctx context.Context, target ref.PinRef) (*Recording, *Asset, error) {
	var recording *Recording
	var asset *Asset
	if target.Pin > 0 {
		pin, err := c.GetPinByNumber(ctx, target.Session, target.Pin, []string{"video"})
		if err != nil {
			return nil, nil, err
		}
		recording, asset = pin.Recording, pin.VideoRecording
	} else {
		session, err := c.GetSession(ctx, target.Session)
		if err != nil {
			return nil, nil, err
		}
		recording, asset = session.Recording, &Asset{URL: session.VideoRecording}
		if recording == nil && asset.URL == "" {
			for _, pin := range session.Pins {
				if pin.Recording != nil || pin.VideoRecording != "" {
					return nil, nil, &errfmt.UsageError{Message: "select a video pin with ?pin=<number> on the report URL"}
				}
			}
		}
	}

	if recording != nil {
		if recording.State != "ready" {
			detail := fmt.Sprintf("recording is %s", recording.State)
			if recording.FailureCode != "" {
				detail += " (" + recording.FailureCode + ")"
			}
			return nil, nil, fmt.Errorf("%s", detail)
		}
		if recording.PlaybackURL == "" {
			return nil, nil, fmt.Errorf("ready recording has no playback URL")
		}
		return recording, &Asset{URL: recording.PlaybackURL}, nil
	}

	if asset == nil || asset.URL == "" {
		return nil, nil, errfmt.APIError{
			StatusCode: http.StatusNotFound,
			Code:       "not_found",
			Detail:     "no video found for the selected report or pin",
		}
	}
	return nil, asset, nil
}

func (c *Client) resolveVideoURL(raw string) (*url.URL, error) {
	base, err := url.Parse(c.apiURL + "/")
	if err != nil {
		return nil, fmt.Errorf("invalid API base URL")
	}
	parsed, err := base.Parse(raw)
	if err != nil || !validVideoURL(parsed) {
		return nil, fmt.Errorf("invalid video playback URL")
	}
	if base.Scheme == "https" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("video playback URL uses insecure HTTP")
	}
	return parsed, nil
}

func validVideoURL(u *url.URL) bool {
	return (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil
}

func checkVideoRedirect(req *http.Request, via []*http.Request) error {
	prev := via[len(via)-1].URL
	if len(via) >= 10 || !validVideoURL(req.URL) || (prev.Scheme == "https" && req.URL.Scheme == "http") {
		return http.ErrUseLastResponse
	}
	// The previous URL may contain signed query parameters.
	req.Header.Del("Referer")
	return nil
}

func videoFileType(resp *http.Response, playbackURL *url.URL, assetType string) (contentType, extension string) {
	contentType = responseContentType(resp)
	if contentType == "application/octet-stream" {
		contentType, _, _ = mime.ParseMediaType(assetType)
		if !strings.HasPrefix(contentType, "video/") {
			contentType = videoTypeByPath(resp.Request.URL.Path)
		}
		if !strings.HasPrefix(contentType, "video/") {
			contentType = videoTypeByPath(playbackURL.Path)
		}
	}
	if !strings.HasPrefix(contentType, "video/") {
		return "", ""
	}

	switch contentType {
	case "video/mp4":
		return contentType, ".mp4"
	case "video/webm":
		return contentType, ".webm"
	case "video/quicktime":
		return contentType, ".mov"
	default:
		extensions, _ := mime.ExtensionsByType(contentType)
		if len(extensions) > 0 {
			return contentType, extensions[0]
		}
		return contentType, ".video"
	}
}

func videoTypeByPath(name string) string {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mov":
		return "video/quicktime"
	default:
		contentType, _, _ := mime.ParseMediaType(mime.TypeByExtension(ext))
		return contentType
	}
}

func saveVideo(src io.Reader, output, extension string) (string, int64, error) {
	var file *os.File
	var err error
	if output == "" {
		var cache string
		cache, err = os.UserCacheDir()
		if err != nil {
			return "", 0, fmt.Errorf("find video cache: %w", err)
		}
		dir := filepath.Join(cache, "disbug", "videos")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", 0, fmt.Errorf("create video cache: %w", err)
		}
		file, err = os.CreateTemp(dir, "video-*"+extension)
	} else {
		output, err = filepath.Abs(output)
		if err != nil {
			return "", 0, fmt.Errorf("resolve video destination: %w", err)
		}
		// #nosec G304 -- destination is an explicit CLI argument and must be a new file.
		file, err = os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	}
	if err != nil {
		return "", 0, fmt.Errorf("create video file: %w", err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = file.Close()
			_ = os.Remove(file.Name())
		}
	}()

	size, err := io.Copy(file, io.LimitReader(src, maxVideoDownloadBytes+1))
	if err != nil {
		return "", 0, fmt.Errorf("save video: %w", err)
	}
	if size == 0 || size > maxVideoDownloadBytes {
		return "", 0, fmt.Errorf("video is empty or exceeds the 512 MiB download limit")
	}
	if err := file.Close(); err != nil {
		return "", 0, fmt.Errorf("close video file: %w", err)
	}

	keep = true
	return file.Name(), size, nil
}
