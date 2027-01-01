package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	_ "os"
	"path/filepath"
	path "path/filepath"
	"testing"
)

func TestHeaderOnly(t *testing.T) {
	h := make([]byte, 17)
	h[4] = 4
	_, err := decode(bytes.NewReader(h))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v", err)
	}
}

func TestPageRecord(t *testing.T) {
	page := bytes.Repeat([]byte{'a'}, 4096)
	rec, err := newPageRecord(1, 300, page)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.payload) != 4104 {
		t.Fatalf("len %d", len(rec.payload))
	}
	if got := binary.LittleEndian.Uint64(rec.payload[:8]); got != 300 {
		t.Fatalf("pageID %d", got)
	}
}

func TestCommitRecord(t *testing.T) {
	filePath := path.Join(t.TempDir(), "test.wal")
	writer := NewWriter(filePath)
	defer writer.close()

	for i := 1; i < 3; i++ {
		page := bytes.Repeat([]byte{'a'}, 4096)
		rec, _ := newPageRecord(uint64(i), 300, page)
		writer.Write(rec)
	}
	rec := newCommitRecord(3)
	writer.Write(rec)

	file, err := os.Open(filePath)

	if err != nil {
		panic(err)
	}
	defer file.Close()

	for {
		record, err := decode(file)

		if errors.Is(err, io.EOF) {
			break

		}
		fmt.Println(record.LSN)
	}

}

func TestContent(t *testing.T) {

	filepath := path.Join(t.TempDir(), "test.wal")

	file := NewWriter(filepath)
	page := bytes.Repeat([]byte{'a'}, 4096)

	data, _ := newPageRecord(1, 300, page)
	payload, _ := file.Write(data)

	defer file.close()

	decodefile, _ := os.Open(filepath)

	defer decodefile.Close()

	decode, err := decode(decodefile)

	if err != nil {
		t.Fatalf("got %v", err)
	}

	if decode.crc32 != payload.crc32 {
		t.Fatalf("expected %v got %v ", decode.crc32, payload.crc32)
	}
	if decode.length != data.length {
		t.Fatalf("expected %v got %v ", decode.length, payload.length)
	}
	if decode._type != data._type {
		t.Fatalf("expected %v got %v ", decode._type, payload._type)
	}
	if decode.LSN != data.LSN {
		t.Fatalf("expected %v got %v ", decode.LSN, payload.LSN)
	}
	if !bytes.Equal(decode.payload, payload.payload) {
		t.Fatalf("expected %v got %v ", decode.payload, payload.payload)
	}

}

func TestByteFlip(t *testing.T) {
	filepath := path.Join(t.TempDir(), "byteflip.wal")

	file := NewWriter(filepath)
	defer file.close()
	page := bytes.Repeat([]byte{'a'}, 4096)

	data, _ := newPageRecord(1, 300, page)

	file.Write(data)

	content, _ := os.ReadFile(filepath)

	content[20] ^= 0xFF

	_, err := decode(bytes.NewReader(content))

	if err != ErrChecksum {
		t.Fatalf("expected ErrChecksum got %v", err)
	}

}

func TestEOF(t *testing.T) {

	_, err := decode(bytes.NewReader([]byte{}))

	if !errors.Is(err, io.EOF) {
		fmt.Println(err)
		t.Fatalf("expected EOF")
	}

	// fmt.Println(content)
}

func TestRecover(t *testing.T) {
	const ps = 4096
	dir := t.TempDir()
	walPath := path.Join(dir, "test.wal")

	w := NewWriter(walPath)
	defer w.close()

	write := func(r record) {
		if _, err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	page := func(lsn, id uint64, c byte) record {
		r, err := newPageRecord(lsn, id, bytes.Repeat([]byte{c}, ps))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	write(page(1, 3, 'a'))
	write(newCommitRecord(2))
	write(page(3, 5, 'b'))
	write(newCommitRecord(4))
	write(page(5, 9, 'c')) // no commit

	wal, err := os.Open(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer wal.Close()

	data, err := os.OpenFile(filepath.Join(dir, "data.db"), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()

	if err := recoverWal(wal, data); err != nil {
		t.Fatal(err)
	}

	info, err := data.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 6*ps {
		t.Fatalf("size: want %d, got %d", 6*ps, info.Size())
	}

	for id, c := range map[int64]byte{3: 'a', 5: 'b'} {
		got := make([]byte, ps)
		if _, err := data.ReadAt(got, id*ps); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, bytes.Repeat([]byte{c}, ps)) {
			t.Fatalf("page %d mismatch", id)
		}
	}
}

func TestOpenAndRecover(t *testing.T) {

	const ps = 4096
	dir := t.TempDir()
	walPath := path.Join(dir, "test.wal")

	w := NewWriter(walPath)

	write := func(r record) {
		if _, err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	page := func(lsn, id uint64, c byte) record {
		r, err := newPageRecord(lsn, id, bytes.Repeat([]byte{c}, ps))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	write(page(1, 3, 'a'))
	write(newCommitRecord(2))

	w.close()
	f, err := os.OpenFile(walPath, os.O_RDWR|os.O_APPEND, 0644)

	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write([]byte{4, 5, 6, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	data, err := os.OpenFile(filepath.Join(dir, "data.db"), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()

	if err := openAndRecover(walPath, data); err != nil {
		t.Fatal(err)
	}

	w = NewWriter(walPath)
	defer w.close()

	write(page(3, 5, 'b'))
	write(newCommitRecord(4))

	if err := openAndRecover(walPath, data); err != nil {
		t.Fatal(err)
	}

	info, err := data.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 6*ps {
		t.Fatalf("size: want %d, got %d", 6*ps, info.Size())
	}

	for id, c := range map[int64]byte{3: 'a', 5: 'b'} {
		got := make([]byte, ps)
		if _, err := data.ReadAt(got, id*ps); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, bytes.Repeat([]byte{c}, ps)) {
			t.Fatalf("page %d mismatch", id)
		}
	}

}
