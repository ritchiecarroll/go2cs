package lib

import (
	"io/fs"
	"bytes"
)

type Store struct {
	*bytes.Buffer
	fs.FileInfo
	N int
}

type O struct{ Store }
