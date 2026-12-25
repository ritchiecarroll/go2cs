package r11generic

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type T struct{ n int }

func put[P any](s *P, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(s)) = w }

type Ptr[E any] struct{ v *E }

func (p *Ptr[E]) Store(e *E) { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p.v)), unsafe.Pointer(e)) }
func (p *Ptr[E]) Load() *E   { return (*E)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p.v)))) }

func Run() string {
	var p Ptr[T]
	p.Store(&T{4})
	return fmt.Sprint(p.Load().n)
}
