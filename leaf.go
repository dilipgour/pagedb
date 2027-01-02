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
	n := int(tou16(page[:2]))
	cellStart := int(tou16(page[2:4]))
	cellLen := 4 + len(key) + len(val)
	idx, found := leafSearch(page, key)

	need := cellLen
	if !found {
		need += 2
	}
	if cellStart-4-2*n < need {
		return ErrPageFull
	}

	cellStart -= cellLen
	cell := page[cellStart : cellStart+cellLen]
	binary.LittleEndian.PutUint16(cell[0:2], uint16(len(key)))
	binary.LittleEndian.PutUint16(cell[2:4], uint16(len(val)))
	copy(cell[4:], key)
	copy(cell[4+len(key):], val)

	offset := 4 + 2*idx
	if !found {
		end := 4 + 2*n
		copy(page[offset+2:end+2], page[offset:end])
		binary.LittleEndian.PutUint16(page[:2], uint16(n+1))
	}
	binary.LittleEndian.PutUint16(page[offset:offset+2], uint16(cellStart))
	binary.LittleEndian.PutUint16(page[2:4], uint16(cellStart))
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
