package table

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"simplerdbms/internal/storage"
	"simplerdbms/internal/storage/table/heap"
)

func (t *Table) InsertRow(values map[string]any) (heap.RID, error) {
	if t == nil || t.heap == nil {
		return heap.RID{}, ErrTableNotOpen
	}

	var buf bytes.Buffer

	for _, col := range t.desc.Schema.Columns {
		val, ok := values[col.Name]
		if !ok {
			return heap.RID{}, fmt.Errorf("%w: missing value for column %q", ErrInvalidRow, col.Name)
		}

		if err := encodeValue(&buf, col.Type, val); err != nil {
			return heap.RID{}, fmt.Errorf("%w: column %q: %v", ErrInvalidRow, col.Name, err)
		}
	}

	return t.heap.Insert(buf.Bytes())
}

func encodeValue(buf *bytes.Buffer, typ storage.ColumnType, val any) error {
	switch typ {
	case storage.INT:
		i, ok := val.(int64)
		if !ok {
			return fmt.Errorf("expected int64, got %T", val)
		}

		return binary.Write(buf, binary.LittleEndian, i)

	case storage.BOOL:
		b, ok := val.(bool)
		if !ok {
			return fmt.Errorf("expected bool, got %T", val)
		}

		if b {
			return buf.WriteByte(1)
		}
		return buf.WriteByte(0)

	case storage.TEXT:
		t, ok := val.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", val)
		}

		if len(t) > int(^uint32(0)) {
			return fmt.Errorf("text too large")
		}

		if err := binary.Write(buf, binary.LittleEndian, uint32(len(t))); err != nil {
			return err
		}

		_, err := buf.WriteString(t)
		return err

	default:
		return fmt.Errorf("unsupported column type %q", typ)
	}
}

func (t *Table) GetRow(rid heap.RID) (map[string]any, error) {
	if t == nil || t.heap == nil {
		return nil, ErrTableNotOpen
	}

	raw, err := t.heap.Get(rid)
	if err != nil {
		return nil, err
	}

	return decodeRow(raw, t.desc.Schema.Columns)
}

func decodeRow(raw []byte, columns []storage.ColumnSchema) (map[string]any, error) {
	out := make(map[string]any, len(columns))

	offset := 0

	for _, col := range columns {
		val, n, err := decodeValue(raw[offset:], col.Type)
		if err != nil {
			return nil, fmt.Errorf("%w: column %q: %v", ErrInvalidRow, col.Name, err)
		}

		out[col.Name] = val
		offset += n
	}

	if offset != len(raw) {
		return nil, fmt.Errorf("%w: trailing bytes: got %d extra", ErrInvalidRow, len(raw)-offset)
	}

	return out, nil
}

func decodeValue(raw []byte, typ storage.ColumnType) (any, int, error) {
	switch typ {
	case storage.INT:
		if len(raw) < 8 {
			return nil, 0, fmt.Errorf("not enough bytes for INT")
		}

		n := int64(binary.LittleEndian.Uint64(raw[0:8]))
		return n, 8, nil

	case storage.BOOL:
		if len(raw) < 1 {
			return nil, 0, fmt.Errorf("not enough bytes for BOOL")
		}

		switch raw[0] {
		case 0:
			return false, 1, nil
		case 1:
			return true, 1, nil
		default:
			return nil, 0, fmt.Errorf("invalid BOOL byte %d", raw[0])
		}

	case storage.TEXT:
		if len(raw) < 4 {
			return nil, 0, fmt.Errorf("not enough bytes for TEXT length")
		}

		size := binary.LittleEndian.Uint32(raw[0:4])

		if uint64(size) > uint64(len(raw)-4) {
			return nil, 0, fmt.Errorf("TEXT length %d exceeds remaining bytes %d", size, len(raw)-4)
		}

		start := 4
		end := start + int(size)

		return string(raw[start:end]), end, nil

	default:
		return nil, 0, fmt.Errorf("unsupported column type %q", typ)
	}
}

func (t *Table) ScanRows() ([]map[string]any, error) {
	if t == nil || t.heap == nil {
		return nil, ErrTableNotOpen
	}

	records, err := t.heap.Scan()
	if err != nil {
		return nil, err
	}

	rows := make([]map[string]any, 0, len(records))

	for _, rec := range records {
		row, err := decodeRow(rec.Data, t.desc.Schema.Columns)
		if err != nil {
			return nil, err
		}

		rows = append(rows, row)
	}

	return rows, nil
}
