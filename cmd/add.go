package cmd

import (
	"Gono/internal/memo"

	"github.com/spf13/cobra"
)

func newAddCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "add  <Title> <text>",
		Short: "Add a memo",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return service.Add(cmd.Context(), args[0], args[1])
		},
	}
}
