// Repeated fields read through a pointer to another slice type, the way protobuf's pointer type does, with
// collections and goroutines between; first words of every field kind; reflect.NewAt over a field.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) IsNil() bool             { return p.p == nil }
func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }
func (p pointer) SetPointer(v pointer)    { *(*unsafe.Pointer)(p.p) = v.p }
func (p pointer) Int32Slice() *[]int32    { return (*[]int32)(p.p) }
func (p pointer) Int64Slice() *[]int64    { return (*[]int64)(p.p) }
func (p pointer) StringSlice() *[]string  { return (*[]string)(p.p) }
func (p pointer) Bytes() *[]byte          { return (*[]byte)(p.p) }
func (p pointer) BytesSlice() *[][]byte   { return (*[][]byte)(p.p) }
func (p pointer) PointerSlice() []pointer { return *(*[]pointer)(p.p) }
func (p pointer) AppendPointerSlice(v pointer) {
	*(*[]pointer)(p.p) = append(*(*[]pointer)(p.p), v)
}
func (p pointer) AsValueOf(t reflect.Type) reflect.Value { return reflect.NewAt(t, p.p) }

type Enum int32
type Dur int64
type Name string
type Blob []byte

type sub struct {
	id   int64
	kids []*sub
}

type msg struct {
	n     int64
	es    []Enum
	ds    []Dur
	names []Name
	blob  Blob
	raw   []byte
	blobs []Blob
	subs  []*sub
	one   *sub
	ints  []int32
	str   string
	m     map[string]int
	fn    func() int
	ch    chan int
	i     any
	arr   [2][]Enum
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
	try("01 enums as int32", func() {
		sp := p.Apply(off("es")).Int32Slice()
		fmt.Println("01", *sp == nil, len(*sp), cap(*sp))
		*sp = append(*sp, 1)
		*sp = append(*sp, 2, 3)
		*sp = append(*sp, []int32{4, 5}...)
		fmt.Println("01", x.es, len(*sp), (*sp)[4], fmt.Sprintf("%T", x.es))
		x.es = append(x.es, 6)
		fmt.Println("01", *sp, len(*sp))
		sum := int32(0)
		for _, v := range *sp {
			sum += v
		}
		*sp = (*sp)[1:3]
		fmt.Println("01", sum, x.es, len(x.es))
		*sp = make([]int32, 2, 8)
		fmt.Println("01", x.es, cap(x.es))
		*sp = nil
		fmt.Println("01", x.es == nil, *sp == nil)
	})
	try("02 an element stored through the view", func() {
		x.es = []Enum{1, 2, 3}
		sp := p.Apply(off("es")).Int32Slice()
		(*sp)[0] = 10
		s := *sp
		s[1] = 20
		x.es[2] = 30
		fmt.Println("02", x.es, *sp, s)
	})
	try("03 copy into the view", func() {
		x.es = []Enum{1, 2, 3}
		sp := p.Apply(off("es")).Int32Slice()
		n := copy(*sp, []int32{7, 8})
		fmt.Println("03", n, x.es, *sp)
	})
	try("04 durations, names, bytes", func() {
		dp := p.Apply(off("ds")).Int64Slice()
		*dp = append(*dp, 1<<40, 2)
		np := p.Apply(off("names")).StringSlice()
		*np = append(*np, "a", "b")
		bp := p.Apply(off("blob")).Bytes()
		*bp = append(*bp, 1, 2)
		*bp = append((*bp)[:0], "xyz"...)
		rp := p.Apply(off("raw")).Bytes()
		*rp = append(*rp, 9)
		bs := p.Apply(off("blobs")).BytesSlice()
		*bs = append(*bs, []byte{1}, nil, []byte("b"))
		fmt.Println("04", x.ds, x.names, x.blob, string(x.blob), x.raw, x.blobs, len(x.blobs), x.blobs[1] == nil)
		fmt.Println("04", len(*dp), (*np)[1], string(*bp), len(*bs), string((*bs)[2]))
	})
	try("05 an element of a byte slice", func() {
		x.blob = Blob("abc")
		bp := p.Apply(off("blob")).Bytes()
		(*bp)[0] = 'X'
		b := *bp
		b[1] = 'Y'
		fmt.Println("05", string(x.blob), string(*bp))
	})
	try("06 messages", func() {
		f := p.Apply(off("subs"))
		for i := 0; i < 5; i++ {
			f.AppendPointerSlice(pointer{unsafe.Pointer(&sub{id: int64(i)})})
		}
		s := f.PointerSlice()
		x.subs = append(x.subs, &sub{id: 50})
		fmt.Println("06", len(s), len(f.PointerSlice()), len(x.subs), (*sub)(s[4].p) == x.subs[4], (*sub)(f.PointerSlice()[5].p).id)
		sp := (*[]pointer)(f.p)
		*sp = (*sp)[:2]
		fmt.Println("06", len(x.subs), x.subs[1].id, cap(x.subs) >= 2)
		*sp = append(*sp, s[4:]...)
		fmt.Println("06", len(x.subs), x.subs[2].id)
		kid := pointer{unsafe.Pointer(x.subs[0])}.Apply(unsafe.Offsetof(x.subs[0].kids))
		kid.AppendPointerSlice(pointer{unsafe.Pointer(x.subs[1])})
		kid.AppendPointerSlice(pointer{unsafe.Pointer(x.subs[0])})
		fmt.Println("06", len(x.subs[0].kids), x.subs[0].kids[0].id, x.subs[0].kids[1] == x.subs[0])
		*sp = nil
		fmt.Println("06", x.subs == nil, len(f.PointerSlice()))
	})
	try("07 one message", func() {
		f := p.Apply(off("one"))
		fmt.Println("07", f.Elem().IsNil())
		f.SetPointer(pointer{unsafe.Pointer(&sub{id: 7})})
		fmt.Println("07", x.one.id, f.Elem().IsNil(), (*sub)(f.Elem().p) == x.one)
		x.one = &sub{id: 8}
		fmt.Println("07", (*sub)(f.Elem().p).id)
		f.SetPointer(pointer{})
		fmt.Println("07", x.one == nil)
	})
	try("08 first words", func() {
		y := &msg{ints: []int32{7, 8}, str: "hey", es: []Enum{}, names: []Name{"n"}, m: map[string]int{}, fn: func() int { return 1 }, ch: make(chan int), one: &sub{}}
		q := pointer{unsafe.Pointer(y)}
		for _, n := range []string{"ints", "str", "es", "names", "blob", "raw", "subs", "one"} {
			try("08 "+n, func() { fmt.Println("08", n, p.Apply(off(n)).Elem().IsNil(), q.Apply(off(n)).Elem().IsNil()) })
		}
		for _, n := range []string{"m", "fn", "ch", "i"} {
			try("08 "+n, func() { fmt.Println("08", n, p.Apply(off(n)).Elem().IsNil(), q.Apply(off(n)).Elem().IsNil()) })
		}
	})
	try("09 reflect.NewAt over a field", func() {
		x.es = []Enum{1}
		v := p.Apply(off("es")).AsValueOf(reflect.TypeOf([]Enum(nil))).Elem()
		v.Set(reflect.Append(v, reflect.ValueOf(Enum(2))))
		n := p.Apply(off("n")).AsValueOf(reflect.TypeOf(int64(0))).Elem()
		n.SetInt(99)
		s := p.Apply(off("str")).AsValueOf(reflect.TypeOf("")).Elem()
		s.SetString("set")
		fmt.Println("09", x.es, x.n, x.str, v.Len(), v.Type())
	})
	try("10 an array of slices", func() {
		o := off("arr") + unsafe.Sizeof(x.arr[0])
		sp := p.Apply(o).Int32Slice()
		*sp = append(*sp, 4, 5)
		fmt.Println("10", x.arr[0] == nil, x.arr[1], p.Apply(off("arr")).Elem().IsNil(), p.Apply(o).Elem().IsNil())
	})
	try("11 goroutines and collections", func() {
		const workers, each = 8, 400
		ms := make([]*msg, workers)
		var wg sync.WaitGroup
		for w := range ms {
			ms[w] = &msg{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				q := pointer{unsafe.Pointer(ms[w])}
				for i := 0; i < each; i++ {
					q.Apply(off("subs")).AppendPointerSlice(pointer{unsafe.Pointer(&sub{id: int64(w*1000 + i)})})
					sp := q.Apply(off("es")).Int32Slice()
					*sp = append(*sp, int32(i))
					bp := q.Apply(off("blob")).Bytes()
					*bp = append(*bp, byte(i))
					if i%100 == 0 {
						runtime.GC()
					}
				}
			}()
		}
		wg.Wait()
		runtime.GC()
		total, enums, bytes := int64(0), 0, 0
		for _, m := range ms {
			for _, s := range (pointer{unsafe.Pointer(m)}).Apply(off("subs")).PointerSlice() {
				total += (*sub)(s.p).id
			}
			for _, e := range m.es {
				enums += int(e)
			}
			bytes += len(m.blob)
		}
		fmt.Println("11", total, enums, bytes, len(ms[7].subs), ms[7].subs[399].id)
	})
}
