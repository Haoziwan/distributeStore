package main

import (
	"io"
	"log"
	"os"
)

type PathTranformFunc func(string) string

type StoreOps struct{
	PathTranformFunc PathTranformFunc

}
var DefaultPathTranformFunc = func(key string) string{
	return key
}
type Store struct {
	StoreOps

}

func NewStore(ops StoreOps) *Store{
	return &Store{ops}
}
func (s *Store) writeStream(key string, r io.Reader) error {
	pathName := s.PathTranformFunc(key)

	if err := os.MkdirAll(pathName, os.ModePerm); err != nil {
		return err
	}
	filename := "somefilename"
	pathFilename := pathName + "/" + filename
	file, err := os.Create(pathFilename)
	if err != nil {
		return err
	}
	n,err := io.Copy(file, r)
	if err != nil {
		return err
	}
	log.Printf("wrote %d bytes to %s\n", n, pathFilename)
	return nil
}