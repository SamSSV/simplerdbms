package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"simplerdbms/internal/catalog"
	"simplerdbms/internal/platform/logging"
	"simplerdbms/internal/storage/meta"
	"simplerdbms/internal/storage/table"
)

func NewInfoCmd(opts *RootOptions) *cobra.Command {
	var tableName string
	var listTables bool

	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show database or table info",
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logging.NewLogger()
			if opts.DBName == "" {
				return fmt.Errorf("--db is required")
			}

			switch {
			case tableName != "":
				t, err := table.DescribeTable(opts.DataDir, opts.DBName, tableName)
				if err != nil {
					return err
				}
				log.Info("table info",
					"table_name", t.Name,
					"table_id", t.ID,
					"table_storage_track", t.StorageTrack,
				)
				for _, c := range t.Columns {
					log.Info("column info",
						"column_name", c.Name,
						"column_type", c.Type,
						"column_is_nullable", c.Nullable,
						"column_ordinal", c.Ordinal,
					)
				}
				return nil

			case listTables:
				tables, err := table.ListTables(opts.DataDir, opts.DBName)
				if err != nil {
					return err
				}
				for _, t := range tables {
					log.Info("table info",
						"table_name", t.Name,
						"table_id", t.ID,
						"table_columns", t.ColumnsCount,
						"table_storage_track", t.StorageTrack,
					)
				}
				return nil

			default:
				dataDir, err := resolveDataDir(opts.DataDir)
				if err != nil {
					return err
				}
				metaFile := meta.MetaFilePath(dataDir, opts.DBName)

				m, err := meta.Fetch(metaFile)
				if err != nil {
					log.Error("failed to fetch metadata")
					return err
				}

				c, err := catalog.Fetch(catalog.FilePath(opts.DataDir, opts.DBName))
				if err != nil {
					return err
				}
				log.Info("database info",
					"engine", m.Engine,
					"format", m.Format,
					"format_version", m.FormatVersion,
					"database_name", m.Name,
					"tables", len(c.Tables),
				)
				return nil
			}
		},
	}

	cmd.Flags().StringVar(&tableName, "table", "", "Describe a specific table")
	cmd.Flags().BoolVar(&listTables, "tables", false, "List tables")

	return cmd
}
