package heap

import "errors"

var ErrNoSpace = errors.New("no required space for rec")
var ErrInvalidSlotID = errors.New("invalid slot id")
var ErrDeletedSlot = errors.New("failed to delete slot")
var ErrDeletedRecord = errors.New("failed to delete slot")
var ErrPageCorrupt = errors.New("page corrupt")
var ErrInvalidRecord = errors.New("invalid record")
var ErrRecordTooLarge = errors.New("record size to large")
var ErrPageNoFreeSpace = errors.New("no free space left for the page")
var ErrPageNotFound = errors.New("page not found")
var ErrShortRead = errors.New("short page read")
var ErrShortWrite = errors.New("short page write")
var ErrInvalidPageSize = errors.New("invalid page size")
var ErrInvalidHeapFile = errors.New("invalid heap file")
var ErrUnsupportedHeapVersion = errors.New("unsupported heap file version")
var ErrHeapFull = errors.New("heap file has no allocated pages left")
var ErrCorruptHeapHeader = errors.New("corrupt heap file header")
var ErrCorruptPage = errors.New("corrupt page")
