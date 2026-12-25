package context

import (
	"io/fs"
)

type Store struct {
	fs.FileInfo
	N int
}
