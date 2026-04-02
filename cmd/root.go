package cmd

import (
	"github.com/spf13/cobra"

	"simplerdbms/internal/platform/logging"
)

var logLevel string
var logFormat string

var rootCmd = &cobra.Command{
	Use: "simplerdbms",

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		l, err := logging.ParseLevel(logLevel)
		if err != nil {
			return err
		}

		logging.Init(l, logFormat)
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(
		&logLevel,
		"log-level",
		"info",
		"log level (debug, info, warn, error)",
	)

	rootCmd.PersistentFlags().StringVar(
		&logFormat,
		"log-format",
		"text",
		"log format (text or json)",
	)
}
