package table

import (
	"fmt"

	"simplerdbms/internal/storage/table/heap"
)

type Table struct {
	desc Descriptor
	heap *heap.HeapFile
}

func Open(dataDir, dbName, tableName string) (*Table, error) {
	desc, err := OpenTable(dataDir, dbName, tableName)
	if err != nil {
		return nil, err
	}

	hf, err := heap.Open(desc.HeapFilePath)
	if err != nil {
		return nil, fmt.Errorf("open heap file: %w", err)
	}

	return &Table{
		desc: desc,
		heap: hf,
	}, nil
}

func (t *Table) Close() error {
	if t == nil || t.heap == nil {
		return nil
	}

	return t.heap.Close()
}

func (t *Table) Descriptor() Descriptor {
	return t.desc
}

func (t *Table) InsertRaw(rec []byte) (heap.RID, error) {
	if t == nil || t.heap == nil {
		return heap.RID{}, ErrTableNotOpen
	}

	return t.heap.Insert(rec)
}

func (t *Table) GetRaw(rid heap.RID) ([]byte, error) {
	if t == nil || t.heap == nil {
		return nil, ErrTableNotOpen
	}

	return t.heap.Get(rid)
}
