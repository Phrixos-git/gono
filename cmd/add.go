package cmd

import (
	"errors"
	"fmt"

	"Gono/internal/memo"
	"Gono/internal/tui"

	"github.com/spf13/cobra"
)

func newAddCmd(service *memo.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "add  <Title> <Body>",
		Short: "Add a memo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := tui.InputMemoBody()
			if err != nil {
				if errors.Is(err, tui.ErrCanceled) {
					fmt.Fprintln(cmd.OutOrStdout(), "メモの追加をキャンセルしました")
					return nil
				}
				return fmt.Errorf("メモ本文の入力に失敗しました: %w", err)
			}
			return service.Add(cmd.Context(), args[0], body)
		},
	}
}
