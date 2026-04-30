package heap

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesNewHeapFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	if hf.fsm == nil {
		t.Fatal("fsm is nil")
	}

	if hf.PageCount() != 0 {
		t.Fatalf("PageCount() = %d, want 0", hf.PageCount())
	}

	if hf.AllocatedPages() != DefaultAllocatedPages {
		t.Fatalf("AllocatedPages() = %d, want %d", hf.AllocatedPages(), DefaultAllocatedPages)
	}

	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	wantSize := int64(HeapFileHeaderSize) + int64(DefaultAllocatedPages)*int64(PageSize)
	if st.Size() != wantSize {
		t.Fatalf("file size = %d, want %d", st.Size(), wantSize)
	}
}

func TestOpenExistingHeapFileRebuildsFSM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() create error = %v", err)
	}

	if _, err := hf.AppendPage(); err != nil {
		t.Fatalf("AppendPage() error = %v", err)
	}

	if err := hf.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("Open() existing error = %v", err)
	}
	defer reopened.Close()

	if reopened.fsm == nil {
		t.Fatal("fsm is nil after reopen")
	}

	if reopened.PageCount() != 1 {
		t.Fatalf("PageCount() = %d, want 1", reopened.PageCount())
	}

	rid, err := reopened.Insert([]byte("after reopen"))
	if err != nil {
		t.Fatalf("Insert() after reopen error = %v", err)
	}

	if rid.PageID != 0 {
		t.Fatalf("rid.PageID = %d, want 0; FSM was likely not rebuilt", rid.PageID)
	}
}

func TestOpenInvalidMagic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.heap")

	h := HeapFileHeader{
		Magic:          0xDEADBEEF,
		PageSize:       PageSize,
		UsedPages:      0,
		AllocatedPages: DefaultAllocatedPages,
		Version:        HeapVersion,
	}

	writeTestHeapFile(t, path, h, heapFileSize(h))

	_, err := Open(path)
	if !errors.Is(err, ErrInvalidHeapFile) {
		t.Fatalf("Open() error = %v, want %v", err, ErrInvalidHeapFile)
	}
}

func TestOpenUnsupportedVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad-version.heap")

	h := HeapFileHeader{
		Magic:          HeapMagic,
		PageSize:       PageSize,
		UsedPages:      0,
		AllocatedPages: DefaultAllocatedPages,
		Version:        HeapVersion + 1,
	}

	writeTestHeapFile(t, path, h, heapFileSize(h))

	_, err := Open(path)
	if !errors.Is(err, ErrUnsupportedHeapVersion) {
		t.Fatalf("Open() error = %v, want %v", err, ErrUnsupportedHeapVersion)
	}
}

func TestOpenCorruptUsedPagesGreaterThanAllocatedPages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.heap")

	h := HeapFileHeader{
		Magic:          HeapMagic,
		PageSize:       PageSize,
		UsedPages:      101,
		AllocatedPages: 100,
		Version:        HeapVersion,
	}

	writeTestHeapFile(t, path, h, heapFileSize(h))

	_, err := Open(path)
	if !errors.Is(err, ErrCorruptHeapHeader) {
		t.Fatalf("Open() error = %v, want %v", err, ErrCorruptHeapHeader)
	}
}

func TestOpenCorruptTruncatedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "truncated.heap")

	h := HeapFileHeader{
		Magic:          HeapMagic,
		PageSize:       PageSize,
		UsedPages:      0,
		AllocatedPages: DefaultAllocatedPages,
		Version:        HeapVersion,
	}

	writeTestHeapFile(t, path, h, int64(HeapFileHeaderSize))

	_, err := Open(path)
	if !errors.Is(err, ErrCorruptHeapHeader) {
		t.Fatalf("Open() error = %v, want %v", err, ErrCorruptHeapHeader)
	}
}

func TestReadPageNotFoundOnEmptyHeap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	_, err = hf.ReadPage(0)
	if !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("ReadPage() error = %v, want %v", err, ErrPageNotFound)
	}
}

func TestAppendPageIncrementsPageCountAndUpdatesFSM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	page, err := hf.AppendPage()
	if err != nil {
		t.Fatalf("AppendPage() error = %v", err)
	}

	if page == nil {
		t.Fatal("AppendPage() returned nil page")
	}

	if hf.PageCount() != 1 {
		t.Fatalf("PageCount() = %d, want 1", hf.PageCount())
	}

	pageID, ok := hf.fsm.FindPage(PageSize - PageHeaderSize)
	if !ok {
		t.Fatal("fsm.FindPage() failed to find appended empty page")
	}

	if pageID != 0 {
		t.Fatalf("fsm pageID = %d, want 0", pageID)
	}
}

func TestAppendAndInsertThenGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	rec := []byte("hello heap")

	rid, free, err := hf.AppendAndInsert(rec)
	if err != nil {
		t.Fatalf("AppendAndInsert() error = %v", err)
	}

	if rid.PageID != 0 {
		t.Fatalf("rid.PageID = %d, want 0", rid.PageID)
	}

	if rid.SlotID != 0 {
		t.Fatalf("rid.SlotID = %d, want 0", rid.SlotID)
	}

	if free <= 0 {
		t.Fatalf("free = %d, want > 0", free)
	}

	got, err := hf.Get(rid)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if string(got) != string(rec) {
		t.Fatalf("Get() = %q, want %q", got, rec)
	}

	if hf.PageCount() != 1 {
		t.Fatalf("PageCount() = %d, want 1", hf.PageCount())
	}
}

func TestInsertReusesExistingPageViaFSM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	rid1, err := hf.Insert([]byte("first"))
	if err != nil {
		t.Fatalf("Insert(first) error = %v", err)
	}

	rid2, err := hf.Insert([]byte("second"))
	if err != nil {
		t.Fatalf("Insert(second) error = %v", err)
	}

	if rid1.PageID != 0 {
		t.Fatalf("rid1.PageID = %d, want 0", rid1.PageID)
	}

	if rid2.PageID != 0 {
		t.Fatalf("rid2.PageID = %d, want 0", rid2.PageID)
	}

	if rid2.SlotID != 1 {
		t.Fatalf("rid2.SlotID = %d, want 1", rid2.SlotID)
	}

	if hf.PageCount() != 1 {
		t.Fatalf("PageCount() = %d, want 1", hf.PageCount())
	}
}

func TestInsertPersistsAfterReopenAndReusesPage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	rec := []byte("persistent record")

	rid, err := hf.Insert(rec)
	if err != nil {
		t.Fatalf("Insert() error = %v", err)
	}

	if err := hf.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("Open() existing error = %v", err)
	}
	defer reopened.Close()

	got, err := reopened.Get(rid)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}

	if string(got) != string(rec) {
		t.Fatalf("Get() after reopen = %q, want %q", got, rec)
	}

	rid2, err := reopened.Insert([]byte("second record"))
	if err != nil {
		t.Fatalf("Insert() after reopen error = %v", err)
	}

	if rid2.PageID != 0 {
		t.Fatalf("rid2.PageID = %d, want 0; FSM was likely not rebuilt", rid2.PageID)
	}
}

func TestInsertIntoMissingPage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.heap")

	hf, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer hf.Close()

	_, _, err = hf.InsertIntoPage(0, []byte("record"))
	if !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("InsertIntoPage() error = %v, want %v", err, ErrPageNotFound)
	}
}

func writeTestHeapFile(t *testing.T, path string, h HeapFileHeader, size int64) {
	t.Helper()

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}

	if err := writeHeapFileHeader(f, h); err != nil {
		_ = f.Close()
		t.Fatalf("writeHeapFileHeader() error = %v", err)
	}

	if err := f.Truncate(size); err != nil {
		_ = f.Close()
		t.Fatalf("Truncate() error = %v", err)
	}

	if err := f.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}
