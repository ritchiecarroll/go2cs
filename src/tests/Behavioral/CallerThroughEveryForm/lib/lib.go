package lib

import (
	"fmt"
	"runtime"
	"strings"
)

// Seen counts the callers that each shape reported.
var Seen = map[string]map[string]int{}
var Shape string

func note(pc uintptr, file string, line int, ok bool) {
	name := "?"
	if f := runtime.FuncForPC(pc); f != nil {
		name = f.Name()
	}
	k := fmt.Sprintf("%s %s:%d %v", name, file[strings.LastIndex(file, "/")+1:], line, ok)
	if Seen[Shape] == nil {
		Seen[Shape] = map[string]int{}
	}
	Seen[Shape][k]++
}

type Sink interface{ Info(msg string) int }
type Multi interface {
	Infof(format string, args ...any) int
}
type Deep interface{ Outer(msg string) int }

// Ref is used through its pointer, without its address being kept.
type Ref struct{ n int }

func (r *Ref) Info(msg string) int { note(runtime.Caller(1)); r.n += len(msg); return r.n }
func (r *Ref) Infof(format string, args ...any) int {
	note(runtime.Caller(1))
	r.n += len(args)
	return r.n
}
func (r *Ref) Outer(msg string) int { return r.inner(msg) + 1 }
func (r *Ref) inner(msg string) int { note(runtime.Caller(2)); return len(msg) }

// Box keeps its own address, so its methods take the pointer itself.
type Box struct {
	n    int
	self *Box
	pn   *int
}

func (b *Box) Info(msg string) int {
	b.self = b
	b.pn = &b.n
	note(runtime.Caller(1))
	*b.pn += len(msg)
	return b.n
}
func (b *Box) Infof(format string, args ...any) int {
	b.self = b
	b.pn = &b.n
	note(runtime.Caller(1))
	return len(args)
}
func (b *Box) Outer(msg string) int { b.self = b; b.pn = &b.n; return b.inner(msg) + 1 }
func (b *Box) inner(msg string) int { b.pn = &b.n; note(runtime.Caller(2)); return len(msg) }

// Val has value receivers.
type Val struct{ n int }

func (v Val) Info(msg string) int                  { note(runtime.Caller(1)); return v.n + len(msg) }
func (v Val) Infof(format string, args ...any) int { note(runtime.Caller(1)); return v.n + len(args) }
func (v Val) Outer(msg string) int                 { return v.inner(msg) + 1 }
func (v Val) inner(msg string) int                 { note(runtime.Caller(2)); return len(msg) }

// Fn is a func type with a method, Str a defined string.
type Fn func(string) int

func (f Fn) Info(msg string) int { note(runtime.Caller(1)); return f(msg) }

type Str string

func (s Str) Info(msg string) int { note(runtime.Caller(1)); return len(s) + len(msg) }

// Gen is generic.
type Gen[T any] struct {
	v T
	n int
}

func (g *Gen[T]) Info(msg string) int { note(runtime.Caller(1)); g.n++; return g.n }

// Emb promotes, EmbP promotes through a pointer.
type Emb struct {
	Ref
	x int
}
type EmbP struct{ *Box }
type EmbI struct{ Sink }

// Front stands before a sink, as a logger before its core.
type Front struct{ s Sink }

func (f *Front) Info(msg string) int {
	if f.s == nil {
		return 0
	}
	return f.s.Info(msg) + 1
}

// Hidden makes the interface values in this package.
func Hidden() []Sink {
	return []Sink{&Ref{}, &Box{}, Val{}, &Val{}, Fn(func(s string) int { return len(s) }), Str("x"), &Gen[int]{}, &Gen[string]{}, &Emb{}, &EmbP{&Box{}}, EmbI{&Ref{}}}
}
func HiddenMulti() []Multi { return []Multi{&Ref{}, &Box{}, Val{}, &Val{}} }
func HiddenDeep() []Deep   { return []Deep{&Ref{}, &Box{}, Val{}, &Val{}} }

// The same calls from this package's own small functions.
func OwnSink(s Sink) int     { n := s.Info("own"); return n + 1 }
func OwnMulti(s Multi) int   { n := s.Infof("own", 1, 2); return n + 1 }
func OwnDeep(s Deep) int     { n := s.Outer("own"); return n + 1 }
func OwnRef(r *Ref) int      { n := r.Info("own"); return n + 1 }
func OwnBox(b *Box) int      { n := b.Info("own"); return n + 1 }
func OwnVal(v Val) int       { n := v.Info("own"); return n + 1 }
func OwnValP(v *Val) int     { n := v.Info("own"); return n + 1 }
func OwnGen(g *Gen[int]) int { n := g.Info("own"); return n + 1 }
