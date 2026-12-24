// Package errsink has an interface with Backend's method at one type, and does not know Backend.
package errsink

import (
	"context"
	"fmt"
)

type Interface interface{ Put(context.Context, error) }

type Nop struct{}

func (Nop) Put(context.Context, error) {}

func NewNop() Interface { return Nop{} }

type printer struct{ n int }

func NewPrinter() Interface { return &printer{} }

func (p *printer) Put(_ context.Context, err error) { p.n++; fmt.Println("err", p.n, err) }
