// internal/storage/table/heap/page_test.go
package heap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func binaryPageID(buf []byte) uint32 {
	return binary.LittleEndian.Uint32(buf[0:4])
}

func TestNewPageInitializesHeader(t *testing.T) {
	pageID := uint32(42)

	p := NewPage(pageID)

	if got := binaryPageID(p.buf); got != pageID {
		t.Fatalf("pageID = %d, want %d", got, pageID)
	}

	if got := getSlotCount(p.buf); got != 0 {
		t.Fatalf("slotCount = %d, want 0", got)
	}

	if got := getFreeStart(p.buf); got != PageHeaderSize {
		t.Fatalf("freeStart = %d, want %d", got, PageHeaderSize)
	}

	if got := getFreeEnd(p.buf); got != PageSize {
		t.Fatalf("freeEnd = %d, want %d", got, PageSize)
	}
}

func TestInsertRecordStoresRecord(t *testing.T) {
	p := NewPage(1)
	rec := []byte("hello")

	slotID, err := p.InsertRecord(rec)
	if err != nil {
		t.Fatalf("InsertRecord() error = %v", err)
	}

	if slotID != 0 {
		t.Fatalf("slotID = %d, want 0", slotID)
	}

	got, err := p.GetRecord(slotID)
	if err != nil {
		t.Fatalf("GetRecord() error = %v", err)
	}

	if !bytes.Equal(got, rec) {
		t.Fatalf("record = %q, want %q", got, rec)
	}
}

func TestInsertRecordMultipleRecords(t *testing.T) {
	p := NewPage(1)

	records := [][]byte{
		[]byte("first"),
		[]byte("second"),
		[]byte("third"),
	}

	for i, rec := range records {
		slotID, err := p.InsertRecord(rec)
		if err != nil {
			t.Fatalf("InsertRecord(%d) error = %v", i, err)
		}

		if slotID != uint16(i) {
			t.Fatalf("slotID = %d, want %d", slotID, i)
		}
	}

	for i, want := range records {
		got, err := p.GetRecord(uint16(i))
		if err != nil {
			t.Fatalf("GetRecord(%d) error = %v", i, err)
		}

		if !bytes.Equal(got, want) {
			t.Fatalf("GetRecord(%d) = %q, want %q", i, got, want)
		}
	}
}

func TestInsertRecordRejectsEmptyRecord(t *testing.T) {
	p := NewPage(1)

	_, err := p.InsertRecord(nil)
	if !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("InsertRecord(nil) error = %v, want %v", err, ErrInvalidRecord)
	}

	_, err = p.InsertRecord([]byte{})
	if !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("InsertRecord(empty) error = %v, want %v", err, ErrInvalidRecord)
	}
}

func TestInsertRecordNoSpace(t *testing.T) {
	p := NewPage(1)

	rec := bytes.Repeat([]byte{'x'}, PageSize)

	_, err := p.InsertRecord(rec)
	if !errors.Is(err, ErrNoSpace) {
		t.Fatalf("InsertRecord() error = %v, want %v", err, ErrNoSpace)
	}
}

func TestInsertRecordUpdatesFreeSpace(t *testing.T) {
	p := NewPage(1)

	before, err := p.FreeSpace()
	if err != nil {
		t.Fatalf("FreeSpace() before error = %v", err)
	}

	rec := []byte("hello")

	_, err = p.InsertRecord(rec)
	if err != nil {
		t.Fatalf("InsertRecord() error = %v", err)
	}

	after, err := p.FreeSpace()
	if err != nil {
		t.Fatalf("FreeSpace() after error = %v", err)
	}

	want := before - SlotSize - len(rec)
	if after != want {
		t.Fatalf("FreeSpace() = %d, want %d", after, want)
	}
}

func TestGetRecordInvalidSlotID(t *testing.T) {
	p := NewPage(1)

	_, err := p.GetRecord(0)
	if !errors.Is(err, ErrInvalidSlotID) {
		t.Fatalf("GetRecord() error = %v, want %v", err, ErrInvalidSlotID)
	}
}

func TestGetRecordReturnsCopy(t *testing.T) {
	p := NewPage(1)
	rec := []byte("immutable")

	slotID, err := p.InsertRecord(rec)
	if err != nil {
		t.Fatalf("InsertRecord() error = %v", err)
	}

	got, err := p.GetRecord(slotID)
	if err != nil {
		t.Fatalf("GetRecord() error = %v", err)
	}

	got[0] = 'X'

	gotAgain, err := p.GetRecord(slotID)
	if err != nil {
		t.Fatalf("GetRecord() second error = %v", err)
	}

	if bytes.Equal(gotAgain, got) {
		t.Fatalf("GetRecord() returned mutable backing buffer")
	}

	if !bytes.Equal(gotAgain, rec) {
		t.Fatalf("GetRecord() = %q, want %q", gotAgain, rec)
	}
}

func TestFreeSpaceOnNewPage(t *testing.T) {
	p := NewPage(1)

	got, err := p.FreeSpace()
	if err != nil {
		t.Fatalf("FreeSpace() error = %v", err)
	}

	want := PageSize - PageHeaderSize
	if got != want {
		t.Fatalf("FreeSpace() = %d, want %d", got, want)
	}
}

func TestFreeSpaceDetectsCorruptPage(t *testing.T) {
	p := NewPage(1)

	setFreeStart(p.buf, 100)
	setFreeEnd(p.buf, 50)

	_, err := p.FreeSpace()
	if !errors.Is(err, ErrPageNoFreeSpace) {
		t.Fatalf("FreeSpace() error = %v, want %v", err, ErrPageNoFreeSpace)
	}
}

func TestInsertRecordDetectsCorruptPage(t *testing.T) {
	p := NewPage(1)

	setFreeStart(p.buf, 100)
	setFreeEnd(p.buf, 50)

	_, err := p.InsertRecord([]byte("record"))
	if !errors.Is(err, ErrCorruptPage) {
		t.Fatalf("InsertRecord() error = %v, want %v", err, ErrCorruptPage)
	}
}

func TestGetRecordDetectsCorruptSlotBounds(t *testing.T) {
	p := NewPage(1)

	setSlotCount(p.buf, 1)
	writeSlot(p.buf, 0, Slot{
		Offset: uint16(PageSize + 1),
		Length: 10,
		Flags:  0,
	})

	_, err := p.GetRecord(0)
	if !errors.Is(err, ErrPageCorrupt) {
		t.Fatalf("GetRecord() error = %v, want %v", err, ErrPageCorrupt)
	}
}

func TestGetRecordDeletedSlot(t *testing.T) {
	p := NewPage(1)

	setSlotCount(p.buf, 1)
	writeSlot(p.buf, 0, Slot{
		Offset: uint16(PageHeaderSize),
		Length: 5,
		Flags:  1,
	})

	_, err := p.GetRecord(0)
	if !errors.Is(err, ErrDeletedRecord) {
		t.Fatalf("GetRecord() error = %v, want %v", err, ErrDeletedRecord)
	}
}
