// A defined type over a struct whose embeds bring method set entries that name a package (io, sync, image), in a file
// that names a package below it (io/fs, sync/atomic, image/color) in every way a name can be written.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"sync"
	"sync/atomic"
)

type store struct {
	bytes.Buffer
	info fs.FileInfo
	mode fs.FileMode
}

type App store

type counter struct {
	sync.RWMutex
	n atomic.Int64
	p atomic.Pointer[fs.FileMode]
}

type Counter counter

type pic struct {
	image.Rectangle
	c  color.RGBA
	cs []color.Color
	m  map[color.RGBA]fs.FileMode
}

type Pic pic

type holder[T any] struct {
	bytes.Buffer
	v T
}

type ModeHolder holder[fs.FileMode]

type inner struct{ fmt.Stringer }

type outer struct {
	inner
	mode fs.FileMode
}

func (m modeName) String() string { return fs.FileMode(m).String() }

type modeName fs.FileMode

func describe(m fs.FileMode, err error) (fs.FileMode, bool) {
	var pe *fs.PathError
	return m | fs.ModeDir, errors.As(err, &pe) || errors.Is(err, fs.ErrNotExist)
}

func kind(x any) string {
	switch t := x.(type) {
	case fs.FileMode:
		return "mode " + t.String()
	case *fs.PathError:
		return "path error " + t.Op
	case color.RGBA:
		return fmt.Sprint("rgba ", t.R)
	case *atomic.Int64:
		return fmt.Sprint("int64 ", t.Load())
	}
	return "other"
}

func main() {
	var a App
	a.mode = fs.ModePerm
	buf := (*store)(&a)
	buf.WriteString("written")
	fmt.Println("01", buf.String(), a.mode, a.info == nil)

	var c Counter
	c.n.Add(3)
	m := fs.ModeSymlink
	c.p.Store(&m)
	(*counter)(&c).RLock()
	(*counter)(&c).RUnlock()
	fmt.Println("02", c.n.Load(), *c.p.Load())

	p := Pic{Rectangle: image.Rect(0, 0, 2, 3), c: color.RGBA{R: 9}, m: map[color.RGBA]fs.FileMode{{R: 1}: fs.ModeDir}}
	p.cs = append(p.cs, color.Gray{Y: 4}, p.c)
	fmt.Println("03", pic(p).Dx(), pic(p).Dy(), p.c.R, len(p.cs), p.m[color.RGBA{R: 1}])

	mh := ModeHolder{v: fs.ModeNamedPipe}
	fmt.Println("04", mh.v, fs.ValidPath("a/b"), fs.ValidPath("../a"))

	o := outer{inner{modeName(fs.ModeSocket)}, fs.ModeDevice}
	fmt.Println("05", o.String(), o.mode)

	mode, found := describe(0o644, &fs.PathError{Op: "open", Path: "p", Err: fs.ErrNotExist})
	fmt.Println("06", mode, found)

	var n atomic.Int64
	n.Store(7)
	fmt.Println("07", kind(mode), kind(&fs.PathError{Op: "stat"}), kind(color.RGBA{R: 5}), kind(&n), kind(1))

	modes := []fs.FileMode{fs.ModeDir, fs.ModeAppend}
	byMode := map[fs.FileMode]color.Color{fs.ModeDir: color.Gray{Y: 1}}
	walk := func(d fs.DirEntry, err error) error { return fs.SkipDir }
	fmt.Println("08", modes, len(byMode), walk(nil, nil) == fs.SkipDir, fs.FileMode(1<<31) == fs.ModeDir)
	fmt.Println("09", other())
}
