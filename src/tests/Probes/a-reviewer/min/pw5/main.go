// protobuf's other ways to a field: atomic loads and stores of a pointer word, the data word of an interface,
// reflect's Pointer and UnsafePointer, and presence words.
package main

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) IsNil() bool             { return p.p == nil }
func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Int32Ptr() **int32       { return (**int32)(p.p) }
func (p pointer) AtomicGetPointer() pointer {
	return pointer{p: atomic.LoadPointer((*unsafe.Pointer)(p.p))}
}
func (p pointer) AtomicSetPointer(v pointer) { atomic.StorePointer((*unsafe.Pointer)(p.p), v.p) }
func (p pointer) AtomicSetNilPointer() {
	atomic.StorePointer((*unsafe.Pointer)(p.p), unsafe.Pointer(nil))
}
func (p pointer) AtomicSetPointerIfNil(v pointer) pointer {
	if atomic.CompareAndSwapPointer((*unsafe.Pointer)(p.p), unsafe.Pointer(nil), v.p) {
		return v
	}
	return pointer{p: atomic.LoadPointer((*unsafe.Pointer)(p.p))}
}
func (p pointer) PresenceInfo() *uint32 { return (*uint32)(p.p) }

func pointerOfValue(v reflect.Value) pointer { return pointer{p: unsafe.Pointer(v.Pointer())} }

func pointerOfIface(v any) pointer {
	type ifaceHeader struct {
		Type unsafe.Pointer
		Data unsafe.Pointer
	}
	return pointer{p: (*ifaceHeader)(unsafe.Pointer(&v)).Data}
}

type Enum int32
type sub struct{ id int64 }
type msg struct {
	presence uint32
	state    int32
	e        *Enum
	lazy     *sub
	count    Enum
}

func off(name string) uintptr {
	f, _ := reflect.TypeOf(msg{}).FieldByName(name)
	return f.Offset
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	x := &msg{}
	p := pointer{unsafe.Pointer(x)}
	try("01 atomic pointer word", func() {
		f := p.Apply(off("lazy"))
		fmt.Println("01", f.AtomicGetPointer().IsNil())
		s1, s2 := &sub{1}, &sub{2}
		got := f.AtomicSetPointerIfNil(pointer{unsafe.Pointer(s1)})
		fmt.Println("01", x.lazy.id, (*sub)(got.p) == s1)
		got = f.AtomicSetPointerIfNil(pointer{unsafe.Pointer(s2)})
		fmt.Println("01", x.lazy.id, (*sub)(got.p) == s1)
		f.AtomicSetPointer(pointer{unsafe.Pointer(s2)})
		fmt.Println("01", x.lazy.id, (*sub)(f.AtomicGetPointer().p) == s2)
		x.lazy = s1
		fmt.Println("01", (*sub)(f.AtomicGetPointer().p).id)
		f.AtomicSetNilPointer()
		fmt.Println("01", x.lazy == nil, f.AtomicGetPointer().IsNil())
	})
	try("02 presence words", func() {
		pr := p.Apply(off("presence")).PresenceInfo()
		atomic.OrUint32(pr, 1<<3)
		atomic.AddUint32(pr, 1)
		*pr |= 1 << 5
		st := (*int32)(p.Apply(off("state")).p)
		atomic.StoreInt32(st, 7)
		atomic.CompareAndSwapInt32(st, 7, 8)
		cn := (*int32)(p.Apply(off("count")).p)
		atomic.AddInt32(cn, 5)
		x.count++
		fmt.Println("02", x.presence, atomic.LoadUint32(pr), x.state, x.count, atomic.LoadInt32(cn))
	})
	try("03 the data word of an interface", func() {
		q := pointerOfIface(x)
		fmt.Println("03", q.p == unsafe.Pointer(x), q.p == p.p)
		v := int32(31)
		*q.Apply(off("e")).Int32Ptr() = &v
		fmt.Println("03", *x.e)
		var i any = x
		r := pointerOfIface(i)
		**r.Apply(off("e")).Int32Ptr() = 32
		fmt.Println("03", *x.e, v)
		var none any
		fmt.Println("03", pointerOfIface(none).IsNil(), pointerOfIface((*msg)(nil)).IsNil())
	})
	try("04 reflect's pointer", func() {
		q := pointerOfValue(reflect.ValueOf(x))
		u := pointer{reflect.ValueOf(x).UnsafePointer()}
		fmt.Println("04", q.p == unsafe.Pointer(x), u.p == unsafe.Pointer(x))
		v := int32(41)
		*q.Apply(off("e")).Int32Ptr() = &v
		**u.Apply(off("e")).Int32Ptr() += 1
		fmt.Println("04", *x.e, v)
		fv := reflect.ValueOf(x).Elem().FieldByName("e")
		w := pointer{unsafe.Pointer(fv.UnsafeAddr())}
		*w.Int32Ptr() = nil
		fmt.Println("04", x.e == nil)
	})
	try("05 many goroutines on one lazy field", func() {
		y := &msg{}
		f := pointer{unsafe.Pointer(y)}.Apply(off("lazy"))
		var wg sync.WaitGroup
		wins := int32(0)
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				mine := &sub{int64(i)}
				if got := f.AtomicSetPointerIfNil(pointer{unsafe.Pointer(mine)}); (*sub)(got.p) == mine {
					atomic.AddInt32(&wins, 1)
				}
			}()
		}
		wg.Wait()
		fmt.Println("05", wins, y.lazy != nil, (*sub)(f.AtomicGetPointer().p) == y.lazy)
	})
}
