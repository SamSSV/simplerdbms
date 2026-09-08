package heap

import "encoding/binary"

const (
	PageSize       = 4 * 1024
	PageHeaderSize = 12
	SlotSize       = 6
)

type SlottedPage struct {
	Data []byte // fixed-size page buffer
}

type Page struct {
	buf []byte
}

func InitPage(buf []byte, pageID uint32) {
	binary.LittleEndian.PutUint32(buf[0:4], pageID)
	binary.LittleEndian.PutUint16(buf[4:6], 0)                 // SlotCount
	binary.LittleEndian.PutUint16(buf[6:8], PageHeaderSize)    // FreeStart
	binary.LittleEndian.PutUint16(buf[8:10], uint16(len(buf))) // FreeEnd
	binary.LittleEndian.PutUint16(buf[10:12], 0)               // Reserved
}

func NewPage(pageID uint32) *Page {
	buf := make([]byte, PageSize)
	InitPage(buf, pageID)
	return &Page{buf: buf}
}

func (p *Page) InsertRecord(rec []byte) (uint16, error) {
	if len(rec) == 0 {
		return 0, ErrInvalidRecord
	}

	if len(rec) > int(^uint16(0)) {
		return 0, ErrRecordTooLarge
	}

	slotCount := getSlotCount(p.buf)
	freeStart := getFreeStart(p.buf)
	freeEnd := getFreeEnd(p.buf)

	if freeEnd < freeStart {
		return 0, ErrCorruptPage
	}

	if slotCount == ^uint16(0) {
		return 0, ErrNoSpace
	}

	required := SlotSize + len(rec)
	if int(freeEnd-freeStart) < required {
		return 0, ErrNoSpace
	}

	slotID := slotCount
	recLen := uint16(len(rec))
	recOffset := freeEnd - recLen

	copy(p.buf[recOffset:freeEnd], rec)

	writeSlot(p.buf, slotID, Slot{
		Offset: recOffset,
		Length: recLen,
		Flags:  0,
	})

	setSlotCount(p.buf, slotCount+1)
	setFreeStart(p.buf, freeStart+SlotSize)
	setFreeEnd(p.buf, recOffset)

	return slotID, nil
}

func (p *Page) GetRecord(slotID uint16) ([]byte, error) {
	// validate slotID
	slotCount := getSlotCount(p.buf)

	if slotID >= slotCount {
		return nil, ErrInvalidSlotID
	}
	// read slot by ID
	slot := readSlot(p.buf, slotID)

	if slot.Flags != 0 {
		return nil, ErrDeletedRecord
	}
	// read record using slot offset and lenght
	start := int(slot.Offset)
	end := start + int(slot.Length)

	freeEnd := getFreeEnd(p.buf)

	if slot.Length == 0 {
		return nil, ErrInvalidRecord
	}

	if start < int(freeEnd) || end > len(p.buf) || start > end {
		return nil, ErrPageCorrupt
	}

	rec := make([]byte, slot.Length)
	copy(rec, p.buf[start:end])

	return rec, nil
}

func (p *Page) DeleteRecord(slotID uint16) error {
	return nil
}

func (p *Page) Compact() error {
	return nil
}

func (p *Page) FreeSpace() (int, error) {
	freeStart := getFreeStart(p.buf)
	freeEnd := getFreeEnd(p.buf)

	if freeEnd < freeStart {
		return 0, ErrPageNoFreeSpace
	}

	return int(freeEnd - freeStart), nil
}

func (p *Page) IsEmpty() bool {
	return getSlotCount(p.buf) == 0
}
