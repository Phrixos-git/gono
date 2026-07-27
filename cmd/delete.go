package cmd

import (
	"fmt"

	"Gono/internal/memo"

	"github.com/spf13/cobra"
)

func newDelCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "del <id>",
		Short: "delete a memo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			err := service.Delete(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			fmt.Println(args[0] + " deleted successfully")
			return nil
		},
	}
}
