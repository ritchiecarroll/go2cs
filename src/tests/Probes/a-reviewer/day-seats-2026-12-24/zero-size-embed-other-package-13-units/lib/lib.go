// Package lib holds the zero-size types that package main embeds.
package lib

type Log struct{ Lines []string }

type Applier interface{ Apply(*Log) }

type Empty struct{}

func (e *Empty) Apply(l *Log) { l.Lines = append(l.Lines, "empty") }
func (e Empty) Kind() string  { return "empty" }

type Blank struct{ _ struct{} }

func (b *Blank) Apply(l *Log) { l.Lines = append(l.Lines, "blank") }

type BlankWide struct {
	_ int32
	_ int32
}

func (b *BlankWide) Apply(l *Log) { l.Lines = append(l.Lines, "blankwide") }

type ZeroArr struct{ a [0]int64 }

func (z *ZeroArr) Apply(l *Log) { l.Lines = append(l.Lines, "zeroarr") }
func (z *ZeroArr) Len() int     { return len(z.a) }

type Second struct{}

func (s *Second) Mark(l *Log) { l.Lines = append(l.Lines, "second") }

type Full struct{ N int }

func (f *Full) Bump() int { f.N++; return f.N }

type Keeper struct{}

var kept *Keeper

func (k *Keeper) Keep() *Keeper       { kept = k; return k }
func (k *Keeper) IsKept() bool        { return kept == k }
func (k *Keeper) Same(o *Keeper) bool { return k == o }

type Many struct{}

func (m *Many) Two(a int, b string) (int, string) { return a + 1, b + "!" }
func (m *Many) Var(xs ...int) int                 { return len(xs) }
func (m *Many) None()                             {}
