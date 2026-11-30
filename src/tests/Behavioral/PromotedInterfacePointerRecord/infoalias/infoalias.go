package infoalias

import "io/fs"

// FileInfo is an ALIAS of fs.FileInfo, as os.FileInfo is.
type FileInfo = fs.FileInfo

type FileMode = fs.FileMode
