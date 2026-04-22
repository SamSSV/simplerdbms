package storage

type ColumnType string

const (
	INT  ColumnType = "int"
	BOOL ColumnType = "bool"
	TEXT ColumnType = "text"
)

type TableSchema struct {
	PhysicalStorage PhysicalInfo   `json:"physical_storage"`
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	StorageTrack    string         `json:"storage_track"`
	Columns         []ColumnSchema `json:"columns"`
}

type ColumnSchema struct {
	Name     string     `json:"name"`
	Type     ColumnType `json:"type"`
	Ordinal  int        `json:"ordinal"`
	Nullable bool       `json:"nullable"`
}

type PhysicalInfo struct {
	BasePath     string `json:"base_path"`
	HeapFile     string `json:"heap_file,omitempty"`
	FreeSpaceMap string `json:"free_space_map,omitempty"`
}
