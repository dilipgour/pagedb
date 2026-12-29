package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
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

func TestContent(t *testing.T) {

	filepath := path.Join(t.TempDir(), "test.wal")

	file := NewWriter(filepath)

	data := encode("set", "dilip")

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

	data := encode("set", "dilip")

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
