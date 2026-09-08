package heap

type RID struct {
	PageID uint32
	SlotID uint16
}

type Record struct {
	RID  RID
	Data []byte
}
