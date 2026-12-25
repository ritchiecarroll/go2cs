package lib

import "io/fs"

type X struct {
	fs.FileInfo
	K int
}
type D X
