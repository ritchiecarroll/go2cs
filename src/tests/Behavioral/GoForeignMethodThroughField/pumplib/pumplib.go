// Package pumplib holds the types whose methods the program starts as goroutines.
package pumplib

type Pump struct {
	N    int
	Done chan int
}

func (p *Pump) Stop() { p.N++; p.Done <- p.N }

func (p *Pump) StopN(n int) { p.N += n; p.Done <- p.N }

func (p *Pump) Halt() bool { p.N += 100; p.Done <- p.N; return true }

func (p *Pump) HaltN(n int) bool { p.N += 100 * n; p.Done <- p.N; return true }

type Outer struct{ In Pump }

type Box[T any] struct {
	V    T
	Done chan T
}

func (b *Box[T]) Put(v T) { b.V = v; b.Done <- v }
