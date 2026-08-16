package cmd

import (
	"Gono/internal/memo"
	"Gono/internal/tui"

	"github.com/spf13/cobra"
)

func newListCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "list <mode>",
		Short: "List memos.By default, it is displayed in TUI (User Interface).",
		Long:  "List memos in the memo store.\nAdding `CLI` as an argument will display the output in `CLI` instead of `TUI`.\nOmitting the argument will display the output in TUI.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			memos, err := service.List(cmd.Context())
			if err != nil {
				return err
			}
			if len(args) == 0 {
				tui.ListMemoShow(memos)
			} else {
				for _, memo := range memos {
					cmd.Printf("%s: %s\n", memo.ID, memo.Title)
				}
			}
			return nil
		},
	}
}
