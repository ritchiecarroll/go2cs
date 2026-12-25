package r12genericok

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type T struct{ n int }

type Ptr[E any] struct{ v *E }

func (p *Ptr[E]) Store(e *E) { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p.v)), unsafe.Pointer(e)) }
func (p *Ptr[E]) Load() *E   { return (*E)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p.v)))) }
func (p *Ptr[E]) CAS(a, b *E) bool {
	return atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&p.v)), unsafe.Pointer(a), unsafe.Pointer(b))
}

func Run() string {
	var p Ptr[T]
	a := &T{4}
	p.Store(a)
	x := p.CAS(nil, a)
	y := p.CAS(a, &T{5})
	return fmt.Sprint(p.Load().n, x, y)
}
