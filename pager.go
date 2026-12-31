package main

import (
	"fmt"
	"os"
)

type pager struct {
	file *os.File
}

func (p *pager) Sync() error {

	return p.file.Sync()

}

func openPager(path string) (*pager, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)

	if err != nil {
		return nil, err
	}

	return &pager{file: file}, err
}

func (p *pager) closePager() error {

	return p.file.Close()

}

func (p *pager) ReadPage(id uint64) ([]byte, error) {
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
	fmt.Println("pager")
}
