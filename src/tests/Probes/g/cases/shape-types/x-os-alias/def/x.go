package def

import (
	"io/fs"
	"os"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(os.FileInfo, os.FileMode, *os.PathError) fs.FileMode, m map[os.FileMode]os.DirEntry) string
}
