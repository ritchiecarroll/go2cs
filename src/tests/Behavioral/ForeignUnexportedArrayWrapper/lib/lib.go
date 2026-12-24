package lib

import "ForeignUnexportedArrayWrapper/common"

type Vec [3]common.Poly

func (v *Vec) Set(x int16) { v[1].Set(x) }

type Key struct{ sh Vec }

type Pub struct {
	rho [32]byte
	th  Vec
	at  [2]Vec
}

func (k *Key) Set(x int16) { k.sh.Set(x) }

func (k *Key) Sum() int16 { return k.sh[1][1] }

func (k *Pub) Set(x int16) { k.th.Set(x); k.at[1].Set(x + 1); k.rho[3] = byte(x) }

func (k *Pub) Sum() int { return int(k.th[1][1]) + int(k.at[1][1][1])*100 + int(k.rho[3])*10000 }

type Mid Pub

func (m *Mid) First() (byte, int) { return m.rho[0], len(m.rho) + len(m.at) }

type inner struct{ b [2]int }

type Emb struct {
	inner
	n int
}

func (e *Emb) Set(v int) { e.b[1] = v; e.n++ }

func (e Emb) Sum() int { return e.b[1] + e.n }

type Gen[T any] struct{ a [2]T }

func (g *Gen[T]) Set(v T) { g.a[1] = v }

func (g Gen[T]) Get() (T, int) { return g.a[1], len(g.a) }
