package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"simplerdbms/internal/catalog"
	"simplerdbms/internal/storage/meta"
)

func NewInitCmd(opts *RootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize a database",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.DBName == "" {
				return fmt.Errorf("--db is required")
			}

			if err := meta.Init(opts.DataDir, opts.DBName); err != nil {
				return fmt.Errorf("init meta: %w", err)
			}
			if err := catalog.InitIfAbsent(opts.DataDir, opts.DBName); err != nil {
				return fmt.Errorf("init catalog: %w", err)
			}

			return nil
		},
	}
}
