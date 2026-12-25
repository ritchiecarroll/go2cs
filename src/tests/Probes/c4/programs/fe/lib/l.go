package lib

import (
	"bytes"
	"io/fs"
)

type store struct {
	bytes.Buffer
	fs.FileInfo
	N int
}
type App store
