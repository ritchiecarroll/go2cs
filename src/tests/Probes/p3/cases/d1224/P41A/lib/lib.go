// A package other than main with a type named fs, and exported members over os.FileInfo.
package lib

import "os"

type fs struct{ root string }

type Tree struct{ f *fs }

func New(root string) Tree { return Tree{&fs{root}} }

func (t Tree) Info() (os.FileInfo, error) { return os.Stat(t.f.root) }

func (t Tree) Modes(fi ...os.FileInfo) (out []os.FileMode) {
	for _, x := range fi {
		out = append(out, x.Mode()&os.ModeDir)
	}
	return
}

var Missing error = &os.PathError{Op: "open", Path: "p", Err: os.ErrNotExist}
