/*
Copyright © 2026 Phrixos
*/
package cmd

import (
	"Gono/internal/memo"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "gono",
	Short:        "CLI memo tool",
	SilenceUsage: true,
}

// rootCmd represents the base command when called without any subcommands
func NewRootCmd(service *memo.Service) *cobra.Command {

	rootCmd.AddCommand(
		newAddCmd(service),
		newListCmd(service),
		newShowCmd(service),
		newDelCmd(service),
		newVerCmd(),
	)

	return rootCmd
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.Gono.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	//rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
