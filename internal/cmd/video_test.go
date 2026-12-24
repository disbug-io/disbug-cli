package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/disbug-io/disbug-cli/internal/client"
)

func TestVideoDownloadCommandWritesPlaybackAndMetadata(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media/playback.mp4" {
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = io.WriteString(w, "video bytes")
			return
		}
		if r.URL.Path != "/api/teams/abb/projects/2/sessions/5/pins/by-number/2/" {
			t.Errorf("unexpected request path %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"number":2,"recording":{"capture_id":"video-id","state":"ready","playback_url":"/media/playback.mp4"}}`)
	}))
	defer api.Close()
	setupClient(t, api)
	dest := filepath.Join(t.TempDir(), "saved.mp4")
	args := []string{"video", "download", testPinReportURL, "--output", dest}

	stdout, stderr, err := executeAttachment(t, args...)
	require.NoError(t, err, stderr)
	var video client.DownloadedVideo
	require.NoError(t, json.Unmarshal([]byte(stdout), &video))
	require.Equal(t, dest, video.Path)
	require.Equal(t, "video-id", video.Recording.CaptureID)
	require.Equal(t, "video/mp4", video.ContentType)
	data, err := os.ReadFile(dest)
	require.NoError(t, err)
	require.Equal(t, "video bytes", string(data))

	_, _, err = executeAttachment(t, args...)
	require.ErrorIs(t, err, os.ErrExist)
}

func TestSessionsIncludePinsPreservesSummaryAndVideo(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("include") != "pins" {
			t.Errorf("include query = %s", r.URL.RawQuery)
		}
		_, _ = fmt.Fprint(w, `{"count":1,"results":[{"pins":[{"number":1,"feedback":"first"},
			{"number":2,"recording":{"capture_id":"video-id","state":"ready","duration_ms":500}}]}]}`)
	}))
	defer api.Close()
	setupClient(t, api)

	stdout, stderr, err := executeSessions(t, "sessions", "--include-pins")
	require.NoError(t, err, stderr)
	var list client.ListSessionsResponse
	require.NoError(t, json.Unmarshal([]byte(stdout), &list))
	require.Len(t, list.Results, 1)
	require.Equal(t, 2, list.Results[0].PinCount)
	require.Equal(t, "first", list.Results[0].FirstPinFeedback)
	require.Equal(t, "video-id", list.Results[0].Pins[1].Recording.CaptureID)
}
