package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPager(t *testing.T) {

	path := filepath.Join(t.TempDir(), "data.db")
	p, err := openPager(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p.closePager()

	c := bytes.Repeat([]byte{'c'}, PAGE_SIZE)
	b := bytes.Repeat([]byte{'b'}, PAGE_SIZE)
	idc := p.Allocate()
	idb := p.Allocate()

	if err := p.WritePage(idc, c); err != nil {
		t.Fatal(err)
	}

	if err := p.WritePage(idb, b); err != nil {
		t.Fatal(err)
	}

	cbytes, err := p.ReadPage(idc)

	if err != nil {
		t.Fatal(err)
	}
	bbytes, err := p.ReadPage(idb)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(c, cbytes) {

		t.Fatal("bytes mismatch of pageid 3")
	}
	if !bytes.Equal(b, bbytes) {

		t.Fatal("bytes mismatch of pageid 2")
	}

	if _, err := p.ReadPage(100); err == nil {
		t.Fatal("reading page with invalid length ")
	}

	d := bytes.Repeat([]byte{'d'}, 100)

	if err := p.WritePage(4, d); !errors.Is(err, ErrInvalidPageLength) {
		t.Fatal("reading page with invalid length")
	}
}

func TestAllocate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	junk := filepath.Join(t.TempDir(), "junk.db")

	err := os.WriteFile(junk, []byte("not starting with magic"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := openPager(junk); !errors.Is(err, ErrInvalidFile) {
		t.Fatal("created pager with junk file")
	}

	p, err := openPager(path)

	if errors.Is(err, ErrInvalidFile) {
		t.Fatalf("invalid file")
	}

	if err != nil {
		t.Fatal(err)
	}

	if p.Allocate() != 1 {
		t.Fatal("allocation is wrong")
	}
	if p.Allocate() != 2 {
		t.Fatal("allocation is wrong")
	}

	err = p.WritePage(0, p.metaPage())

	if err != nil {
		t.Fatal(err)
	}
	err = p.closePager()
	if err != nil {
		t.Fatal(err)
	}

	p1, err := openPager(path)

	if errors.Is(err, ErrInvalidFile) {
		t.Fatalf("invalid file")
	}

	if err != nil {
		t.Fatal(err)
	}
	defer p1.closePager()
	if _, err := p1.ReadPage(0); err != nil {
		t.Fatal(err)
	}
	if p1.Allocate() != 3 {
		t.Fatal("allocation is wrong")
	}

}
