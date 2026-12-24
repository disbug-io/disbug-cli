package mcp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/disbug-io/disbug-cli/internal/client"
)

func TestDownloadVideoReturnsLocalFileAndPlaybackResource(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("HOME", cache)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/teams/acme/projects/2/sessions/5/pins/by-number/7/":
			_, _ = io.WriteString(w, `{"number":7,"recording":{"state":"ready","playback_url":"/media/video.webm?signature=fresh"}}`)
		case "/media/video.webm":
			w.Header().Set("Content-Type", "video/webm")
			_, _ = io.WriteString(w, "MCP video bytes")
		default:
			t.Errorf("unexpected request path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer api.Close()

	srv := newServer(&Deps{Client: client.New(api.URL, "test", "test", nil, nil, nil)})
	res, err := callTool(t, srv, "download_video", map[string]any{
		"target": api.URL + "/acme/projects/2/sessions/5/?pin=7",
	})
	require.NoError(t, err)
	require.False(t, res.IsError, "%s", firstTextContent(t, res))
	require.Len(t, res.Content, 2)
	link, ok := res.Content[1].(*sdkmcp.ResourceLink)
	require.True(t, ok)
	require.Equal(t, api.URL+"/media/video.webm?signature=fresh", link.URI)
	require.Equal(t, "video/webm", link.MIMEType)
	metadata, ok := res.StructuredContent.(map[string]any)
	require.True(t, ok)
	file, ok := metadata["path"].(string)
	require.True(t, ok)
	require.True(t, filepath.IsAbs(file))
	require.Equal(t, ".webm", filepath.Ext(file))
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "MCP video bytes", string(data))
}
