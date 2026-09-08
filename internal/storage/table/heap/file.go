package heap

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"simplerdbms/internal/storage/table/heap/fsm"
)

const (
	HeapMagic             uint32 = 0x48454150 // "HEAP"
	HeapVersion           uint16 = 1
	HeapFileHeaderSize           = 18
	DefaultAllocatedPages        = 100
)

type HeapFile struct {
	file   *os.File
	header HeapFileHeader
	fsm    *fsm.FSM
}

type HeapFileHeader struct {
	Magic          uint32
	PageSize       uint32
	UsedPages      uint32
	AllocatedPages uint32
	Version        uint16
}

func Open(path string) (*HeapFile, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	if st.Size() == 0 {
		header := HeapFileHeader{
			Magic:          HeapMagic,
			PageSize:       PageSize,
			UsedPages:      0,
			AllocatedPages: DefaultAllocatedPages,
			Version:        HeapVersion,
		}

		if err := writeHeapFileHeader(f, header); err != nil {
			_ = f.Close()
			return nil, err
		}

		targetSize := heapFileSize(header)

		if err := f.Truncate(targetSize); err != nil {
			_ = f.Close()
			return nil, err
		}

		if err := f.Sync(); err != nil {
			_ = f.Close()
			return nil, err
		}

		return &HeapFile{
			file:   f,
			header: header,
			fsm:    fsm.NewFSM(),
		}, nil
	}

	header, err := readHeapFileHeader(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	if err := validateHeapFileHeader(header); err != nil {
		_ = f.Close()
		return nil, err
	}

	expectedSize := heapFileSize(header)
	if st.Size() < expectedSize {
		_ = f.Close()
		return nil, ErrCorruptHeapHeader
	}

	hf := &HeapFile{
		file:   f,
		header: header,
		fsm:    fsm.NewFSM(),
	}

	if err := hf.rebuildFSM(); err != nil {
		_ = f.Close()
		return nil, err
	}

	return hf, nil
}

func (hf *HeapFile) rebuildFSM() error {
	for pageID := uint32(0); pageID < hf.header.UsedPages; pageID++ {
		page, err := hf.ReadPage(pageID)
		if err != nil {
			return err
		}

		free, err := page.FreeSpace()
		if err != nil {
			return err
		}

		hf.fsm.Update(pageID, free, page.IsEmpty())
	}

	return nil
}

func (hf *HeapFile) Close() error {
	return hf.file.Close()
}

func (hf *HeapFile) Sync() error {
	return hf.file.Sync()
}

func (hf *HeapFile) PageCount() uint32 {
	return hf.header.UsedPages
}

func (hf *HeapFile) AllocatedPages() uint32 {
	return hf.header.AllocatedPages
}

func (hf *HeapFile) pageOffset(pageID uint32) int64 {
	return int64(HeapFileHeaderSize) +
		int64(pageID)*int64(hf.header.PageSize)
}

func (hf *HeapFile) ReadPage(pageID uint32) (*Page, error) {
	if pageID >= hf.header.UsedPages {
		return nil, ErrPageNotFound
	}

	buf := make([]byte, hf.header.PageSize)

	n, err := hf.file.ReadAt(buf, hf.pageOffset(pageID))
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrShortRead
		}
		return nil, err
	}

	if n != int(hf.header.PageSize) {
		return nil, ErrShortRead
	}

	return &Page{buf: buf}, nil
}

// WritePage writes a page inside the allocated heap-file area.
//
// This is intentionally lower-level than ReadPage: it allows writing pageID == UsedPages
// so AppendPage and AppendAndInsert can materialize a new page before increasing UsedPages.
func (hf *HeapFile) writePage(pageID uint32, p *Page) error {
	if pageID >= hf.header.AllocatedPages {
		return ErrHeapFull
	}

	if len(p.buf) != int(hf.header.PageSize) {
		return ErrInvalidPageSize
	}

	n, err := hf.file.WriteAt(p.buf, hf.pageOffset(pageID))
	if err != nil {
		return err
	}

	if n != int(hf.header.PageSize) {
		return ErrShortWrite
	}

	return nil
}

func (hf *HeapFile) AppendPage() (*Page, error) {
	pageID := hf.header.UsedPages

	if pageID >= hf.header.AllocatedPages {
		return nil, ErrHeapFull
	}

	page := NewPage(pageID)

	if err := hf.writePage(pageID, page); err != nil {
		return nil, err
	}

	hf.header.UsedPages++

	if err := writeHeapFileHeader(hf.file, hf.header); err != nil {
		return nil, err
	}

	if err := hf.file.Sync(); err != nil {
		return nil, err
	}

	free, err := page.FreeSpace()
	if err != nil {
		return nil, err
	}

	hf.fsm.Update(pageID, free, page.IsEmpty())

	return page, nil
}

func (hf *HeapFile) InsertIntoPage(pageID uint32, rec []byte) (RID, int, error) {
	page, err := hf.ReadPage(pageID)
	if err != nil {
		return RID{}, 0, err
	}

	return hf.insertIntoLoadedPage(pageID, page, rec)
}

func (hf *HeapFile) AppendAndInsert(rec []byte) (RID, int, error) {
	pageID := hf.header.UsedPages

	if pageID >= hf.header.AllocatedPages {
		return RID{}, 0, ErrHeapFull
	}

	page := NewPage(pageID)

	slotID, err := page.InsertRecord(rec)
	if err != nil {
		return RID{}, 0, err
	}

	if err := hf.writePage(pageID, page); err != nil {
		return RID{}, 0, err
	}

	hf.header.UsedPages++

	if err := writeHeapFileHeader(hf.file, hf.header); err != nil {
		return RID{}, 0, err
	}

	if err := hf.file.Sync(); err != nil {
		return RID{}, 0, err
	}

	free, err := page.FreeSpace()
	if err != nil {
		return RID{}, 0, err
	}

	return RID{
		PageID: pageID,
		SlotID: slotID,
	}, free, nil
}

func (hf *HeapFile) Insert(rec []byte) (RID, error) {
	required := len(rec) + SlotSize

	if pageID, ok := hf.fsm.FindPage(required); ok {
		rid, free, err := hf.InsertIntoPage(pageID, rec)
		if err == nil {
			hf.fsm.Update(pageID, free, false)
			return rid, nil
		}

		if !errors.Is(err, ErrNoSpace) {
			return RID{}, err
		}

		// FSM may be stale. Remove/update and fall back to append.
		hf.fsm.Remove(pageID)
	}

	rid, free, err := hf.AppendAndInsert(rec)
	if err != nil {
		return RID{}, err
	}

	hf.fsm.Update(rid.PageID, free, false)

	return rid, nil
}

func (hf *HeapFile) Get(rid RID) ([]byte, error) {
	page, err := hf.ReadPage(rid.PageID)
	if err != nil {
		return nil, err
	}

	return page.GetRecord(rid.SlotID)
}

func (hf *HeapFile) Scan() ([]Record, error) {
	var records []Record

	for pageID := uint32(0); pageID < hf.header.UsedPages; pageID++ {
		page, err := hf.ReadPage(pageID)
		if err != nil {
			return nil, err
		}

		header := GetPageHeader(page.buf)

		for slotID := uint16(0); slotID < header.SlotCount; slotID++ {
			data, err := page.GetRecord(slotID)
			if err != nil {
				// If you later support deleted slots, skip only ErrDeletedSlot.
				return nil, err
			}

			records = append(records, Record{
				RID: RID{
					PageID: pageID,
					SlotID: slotID,
				},
				Data: data,
			})
		}
	}

	return records, nil
}

func (hf *HeapFile) insertIntoLoadedPage(pageID uint32, page *Page, rec []byte) (RID, int, error) {
	slotID, err := page.InsertRecord(rec)
	if err != nil {
		return RID{}, 0, err
	}

	if err := hf.writePage(pageID, page); err != nil {
		return RID{}, 0, err
	}

	free, err := page.FreeSpace()
	if err != nil {
		return RID{}, 0, err
	}

	return RID{
		PageID: pageID,
		SlotID: slotID,
	}, free, nil
}

func writeHeapFileHeader(f *os.File, h HeapFileHeader) error {
	buf := make([]byte, HeapFileHeaderSize)

	binary.LittleEndian.PutUint32(buf[0:4], h.Magic)
	binary.LittleEndian.PutUint32(buf[4:8], h.PageSize)
	binary.LittleEndian.PutUint32(buf[8:12], h.UsedPages)
	binary.LittleEndian.PutUint32(buf[12:16], h.AllocatedPages)
	binary.LittleEndian.PutUint16(buf[16:18], h.Version)

	n, err := f.WriteAt(buf, 0)
	if err != nil {
		return err
	}

	if n != HeapFileHeaderSize {
		return ErrShortWrite
	}

	return nil
}

func readHeapFileHeader(f *os.File) (HeapFileHeader, error) {
	buf := make([]byte, HeapFileHeaderSize)

	n, err := f.ReadAt(buf, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return HeapFileHeader{}, err
	}

	if n != HeapFileHeaderSize {
		return HeapFileHeader{}, ErrShortRead
	}

	return HeapFileHeader{
		Magic:          binary.LittleEndian.Uint32(buf[0:4]),
		PageSize:       binary.LittleEndian.Uint32(buf[4:8]),
		UsedPages:      binary.LittleEndian.Uint32(buf[8:12]),
		AllocatedPages: binary.LittleEndian.Uint32(buf[12:16]),
		Version:        binary.LittleEndian.Uint16(buf[16:18]),
	}, nil
}

func validateHeapFileHeader(h HeapFileHeader) error {
	if h.Magic != HeapMagic {
		return ErrInvalidHeapFile
	}

	if h.Version != HeapVersion {
		return ErrUnsupportedHeapVersion
	}

	if h.PageSize != PageSize {
		return fmt.Errorf("unsupported page size: got %d, want %d", h.PageSize, PageSize)
	}

	if h.UsedPages > h.AllocatedPages {
		return ErrCorruptHeapHeader
	}

	return nil
}

func heapFileSize(h HeapFileHeader) int64 {
	return int64(HeapFileHeaderSize) +
		int64(h.AllocatedPages)*int64(h.PageSize)
}
