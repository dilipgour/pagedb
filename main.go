package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

var ErrChecksum = errors.New("invalid checksum")
var ErrInvalidSize = errors.New("invalid size of payload")
var ErrInvalidPageLength = fmt.Errorf("invalid length expected 4096")

const PAGE_SIZE int = 4096

type Type byte

const (
	pageType Type = iota + 1
	commitType
)

type Writter struct {
	file *os.File
}

type record struct {
	crc32   uint32
	length  uint32
	LSN     uint64
	_type   byte
	payload []byte
}

// | crc32 (4) | length (4) | LSN (8) | type (1) | id+ payload |

func NewWriter(filepath string) *Writter {
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	if err != nil {
		panic("could not open file")
	}

	return &Writter{file: file}
}

func (w *Writter) close() error {
	return w.file.Close()
}

func (w *Writter) Write(payload record) (record, error) {

	var buf bytes.Buffer

	if err := binary.Write(&buf, binary.LittleEndian, payload.length); err != nil {
		return record{}, err
	}

	if err := binary.Write(&buf, binary.LittleEndian, payload.LSN); err != nil {
		return record{}, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, payload._type); err != nil {
		return record{}, err
	}
	if err := binary.Write(&buf, binary.LittleEndian, payload.payload); err != nil {
		return record{}, err
	}

	data := buf.Bytes()

	checksum := crc32.ChecksumIEEE(data)

	combined := append(toBytes(checksum), data...)

	_, err := w.file.Write(combined)

	if err != nil {
		return record{}, err
	}

	err = w.file.Sync()

	payload.crc32 = checksum

	return payload, err

}

func toBytes(val uint32) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, val)
	return buf

}

func tou32(val []byte) uint32 {

	return binary.LittleEndian.Uint32(val)

}
func tou64(val []byte) uint64 {

	return binary.LittleEndian.Uint64(val)

}

func decode(reader io.Reader) (record, error) {
	header := make([]byte, 17)

	_, err := io.ReadFull(reader, header)

	if err != nil {
		return record{}, err
	}

	fmt.Println(header)
	checkSum := header[:4]
	length := header[4:8]

	if tou32(length) > 4104 {
		return record{}, ErrInvalidPageLength
	}

	lsn := header[8:16]
	_type := header[16:17]

	content := make([]byte, tou32(length))

	_, err = io.ReadFull(reader, content)

	if err != nil {
		if errors.Is(err, io.EOF) {
			return record{}, io.ErrUnexpectedEOF
		}
		return record{}, err
	}
	var combined []byte
	combined = append(combined, length...)
	combined = append(combined, lsn...)
	combined = append(combined, _type...)
	combined = append(combined, content...)

	datachecksum := crc32.ChecksumIEEE(combined)

	if datachecksum != tou32(checkSum) {
		return record{}, ErrChecksum
	}

	data := record{
		crc32:   tou32(checkSum),
		length:  tou32(length),
		_type:   _type[0],
		LSN:     tou64(lsn),
		payload: content,
	}

	return data, nil

}

func newPageRecord(lsn, pageID uint64, page []byte) (record, error) {

	if len(page) != PAGE_SIZE {
		return record{}, ErrInvalidSize
	}

	out := make([]byte, 8+len(page))

	binary.LittleEndian.PutUint64(out[:8], pageID)

	copy(out[8:], page)

	return record{
		length:  uint32(len(out)),
		_type:   byte(pageType),
		LSN:     lsn,
		payload: out,
	}, nil
}

func newCommitRecord(lsn uint64) record {

	return record{
		LSN:   lsn,
		_type: byte(commitType),
	}
}

func openAndRecover(filepath string, data *os.File) error {

	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	err = recoverWal(file, data)

	if err != nil {
		return err
	}

	err = data.Sync()

	if err != nil {
		return err
	}

	err = file.Truncate(0)

	if err != nil {
		return err
	}

	return file.Sync()

}

func recoverWal(wal io.Reader, data *os.File) error {

	var temp [][]byte

	for {
		rec, err := decode(wal)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, ErrChecksum) || errors.Is(err, ErrInvalidPageLength) {
				break
			}
			return err

		}

		switch rec._type {
		case byte(pageType):
			page := rec.payload
			temp = append(temp, page)
		case byte(commitType):
			for _, page := range temp {
				pageId := tou64(page[:8])
				offset := pageId * 4096
				_, err := data.WriteAt(page[8:], int64(offset))

				if err != nil {
					return fmt.Errorf("could not write to data file because of %v", err)
				}
			}
			temp = nil

		}

	}
	return nil

}

func main() {

	// pagerMain()
	leafmain()

	// data := encode("set", "name")

	// file := NewWriter()
	// err := file.Write(data)
	// if err != nil {
	// 	panic(err)
	// }
	// defer file.close()

	// f, err := os.Open("db.wal")

	// if err != nil {
	// 	panic(err)
	// }

	// defer f.Close()

	// data, derr := decode(f)

	// if derr != nil {
	// 	panic(derr)
	// }
	// fmt.Println(data)

	// fmt.Println(string(data.payload))

}
