package main

import (
	"bytes"
	"testing"
)

func TestStore(t *testing.T) { 
	opts := StoreOps{
		PathTranformFunc: DefaultPathTranformFunc,
	}
	store := NewStore(opts)
	data := []byte("some byte test")
	if err := store.writeStream("test", bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
}