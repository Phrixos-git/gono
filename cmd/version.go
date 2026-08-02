package cmd

import (
	"github.com/spf13/cobra"
)

const version = "1.0.0"

const asciiArt = `
   ______
  / ____/___  ____  ____
 / / __/ __ \/ __ \/ __ \
/ /_/ / /_/ / / / / /_/ /
\____/\____/_/ /_/\____/

    Gono - CLI Memo Tool
    Version: %s
`

func newVerCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// %s の部分にバージョンを埋め込んで出力
			cmd.Printf(asciiArt+"\n", version)
			return nil
		},
	}
}
