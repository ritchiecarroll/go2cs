package main

import (
	"fmt"
	"os"
	"io/fs"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(os.FileInfo, os.FileMode, *os.PathError) fs.FileMode, m map[os.FileMode]os.DirEntry) string
}

type impl struct{ calls int }

func (*impl) M(fn func(os.FileInfo, os.FileMode, *os.PathError) fs.FileMode, m map[os.FileMode]os.DirEntry) string { return fmt.Sprint(fn(nil, 0o644, nil), len(m)) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(i os.FileInfo, m os.FileMode, e *os.PathError) fs.FileMode { return m | fs.ModeDir }, map[os.FileMode]os.DirEntry{1: nil})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
