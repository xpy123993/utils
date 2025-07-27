package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/blake2b"
)

func scanFolder(dir string, output string) error {
	key1 := make([]byte, 64)
	rand.Read(key1)
	key2 := make([]byte, 64)
	rand.Read(key2)

	tmpFile, err := os.Create(output)
	if err != nil {
		panic(err)
	}
	defer tmpFile.Close()

	collisionMap := make(map[[128]byte]int64)

	writer := json.NewEncoder(tmpFile)
	return filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		if strings.Contains(path, "@") {
			return nil
		}
		if info.Mode()&fs.ModeSymlink == os.ModeSymlink {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		digest1, err := blake2b.New512(key1)
		if err != nil {
			panic(err)
		}
		digest2, err := blake2b.New512(key2)
		if err != nil {
			panic(err)
		}

		_, err = io.Copy(digest1, io.TeeReader(f, digest2))
		if err != nil {
			return err
		}
		digest := [128]byte{}
		copy(digest[:64], digest1.Sum(nil))
		copy(digest[64:], digest2.Sum(nil))

		if _, ok := collisionMap[digest]; ok {
			if collisionMap[digest] != info.Size() {
				return fmt.Errorf("%w: %d vs %d", errHashCollision, collisionMap[digest], info.Size())
			}
		}
		collisionMap[digest] = info.Size()
		return writer.Encode(&fileMetadata{Path: path, Size: info.Size(), Hash: digest})
	})
}
