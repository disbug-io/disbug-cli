package cmd

import (
	"context"

	"github.com/disbug-io/disbug-cli/internal/errfmt"
	"github.com/disbug-io/disbug-cli/internal/outfmt"
	"github.com/disbug-io/disbug-cli/internal/ref"
)

// VideoCmd groups cloud video operations.
type VideoCmd struct {
	Download VideoDownloadCmd `cmd:"" help:"Download a playable recording or legacy video."`
}

// VideoDownloadCmd saves video evidence and prints its location and metadata.
type VideoDownloadCmd struct {
	Ref    string `arg:"" name:"url" help:"Disbug report URL; include ?pin=<number> for a recording or video pin."`
	Output string `short:"o" help:"Path to a new file; defaults to a file in the Disbug video cache."`
}

// Run retrieves a video for the selected report or pin.
func (c *VideoDownloadCmd) Run(ctx context.Context, b bindings) error {
	target, err := ref.ParseReport(c.Ref)
	if err != nil {
		return errfmt.UsageError{Message: err.Error()}
	}
	cli, _, err := newAuthenticatedClient(b.Flags)
	if err != nil {
		return err
	}
	video, err := cli.DownloadVideo(ctx, target, c.Output)
	if err != nil {
		return err
	}
	return outfmt.WriteJSON(b.Stdout, video, b.Flags.Pretty)
}
