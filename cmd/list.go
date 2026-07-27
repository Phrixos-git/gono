package cmd

import (
	"Gono/internal/memo"

	"github.com/spf13/cobra"
)

func newListCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List memos",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			memos, err := service.List(cmd.Context())
			if err != nil {
				return err
			}

			for _, memo := range memos {
				cmd.Printf("%s: %s\n", memo.ID, memo.Title)
			}

			return nil
		},
	}
}
