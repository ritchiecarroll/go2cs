package main

import (
	gofs "io/fs"
	"os"
)

type fs struct{ root string }

func newFS(r string) *fs { return &fs{r} }

func (f *fs) open(p string) error {
	var e error = &gofs.PathError{Op: "open", Path: p, Err: gofs.ErrNotExist}
	if list, _ := os.ReadDir("/nowhere"); len(list) != 0 {
		return nil
	}
	return e
}
