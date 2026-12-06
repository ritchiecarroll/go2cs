// ZeroSizeEmbedPtrMethods guards a ZERO-SIZE struct with POINTER-receiver methods embedded by value beside a
// non-zero field. The zero-size layout arc lays such a struct out at Go's offsets and declares the zero-size embed
// readonly (its one C# byte overlays the neighbour), and the promoted forwarders called the pointer methods through
// a ref to that readonly field: CS0192. json-iterator's numeric Any types (`int32Any struct{ baseAny; val int32 }`
// with methods on *baseAny) and the noCopy pattern (`type noCopy struct{}` with Lock/Unlock on *noCopy).
package main

import (
	"fmt"
	"sync"
)

type Any interface {
	Size() int
	LastError() error
	ToInt32() int32
}

type baseAny struct{}

func (a *baseAny) Size() int        { return 0 }
func (a *baseAny) LastError() error { return nil }

// Reset is Go-legal and writes the whole zero-size value: nothing at all.
func (a *baseAny) Reset() { *a = baseAny{} }

type int32Any struct {
	baseAny
	val int32
}

func (a *int32Any) ToInt32() int32 { return a.val }

type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type counter struct {
	noCopy
	n uint64
}

// deep reaches the zero-size embed through an intermediate value embed.
type deep struct {
	int32Any
	tag uint16
}

func main() {
	v := int32Any{val: 42}
	v.Reset()

	fmt.Println("value:", v.Size(), v.LastError() == nil, v.ToInt32(), v.baseAny.Size())

	p := &int32Any{val: 7}
	p.Reset()

	var a Any = p
	fmt.Println("pointer:", p.Size(), a.Size(), a.ToInt32(), a.LastError() == nil)

	c := counter{n: 3}
	c.Lock()
	c.n++
	c.Unlock()

	var l sync.Locker = &c
	l.Lock()
	c.n++
	l.Unlock()
	fmt.Println("noCopy:", c.n)

	d := deep{int32Any{val: 9}, 2}
	d.Reset()

	var da Any = &d
	fmt.Println("deep:", d.Size(), da.Size(), da.ToInt32(), d.tag, d.val)

	_, valueIsAny := any(v).(Any)
	_, valueIsLocker := any(counter{}).(sync.Locker)
	_, deepPtrIsLocker := any(&d).(sync.Locker)
	fmt.Println("sets:", valueIsAny, valueIsLocker, deepPtrIsLocker)
}
