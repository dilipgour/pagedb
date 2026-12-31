package main

import (
	"bytes"
	"errors"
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

	if err := p.WritePage(3, c); err != nil {
		t.Fatal(err)
	}

	if err := p.WritePage(2, b); err != nil {
		t.Fatal(err)
	}

	cbytes, err := p.ReadPage(3)

	if err != nil {
		t.Fatal(err)
	}
	bbytes, err := p.ReadPage(2)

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
