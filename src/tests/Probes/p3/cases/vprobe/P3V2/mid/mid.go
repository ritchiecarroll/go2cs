// Package mid declares value types of several kinds and makes the same calls as the program.
package mid

import (
	"fmt"

	"go2cs/P3V2/lib"
)

type F float64

func (f F) String() string { return fmt.Sprint("F", float64(f)) }

type Arr [2]int

func (a Arr) String() string { return fmt.Sprint("A", a[0], a[1]) }

type St struct {
	N    int
	Tags [2]string
}

func (s St) String() string { return fmt.Sprint("S", s.N, s.Tags[0]) }

type Str string

func (s Str) String() string { return "str:" + string(s) }

type Ptr struct{ N int }

func (p *Ptr) String() string { return fmt.Sprint("P", p.N) }

func KeyF() any   { return lib.Key(F(1.5)) }
func KeyArr() any { return lib.Key(Arr{1, 2}) }
func KeySt() any  { return lib.Key(St{1, [2]string{"a", "b"}}) }

func Pass[K lib.Keyed](k K) any { return lib.Key(k) }
func Zero[K lib.Keyed](k K) any { return lib.ZeroVia(k) }
