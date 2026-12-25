package main

import (
	"fmt"
	"hash/fnv"
	"log/slog"
	"os"
	"path/filepath"
	"text/tabwriter"
)

type namer interface{ Name() string }

// Each type has the name of a namespace the program reaches: go.hash, go.path, go.text, go.log.
type hash [4]byte
type path []string
type text string
type log struct{ lines int }

func (h hash) Name() string   { return fmt.Sprintf("hash %x", h[:]) }
func (p path) Name() string   { return "path " + filepath.Join(p...) }
func (t text) Name() string   { return "text " + string(t) }
func (l *log) Name() string   { l.lines++; return fmt.Sprint("log ", l.lines) }
func (h hash) String() string { return h.Name() }

// Records made inside methods only.
func (h hash) asNamer() namer           { return h }
func (h hash) asStringer() fmt.Stringer { return h }
func (p path) asNamer() namer           { return p }
func (t text) asNamer() namer           { return t }
func (l *log) asNamer() namer           { return l }
func (t text) grow() text               { return text(string(t) + "!") }
func (p path) both() (namer, any)       { return p, p }
func (h hash) list() []namer            { return []namer{h, hash{9}} }

// The same pair in a function too.
func textNamer(t text) namer { return t }
func hashAny(h hash) any     { return h }

func main() {
	sum := fnv.New32a()
	sum.Write([]byte("go2cs"))
	var h hash
	copy(h[:], sum.Sum(nil))
	p := path{"a", "b"}
	t := text("t")
	l := &log{}
	slog.SetLogLoggerLevel(slog.LevelError)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 1, ' ', 0)
	for _, n := range []namer{h.asNamer(), p.asNamer(), t.asNamer(), l.asNamer(), textNamer(t.grow())} {
		fmt.Fprintf(w, "%T\t%s\n", n, n.Name())
	}
	w.Flush()
	a, b := p.both()
	fmt.Println(a.Name(), b, h.asStringer(), hashAny(h), len(h.list()), h.list()[1].Name())
	if v, ok := hashAny(h).(namer); ok {
		fmt.Println("asserted", v.Name())
	}
	switch v := any(t).(type) {
	case namer:
		fmt.Println("switched", v.Name())
	}
}
