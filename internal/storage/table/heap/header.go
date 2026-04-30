package heap

import "encoding/binary"

type PageHeader struct {
	PageID    uint32
	SlotCount uint16
	FreeStart uint16
	FreeEnd   uint16
	Reserved  uint16
}

func GetPageHeader(buf []byte) PageHeader {
	return PageHeader{
		PageID:    binary.LittleEndian.Uint32(buf[0:4]),
		SlotCount: binary.LittleEndian.Uint16(buf[4:6]),
		FreeStart: binary.LittleEndian.Uint16(buf[6:8]),
		FreeEnd:   binary.LittleEndian.Uint16(buf[8:10]),
		Reserved:  binary.LittleEndian.Uint16(buf[10:12]),
	}
}

func getSlotCount(buf []byte) uint16 {
	return binary.LittleEndian.Uint16(buf[4:6])
}

func setSlotCount(buf []byte, v uint16) {
	binary.LittleEndian.PutUint16(buf[4:6], v)
}

func getFreeStart(buf []byte) uint16 {
	return binary.LittleEndian.Uint16(buf[6:8])
}

func setFreeStart(buf []byte, v uint16) {
	binary.LittleEndian.PutUint16(buf[6:8], v)
}

func getFreeEnd(buf []byte) uint16 {
	return binary.LittleEndian.Uint16(buf[8:10])
}

func setFreeEnd(buf []byte, v uint16) {
	binary.LittleEndian.PutUint16(buf[8:10], v)
}

func getReserved(buf []byte) uint16 {
	return binary.LittleEndian.Uint16(buf[10:12])
}

func setReserved(buf []byte, v uint16) {
	binary.LittleEndian.PutUint16(buf[10:12], v)
}
