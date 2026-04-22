package cli

import (
	"github.com/spf13/cobra"
)

func Execute() error {
	return NewRootCmd().Execute()
}

type RootOptions struct {
	DataDir   string
	DBName    string
	LogLevel  string
	LogFormat string
}

func NewRootCmd() *cobra.Command {
	opts := &RootOptions{}

	cmd := &cobra.Command{
		Use:   "simplerdbms",
		Short: "A simple DBMS",
	}

	cmd.PersistentFlags().StringVar(
		&opts.LogLevel,
		"log-level",
		"info",
		"log level (debug, info, warn, error)",
	)

	cmd.PersistentFlags().StringVar(
		&opts.LogFormat,
		"log-format",
		"text",
		"log format (text or json)",
	)

	cmd.PersistentFlags().StringVar(
		&opts.DataDir,
		"data-dir",
		"/var/lib/simplerdbms",
		"Path to data directory",
	)
	cmd.PersistentFlags().StringVar(&opts.DBName, "db", "", "Database name")

	cmd.AddCommand(NewInitCmd(opts))
	cmd.AddCommand(NewInfoCmd(opts))
	cmd.AddCommand(NewListCmd(opts))
	cmd.AddCommand(NewQueryCmd(opts))
	cmd.AddCommand(NewVersionCmd())
	return cmd
}
