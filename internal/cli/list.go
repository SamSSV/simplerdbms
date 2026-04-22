package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"simplerdbms/internal/platform/logging"
	"simplerdbms/internal/platform/workdir"
)

func NewListCmd(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List",
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logging.NewLogger()
			dataDir, err := resolveDataDir(opts.DataDir)
			if err != nil {
				return err
			}

			dbs, err := workdir.ListDatabases(dataDir)
			if err != nil {
				return fmt.Errorf("list dbs failed: %w", err)
			}

			log.Info(fmt.Sprintf("databases available under data dir: %s", dataDir))
			log.Info(fmt.Sprintf("databases: %v", dbs))
			return nil
		},
	}
	return cmd
}
