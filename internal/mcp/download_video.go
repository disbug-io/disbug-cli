package mcp

import (
	"context"
	"path/filepath"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/disbug-io/disbug-cli/internal/errfmt"
	"github.com/disbug-io/disbug-cli/internal/ref"
)

// DownloadVideoInput identifies a report or pin with video evidence.
type DownloadVideoInput struct {
	Target string `json:"target" jsonschema:"Disbug report URL; include ?pin=<number> for a recording or video pin"`
}

func registerDownloadVideo(srv *sdkmcp.Server, deps *Deps) {
	sdkmcp.AddTool[DownloadVideoInput, Result](srv, &sdkmcp.Tool{
		Name:        "download_video",
		Description: "Download a playable Disbug recording or legacy video. Returns a local file path on the MCP host and a fresh playback link; select the numbered pin for a recording pin.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in DownloadVideoInput) (*sdkmcp.CallToolResult, Result, error) {
		if err := requireCloud(deps); err != nil {
			return nil, nil, toolErr(err)
		}
		target, err := ref.ParseReport(in.Target)
		if err != nil {
			return nil, nil, toolErr(errfmt.UsageError{Message: err.Error()})
		}
		video, err := deps.Client.DownloadVideo(ctx, target, "")
		if err != nil {
			return nil, nil, toolErr(err)
		}
		result := resultFrom(video)
		content := jsonResult(result)
		content.Content = append(content.Content, &sdkmcp.ResourceLink{
			URI:      video.PlaybackURL,
			Name:     filepath.Base(video.Path),
			Title:    "Disbug video playback",
			MIMEType: video.ContentType,
			Size:     &video.SizeBytes,
		})
		return content, result, nil
	})
}
