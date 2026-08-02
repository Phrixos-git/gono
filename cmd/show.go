package cmd

import (
	"Gono/internal/memo"

	"github.com/spf13/cobra"
)

func newShowCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show a memo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			memo, err := service.Show(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			cmd.Println("memo Title: ", memo.Title)
			cmd.Println("memo UpdatedAt: ", memo.UpdatedAt)
			cmd.Println("--------------------------------------------------------------------------------")
			cmd.Println(memo.Content)
			return nil
		},
	}
}
