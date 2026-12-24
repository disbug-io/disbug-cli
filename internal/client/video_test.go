package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/disbug-io/disbug-cli/internal/ref"
)

const videoSessionPath = "/api/teams/acme/projects/2/sessions/5/"

func TestDownloadVideoUsesFreshScopedURLWithoutForwardingCredentials(t *testing.T) {
	media := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Referer() != "" {
			t.Error("media request received credentials or a referrer")
		}
		if r.URL.RawQuery != "signature=redirected" {
			t.Error("media request lost its signed query")
		}
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = io.WriteString(w, "recording pin bytes")
	}))
	defer media.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.URL.RawQuery != "signature=fresh" {
			t.Error("storage redirect received API credentials or lost the signature")
		}
		http.SetCookie(w, &http.Cookie{Name: "media-secret", Value: "test", Path: "/"})
		http.Redirect(w, r, media.URL+"/playback.mp4?signature=redirected", http.StatusFound)
	}))
	defer redirect.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer api-secret" ||
			r.URL.Path != videoSessionPath+"pins/by-number/2/" ||
			r.URL.Query().Get("fields") != "video_recording" {
			t.Errorf("unexpected scoped video lookup: %s", r.URL)
		}
		_, _ = fmt.Fprintf(w, `{"number":2,"recording":{"capture_id":"capture","state":"ready",
			"duration_ms":700,"trim_start_ms":100,"trim_end_ms":800,"poster_url":"https://poster.test/p.png",
			"failure_code":"","playback_url":%q}}`, redirect.URL+"/signed?signature=fresh")
	}))
	defer api.Close()

	c := New(api.URL, "api-secret", "test", nil, nil, nil)
	target, err := ref.ParseReport(api.URL + "/acme/projects/2/sessions/5/?pin=2")
	require.NoError(t, err)
	output := filepath.Join(t.TempDir(), "pin.mp4")
	got, err := c.DownloadVideo(t.Context(), target, output)
	require.NoError(t, err)
	require.Equal(t, output, got.Path)
	require.Equal(t, int64(2), got.PinNumber)
	require.Equal(t, "video/mp4", got.ContentType)
	require.Equal(t, int64(700), got.Recording.DurationMS)
	require.Equal(t, int64(100), got.Recording.TrimStartMS)
	require.Equal(t, int64(800), got.Recording.TrimEndMS)
	require.Equal(t, "https://poster.test/p.png", got.Recording.PosterURL)
	require.Equal(t, redirect.URL+"/signed?signature=fresh", got.PlaybackURL)
	data, err := os.ReadFile(output)
	require.NoError(t, err)
	require.Equal(t, "recording pin bytes", string(data))
	require.EqualValues(t, len(data), got.SizeBytes)
}

func TestDownloadVideoLegacyAndUnavailable(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		response string
		wantErr  string
	}{
		{"scoped legacy pin", "?pin=3", `{"video_recording":{"url":"/media/legacy.webm","content_type":"video/webm","expires_at":"soon"}}`, ""},
		{"legacy report file", "", `{"video_recording":"/media/legacy.webm"}`, ""},
		{"legacy report recording", "", `{"recording":{"state":"ready","playback_url":"/media/legacy.webm"}}`, ""},
		{"pin selection required", "", `{"pins":[{"number":3,"recording":{"state":"ready"}}]}`, "select a video pin"},
		{"processing", "?pin=3", `{"recording":{"state":"processing"}}`, "recording is processing"},
		{"failed", "?pin=3", `{"recording":{"state":"failed","failure_code":"invalid_media"}}`, "recording is failed (invalid_media)"},
		{"no playback", "?pin=3", `{"recording":{"state":"ready"}}`, "ready recording has no playback URL"},
		{"ordinary pin", "?pin=3", `{"number":3,"recording":null,"video_recording":null}`, "no video found"},
		{"embedded credentials", "?pin=3", `{"recording":{"state":"ready","playback_url":"https://user:secret@storage.test/file.mp4"}}`, "invalid video playback URL"},
		{"invalid transport", "?pin=3", `{"recording":{"state":"ready","playback_url":"file:///tmp/video.mp4"}}`, "invalid video playback URL"},
		{"html instead of video", "?pin=3", `{"video_recording":{"url":"/media/error.mp4"}}`, "storage response is not a video"},
		{"truncated download", "?pin=3", `{"video_recording":{"url":"/media/truncated.webm"}}`, "unexpected EOF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/media/") {
					if r.Header.Get("Authorization") != "" {
						t.Error("same-origin storage received API credentials")
					}
					w.Header().Set("Content-Type", "application/octet-stream")
					if r.URL.Path == "/media/error.mp4" {
						w.Header().Set("Content-Type", "text/html")
					}
					if r.URL.Path == "/media/truncated.webm" {
						w.Header().Set("Content-Length", "100")
					}
					_, _ = io.WriteString(w, "legacy bytes")
					return
				}
				wantPath := videoSessionPath
				if tt.target != "" {
					wantPath += "pins/by-number/3/"
				}
				if r.URL.Path != wantPath {
					t.Errorf("API path = %s, want %s", r.URL.Path, wantPath)
				}
				_, _ = io.WriteString(w, tt.response)
			}))
			defer api.Close()

			c := New(api.URL, "api-secret", "test", nil, nil, nil)
			target, err := ref.ParseReport(api.URL + "/acme/projects/2/sessions/5/" + tt.target)
			require.NoError(t, err)
			dest := filepath.Join(t.TempDir(), "saved.webm")
			video, err := c.DownloadVideo(t.Context(), target, dest)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				require.NoFileExists(t, dest)
				return
			}

			require.NoError(t, err)
			require.Equal(t, "video/webm", video.ContentType)
			if tt.name == "scoped legacy pin" {
				require.Equal(t, "soon", video.ExpiresAt)
			}
			bytes, err := os.ReadFile(dest)
			require.NoError(t, err)
			require.Equal(t, "legacy bytes", string(bytes))
		})
	}
}

func TestVideoAPIRejectsCrossOriginRedirect(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("scoped API request followed a cross-origin redirect")
		w.WriteHeader(http.StatusOK)
	}))
	defer storage.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, storage.URL+"/recording", http.StatusFound)
	}))
	defer api.Close()

	target, err := ref.ParseReport(api.URL + "/acme/projects/2/sessions/5/?pin=2")
	require.NoError(t, err)
	_, err = New(api.URL, "api-secret", "test", nil, nil, nil).DownloadVideo(t.Context(), target, "")
	require.Error(t, err)
}

func TestRecordingMetadataInPinReadsAndLegacySession(t *testing.T) {
	const recording = `{"capture_id":"id-2","state":"ready","duration_ms":700,"trim_start_ms":100,
		"trim_end_ms":800,"playback_url":"https://media.test/video.mp4","poster_url":"https://media.test/poster.png","failure_code":""}`
	var session SessionDetail
	require.NoError(t, json.Unmarshal([]byte(`{"video_recording":"/media/session.webm","pins":[{"number":1},
		{"number":2,"recording":`+recording+`},{"number":3,"video_recording":"/media/pin.webm"}]}`), &session))
	require.Nil(t, session.Pins[0].Recording)
	require.Equal(t, "id-2", session.Pins[1].Recording.CaptureID)
	require.Equal(t, "/media/pin.webm", session.Pins[2].VideoRecording)
	require.Equal(t, "/media/session.webm", session.VideoRecording)

	var pin PinFull
	require.NoError(t, json.Unmarshal([]byte(`{"recording":`+recording+`,"video_recording":{"url":"https://media.test/legacy.webm"}}`), &pin))
	resolved, err := new(Client).ResolveReplay(t.Context(), &pin, 5, 2)
	require.NoError(t, err)
	require.Equal(t, session.Pins[1].Recording, resolved.Recording)
	require.Equal(t, "https://media.test/legacy.webm", resolved.VideoRecording.URL)
}
