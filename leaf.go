package main

import (
	"encoding/binary"
	"fmt"
)

func tou16(val []byte) uint16 {
	return binary.LittleEndian.Uint16(val)
}
func newLeaf() []byte {
	page := make([]byte, PAGE_SIZE)

	binary.LittleEndian.PutUint16(page[2:4], 4096)

	return page

}

// cell [header(4),slotpos(2),(2,2,key,val]

func InsertLeaf(page []byte, key, val []byte) error {
	celllen := len(key) + len(val) + 4

	numberOfSlots := tou16(page[:2])
	cellstart := tou16(page[2:4])
	headerlen := uint16(4)

	data := make([]byte, celllen)
	binary.LittleEndian.PutUint16(data[:2], uint16(len(key)))
	binary.LittleEndian.PutUint16(data[2:4], uint16(len(val)))
	copy(data[4:4+len(key)], key)
	copy(data[4+len(key):4+len(key)+len(val)], val)

	free := (cellstart - headerlen) - numberOfSlots*2

	if int(free) >= celllen {
		copy(page[cellstart-uint16(celllen):cellstart], data)

		newCelstart := cellstart - uint16(celllen)
		binary.LittleEndian.PutUint16(page[:2], numberOfSlots+1)
		binary.LittleEndian.PutUint16(page[2:4], newCelstart)
		binary.LittleEndian.PutUint16(page[numberOfSlots*2+4:numberOfSlots*2+4+2], newCelstart)
	}

	return nil
}
func leafmain() {
	fmt.Println("leaf")
}
