// Package store declares the interfaces whose shape another package's generic struct takes.
package store

import (
	"io"
	"io/fs"
	"os"
	"time"
	"unsafe"
)

type Info struct{ N int }

// LoadFunc is a named function type: the shape names it, not what it takes.
type LoadFunc func(rd io.Reader) error

// Backend's methods take and return functions and maps over types of packages with a one-segment path.
type Backend interface {
	Name() string
	Save(rd io.Reader) error
	Load(offset int, fn func(rd io.Reader) error) error
	LoadNamed(fn LoadFunc) error
	List(fn func(Info) error) error
	Open() func() (io.Reader, error)
	Parts() map[string]io.Reader
	Hooks() []func(io.Reader, time.Duration) (int64, error)
	Each(fn func(rds ...io.Reader) int) int
	Handlers() map[string]func(io.Reader) error
	Visit(fn func(parts map[string]io.Reader, sizes map[time.Duration]int) int) int
	Files(fn func(f fs.File, rd io.Reader, mode fs.FileMode) string) string
	Stat(fn func(name string, info os.FileInfo) bool) bool
	Size(info os.FileInfo) int64
	Peek(p unsafe.Pointer, fn func(ps ...unsafe.Pointer) map[string]unsafe.Pointer) int32
	Nest(fn func(next func(Info) []Info, modes map[string]fs.FileMode, all []fs.FileMode) func() Info) *Info
}

// Codec's method takes a function over its own type parameter beside io.Reader.
type Codec[E any] interface {
	Decode(fn func(e E, rd io.Reader) (E, error)) (E, error)
	All() map[string]func([]E, io.Writer) E
}
