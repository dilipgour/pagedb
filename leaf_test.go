package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func TestLeaf(t *testing.T) {

	leaf := newLeaf()
	n := 0

	for {
		key := []byte(fmt.Sprintf("key%03d", n))
		val := []byte(fmt.Sprintf("val%03d", n))

		err := InsertLeaf(leaf, key, val)

		if errors.Is(err, ErrPageFull) {
			break
		}

		if err != nil {
			t.Fatal(err)
		}
		n++
	}

	fmt.Println(n)

	for i := 0; i < n; i++ {
		datakey := []byte(fmt.Sprintf("key%03d", i))
		dataval := []byte(fmt.Sprintf("val%03d", i))

		key, val := leafCell(leaf, uint16(i))

		if !bytes.Equal(key, datakey) || !bytes.Equal(val, dataval) {
			t.Fatalf("expected key %s got %s expected val %s got %s", string(datakey), string(key), string(dataval), string(val))
		}
	}

}
