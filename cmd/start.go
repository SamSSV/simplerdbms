package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"simplerdbms/internal/platform/datadir"
	"simplerdbms/internal/platform/logging"
	"simplerdbms/internal/storage/meta"
)

var startDataDir string

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start DBMS",
	RunE: func(cmd *cobra.Command, args []string) error {
		dataDir := datadir.Resolve(startDataDir)

		m, err := meta.Load(dataDir)
		if err != nil {
			return fmt.Errorf("start failed: %w", err)
		}
		log := logging.NewLogger()

		log.Info("metadata loaded")
		log.Info(fmt.Sprintf("data_dir: %s", dataDir))
		log.Info(fmt.Sprintf("dbms: %s", m.DBMS))
		log.Info(fmt.Sprintf("format_version: %d", m.FormatVersion))
		// todo(): app bootstrap

		return nil
	},
}

func init() {
	startCmd.Flags().StringVar(&startDataDir, "data-dir", "", "Path to data directory")
	rootCmd.AddCommand(startCmd)
}
