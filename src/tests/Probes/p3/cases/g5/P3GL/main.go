package main

import (
	"fmt"
	"hash/fnv"
	"path/filepath"
	"sync/atomic"
)

type namer interface{ Name() string }

// Each type has the name of a namespace the program reaches: go.hash, go.path, go.sync.
type hash struct{ n int }
type path []string
type sync int

func (h *hash) Name() string { h.n++; return fmt.Sprint("hash ", h.n) }
func (p path) Name() string  { return "path " + filepath.Join(p...) }
func (s sync) Name() string  { return fmt.Sprint("sync ", int(s)) }

type plainHash struct{ n int }

type report struct{ name string }

// A method named like the function plain moves every method of report into a holder class.
func (r *report) plain() string { return r.name + ":method" }

// Records a method of report adds, each naming a type the holder cannot name bare.
func (r *report) pointer() namer   { return &hash{len(r.name)} }
func (r *report) value() namer     { return path{r.name, "x"} }
func (r *report) number() namer    { return sync(len(r.name)) }
func (r *report) convert() hash    { return hash(plainHash{len(r.name)}) }
func (r *report) numeric() float64 { return float64(sync(3)) + float64(len(r.name)) }
func (r *report) asAny() any       { return sync(7) }
func (r *report) field() int {
	h := &hash{4}
	h.n += 2
	return h.n
}

func plain() string { return "plain" }

// The same pair in a function, which stands in the package class.
func pathNamer(p path) namer { return p }

func main() {
	sum := fnv.New32a()
	sum.Write([]byte("x"))
	var c atomic.Int32
	c.Add(2)
	r := &report{"rep"}
	fmt.Println(plain(), r.plain(), sum.Sum32(), c.Load())
	fmt.Println(r.pointer().Name(), r.value().Name(), r.number().Name(), r.convert().n, r.numeric(), r.field())
	fmt.Printf("%T %v %s\n", r.asAny(), r.asAny(), pathNamer(path{"p"}).Name())
	if n, ok := r.asAny().(namer); ok {
		fmt.Println("asserted", n.Name())
	}
}
