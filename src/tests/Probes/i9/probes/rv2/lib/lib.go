package lib

import (
	"rvtwo/lib/internal/deep"
	"sync"
	"time"
)

type hidden struct{ N int }

func (h *hidden) Add(i int) { h.N += i }

type base struct {
	Port int
	Host string
}

func (b base) Addr() string { return b.Host }

type Opt func(int) int
type Kind int
type T struct {
	base
	sync.Mutex
	*deep.Core
	H     hidden
	Arr   [3]hidden
	Fn    Opt
	K     Kind
	When  time.Duration
	Cb    interface{ Addr() string }
	P     *hidden
	Extra map[Kind]hidden
	priv  int
}
type Over T
type Gen[K comparable, V any] struct {
	Key  K
	Vals []V
	M    map[K]V
	Next *Gen[K, V]
}
type Alias = T
type Num struct{ X, Y float64 }
type Over2 Num

func New() *T {
	return &T{base: base{80, "h"}, Core: &deep.Core{Level: 1}, H: hidden{1}, Fn: func(i int) int { return i + 1 }, K: 3, When: time.Second, P: &hidden{5}, Extra: map[Kind]hidden{1: {2}}, priv: 1}
}
