package main

import (
	gofs "io/fs"
	"os"
)

type fs struct{ root string }

func newFS(r string) *fs { return &fs{r} }

func (f *fs) open(p string) error {
	var e error = &gofs.PathError{Op: "open", Path: p, Err: gofs.ErrNotExist}
	var _ gofs.FileInfo
	var _ []os.DirEntry
	return e
}
