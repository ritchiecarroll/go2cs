package types

import "io/fs"

type FileInfo struct {
	fs.FileInfo
	N int
}
