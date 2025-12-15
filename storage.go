package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)
const defaultRootFolderName = "./storageFolder"
func CASPathTranformFunc(key string) PathKey {
	hash := md5.Sum([]byte(key))
	hashStr := hex.EncodeToString(hash[:])

	blocksize := 5
	sliceLen := len(hashStr) / blocksize
	paths := make([]string, sliceLen)
	for i := 0; i < sliceLen; i++ {
		paths[i] = hashStr[i*blocksize : (i+1)*blocksize]
	}
	return PathKey{
		Pathname: strings.Join(paths, "/"),
		Filename: hashStr,
	}

}

type PathTranformFunc func(string) PathKey

type PathKey struct {
	Pathname string
	Filename string
}

func (p PathKey) FirstPathName() string {
	path := strings.Split(p.Pathname, "/")
	if len(path) == 0 {
		return ""
	}
	return path[0]
}

func (p PathKey) FullPath() string {
	return fmt.Sprintf("%s/%s", p.Pathname, p.Filename)
}

type StoreOps struct {
	//root directory
	Root string
	PathTranformFunc PathTranformFunc
}

var DefaultPathTranformFunc = func(key string) PathKey {
	return PathKey{
		Pathname: key,
		Filename: key,
	}
}

type Store struct {
	StoreOps
}
func NewStore(ops StoreOps) *Store {
	if ops.PathTranformFunc == nil {
		ops.PathTranformFunc = DefaultPathTranformFunc
	}
	if ops.Root == "" {
		ops.Root = defaultRootFolderName
	}
	return &Store{ops}
}
func (s *Store) Has(key string) bool {
	PathKey := s.PathTranformFunc(key)
	fullPathWithRoot := fmt.Sprintf("%s/%s", s.Root, PathKey.FullPath())
	_, err := os.Stat(fullPathWithRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		return false
	}
	return true
}
func (s *Store) Delete(key string) error {
	PathKey := s.PathTranformFunc(key)
	defer func() {
		log.Printf("deleted %s\n", PathKey.Filename)
	}()
	firstPathNameWithRoot := fmt.Sprintf("%s/%s",s.Root,PathKey.FirstPathName())
	return os.RemoveAll(firstPathNameWithRoot)
}

func (s *Store) Read(key string) (io.Reader, error) {
	file, err := s.readStream(key)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, file)
	return buf, err
}

func (s *Store) readStream(key string) (io.ReadCloser, error) {
	pathKey := s.PathTranformFunc(key)
	pathKeyWithRoot := fmt.Sprintf("%s/%s",s.Root,pathKey.FullPath())
	return os.Open(pathKeyWithRoot)

}
func (s *Store) writeStream(key string, r io.Reader) error {
	pathKey := s.PathTranformFunc(key)
	pathNameWithRoot := fmt.Sprintf("%s/%s",s.Root,pathKey.Pathname)


	if err := os.MkdirAll(pathNameWithRoot, os.ModePerm); err != nil {
		return err
	}
	fullPathWithRoot := fmt.Sprintf("%s/%s",s.Root,pathKey.FullPath())
	file, err := os.Create(fullPathWithRoot)
	if err != nil {
		return err
	}
	defer file.Close()
	n, err := io.Copy(file, r)
	if err != nil {
		return err
	}
	log.Printf("wrote %d bytes to %s\n", n, pathKey.FullPath())
	return nil
}
