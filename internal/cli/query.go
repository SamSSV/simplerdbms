package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	executor "simplerdbms/internal/sql/executor"
	"simplerdbms/internal/sql/parser"
)

func NewQueryCmd(opts *RootOptions) *cobra.Command {
	var sqlText string
	// var filePath string

	cmd := &cobra.Command{
		Use:   "query",
		Short: "Execute a SQL query",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.DBName == "" {
				return fmt.Errorf("--db is required")
			}

			var input string

			switch {
			// case sqlText != "" && filePath != "":
			// 	return fmt.Errorf("use either --sql or --file, not both")
			case sqlText != "":
				input = sqlText
			// case filePath != "":
			// 	b, err := os.ReadFile(filePath)
			// 	if err != nil {
			// 		return fmt.Errorf("read query file: %w", err)
			// 	}
			// 	input = string(b)
			default:
				return fmt.Errorf("either --sql or --file is required")
			}

			p := parser.NewParser(input)
			stmt, err := p.ParseStatement()
			if err != nil {
				return fmt.Errorf("parse query: %w", err)
			}

			if err := executor.ExecuteStatement(opts.DataDir, opts.DBName, stmt); err != nil {
				return fmt.Errorf("execute query: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&sqlText, "sql", "", "SQL query to execute")
	// cmd.Flags().StringVar(&filePath, "file", "", "Path to SQL file")

	return cmd
}
