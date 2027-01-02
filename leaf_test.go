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

func TestLeafSearch(t *testing.T) {
	page := newLeaf()
	// khaali page: "a" → 0, false
	// insert: apple, mango, zebra (isi order mein)
	if err := InsertLeaf(page, []byte("apple"), []byte("val")); err != nil {
		t.Fatal(err)
	}
	if err := InsertLeaf(page, []byte("mango"), []byte("val")); err != nil {
		t.Fatal(err)
	}
	if err := InsertLeaf(page, []byte("zebra"), []byte("val")); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		key   string
		idx   int
		found bool
	}{
		{"mango", 1, true},
		{"apple", 0, true},
		{"zebra", 2, true},
		{"aaa", 0, false},
		{"banana", 1, false},
		{"zzz", 3, false},
	}

	for _, c := range cases {
		idx, found := leafSearch(page, []byte(c.key))

		if idx != c.idx || found != c.found {
			t.Errorf("%s: got (%d,%v), want (%d,%v)", c.key, idx, found, c.idx, c.found)
		}

	}
}
