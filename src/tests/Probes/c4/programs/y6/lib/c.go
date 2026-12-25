package lib

import (
	"io/fs"
)

type Store struct {
	fs.FileInfo
	N int
}

func (s Store) Write(p []byte) (int, error) { return 0, nil }
