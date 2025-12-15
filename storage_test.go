package main

import (
	"bytes"
	"io"
	"testing"
)
func TestPathTranformFunc(t *testing.T) {
	key := "test"
	path := CASPathTranformFunc(key)
	t.Log(path)
	
}
func TestStore(t *testing.T) { 
	opts := StoreOps{
		PathTranformFunc: CASPathTranformFunc,
	}
	store := NewStore(opts)
	key := "test"
	data := []byte("some byte test")
	if err := store.writeStream(key, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	r,err := store.Read(key)
	if err != nil {
		t.Fatal(err)
	}
	b,_ :=  io.ReadAll(r)

	if !bytes.Equal(b,data) {
		t.Fatal("data not match")
	}

	store.Delete(key)
}

func TestStoreDeleteKey(t *testing.T){
	opts := StoreOps{
		PathTranformFunc: CASPathTranformFunc,
	}
	store := NewStore(opts)
	key := "test"
	data := []byte("some byte test")
	if err := store.writeStream(key, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(key); err != nil {
		t.Fatal(err)
	}
	if store.Has(key) {
		t.Fatal("key not deleted")
	}
}