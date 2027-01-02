package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

var ErrPageFull = errors.New("this leaf is full creae new page")

func tou16(val []byte) uint16 {
	return binary.LittleEndian.Uint16(val)
}
func newLeaf() []byte {
	page := make([]byte, PAGE_SIZE)

	binary.LittleEndian.PutUint16(page[2:4], 4096)

	return page

}

// cell [header(4),slotpos(2)......,(2,2,key,val).....]

func InsertLeaf(page []byte, key, val []byte) error {
	celllen := len(key) + len(val) + 4

	numberOfSlots := tou16(page[:2])
	cellstart := tou16(page[2:4])
	headerlen := uint16(4)

	free := (cellstart - headerlen) - numberOfSlots*2

	if int(free) < celllen+2 {
		return ErrPageFull
	}

	//putting data on right place
	data := make([]byte, celllen)
	binary.LittleEndian.PutUint16(data[:2], uint16(len(key)))
	binary.LittleEndian.PutUint16(data[2:4], uint16(len(val)))
	copy(data[4:4+len(key)], key)
	copy(data[4+len(key):4+len(key)+len(val)], val)
	copy(page[cellstart-uint16(celllen):cellstart], data)

	//adjusting the headerdata and cellslot position
	newCelstart := cellstart - uint16(celllen)
	binary.LittleEndian.PutUint16(page[:2], numberOfSlots+1)
	binary.LittleEndian.PutUint16(page[2:4], newCelstart)
	binary.LittleEndian.PutUint16(page[numberOfSlots*2+4:numberOfSlots*2+4+2], newCelstart)

	return nil
}

func leafCell(page []byte, i uint16) (key, val []byte) {

	//[header(4) slot1,slot2.....sloti]  2byte slot i*2

	offset := 4 + (i * 2)

	// numofSlots:= tou16(page[:2])

	// if i>numofSlots{

	// }

	slotcellstart := tou16(page[offset : offset+2])

	keylen := tou16(page[slotcellstart : slotcellstart+2])
	vallen := tou16(page[slotcellstart+2 : slotcellstart+4])

	key = page[slotcellstart+4 : slotcellstart+4+keylen]
	val = page[slotcellstart+4+keylen : slotcellstart+4+keylen+vallen]

	return key, val

}

func leafSearch(page, key []byte) (idx int, found bool) {

	start := uint16(0)
	end := tou16(page[:2])

	for start < end {
		mid := start + (end-start)/2

		datakey, _ := leafCell(page, mid)

		res := bytes.Compare(key, datakey)

		if res == 0 {
			return int(mid), true
		}

		if res < 0 {
			end = mid
		} else {
			start = mid + 1
		}

	}

	return int(start), false

}
func leafmain() {

	page := newLeaf()
	err := InsertLeaf(page, []byte("apple"), []byte("1"))
	fmt.Println(err, page[:6], page[4086:])

	key, val := leafCell(page, 0)

	fmt.Println(string(key), string(val))

}
