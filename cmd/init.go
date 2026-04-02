package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"simplerdbms/internal/platform/datadir"
	"simplerdbms/internal/platform/logging"
	"simplerdbms/internal/storage/meta"
)

var initDataDir string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize data directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		dataDir := datadir.Resolve(initDataDir)

		if err := meta.Init(dataDir); err != nil {
			return fmt.Errorf("init failed: %w", err)
		}
		log := logging.NewLogger()
		log.Info("initialized", "dataDir", dataDir)
		log.Info("metadata", "path", meta.Path(dataDir))
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initDataDir, "data-dir", "", "Path to data directory")
	rootCmd.AddCommand(initCmd)
}
