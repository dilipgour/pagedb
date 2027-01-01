package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

type pager struct {
	file      *os.File
	pageCount uint64
}

var ErrInvalidFile = errors.New("Invalid magic byte")
var ErrPageNotFound = errors.New("page not found for this id ")

const MAGIC string = "PGDB"

func (p *pager) Sync() error {

	return p.file.Sync()

}

func openPager(path string) (*pager, error) {

	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	p := pager{}

	if err != nil {

		return nil, err
	}
	p.file = file

	success := false

	defer func() {
		if !success {
			file.Close()
		}
	}()

	info, err := file.Stat()

	if err != nil {

		return nil, err
	}

	var pageCount uint64 = 1
	if info.Size() == 0 {
		p.pageCount = pageCount

		err := p.WritePage(0, p.metaPage())
		if err != nil {
			success = false
			return nil, err
		}

		err = p.file.Sync()

		if err != nil {
			success = false
			return nil, err

		}

	} else {
		buf := make([]byte, 12)
		_, err := file.ReadAt(buf, 0)
		if err != nil {

			success = false
			return nil, err
		}

		magic := string(buf[:4])

		if magic != MAGIC {
			success = false

			return nil, ErrInvalidFile
		}
		pageCount = tou64(buf[4:])
		p.pageCount = pageCount

	}

	success = true

	return &p, err
}

func (p *pager) metaPage() []byte {

	buf := make([]byte, PAGE_SIZE)
	copy(buf[:4], []byte(MAGIC))
	binary.LittleEndian.PutUint64(buf[4:12], p.pageCount)
	return buf

}

func (p *pager) Allocate() uint64 {
	id := p.pageCount

	p.pageCount++
	return id

}

func (p *pager) closePager() error {

	return p.file.Close()

}

func (p *pager) ReadPage(id uint64) ([]byte, error) {
	if id >= p.pageCount {
		return nil, ErrPageNotFound
	}
	buf := make([]byte, PAGE_SIZE)
	offset := uint64(PAGE_SIZE) * id

	_, err := p.file.ReadAt(buf, int64(offset))

	if err != nil {
		return nil, err
	}

	return buf, nil
}

func (p *pager) WritePage(id uint64, page []byte) error {

	if len(page) != PAGE_SIZE {
		return ErrInvalidPageLength
	}
	offset := id * uint64(PAGE_SIZE)

	_, err := p.file.WriteAt(page, int64(offset))

	return err
}

func pagerMain() {
	magic := []byte("PGDB")
	fmt.Println(magic)
}
