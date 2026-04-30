package heap

import "encoding/binary"

type Slot struct {
	Offset uint16
	Length uint16
	Flags  uint16 // optional: deleted, redirect, etc.
}

func readSlot(buf []byte, sID uint16) Slot {
	so := slotOffset(sID)
	return Slot{
		Offset: binary.LittleEndian.Uint16(buf[so : so+2]),
		Length: binary.LittleEndian.Uint16(buf[so+2 : so+4]),
		Flags:  binary.LittleEndian.Uint16(buf[so+4 : so+6]),
	}
}

func writeSlot(buf []byte, sID uint16, s Slot) {
	so := slotOffset(sID)
	binary.LittleEndian.PutUint16(buf[so:so+2], s.Offset)   // Offset
	binary.LittleEndian.PutUint16(buf[so+2:so+4], s.Length) // Length
	binary.LittleEndian.PutUint16(buf[so+4:so+6], s.Flags)  // Flags
}

func slotOffset(sID uint16) int {
	return PageHeaderSize + int(sID)*SlotSize
}
