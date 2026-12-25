package lib

import (
	"fmt"
	"io/fs"
)

type X struct {
	fs.FileInfo
	K int
}
type FileInfo struct {
	fs.FileInfo
	K int
}
type Y struct{ X }
type Z struct{ *FileInfo }
type S struct{ fmt.Stringer }
type W struct {
	S
	X
}
type D X
