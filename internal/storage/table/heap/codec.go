package heap

import "encoding/binary"

func putUint16(dst []byte, v uint16) {
	binary.LittleEndian.PutUint16(dst, v)
}

func getUint16(src []byte) uint16 {
	return binary.LittleEndian.Uint16(src)
}
