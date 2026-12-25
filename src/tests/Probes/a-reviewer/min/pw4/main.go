// The same shapes with no unsafe.Pointer conversion in the package: nothing should change for this program.
package main

import (
	"fmt"
	"unsafe"
)

type Enum int32
type sub struct{ id int64 }
type msg struct {
	e    *Enum
	pi   *int32
	ints []int32
	subs []*sub
	raw  []byte
}

func set(vp **int32, v int32)   { *vp = &v }
func swap(a, b **int32)         { *a, *b = *b, *a }
func add(sp *[]int32, v int32)  { *sp = append(*sp, v) }
func addSub(sp *[]*sub, s *sub) { *sp = append(*sp, s) }
func grow(bp *[]byte)           { *bp = append((*bp)[:0], "xyz"...) }

func main() {
	x := &msg{}
	var other *int32
	set(&x.pi, 1)
	set(&other, 2)
	swap(&x.pi, &other)
	vp := &x.pi
	*vp, other = other, *vp
	**vp++
	add(&x.ints, 3)
	sp := &x.ints
	*sp = append(*sp, 4, 5)
	(*sp)[0] = 30
	for _, *vp = range []*int32{other} {
	}
	addSub(&x.subs, &sub{6})
	ssp := &x.subs
	*ssp = append(*ssp, &sub{7})
	(*ssp)[0] = &sub{60}
	grow(&x.raw)
	e := Enum(8)
	x.e = &e
	ep := &x.e
	*ep = new(Enum)
	fmt.Println(*x.pi, *other, x.ints, len(x.subs), x.subs[0].id, string(x.raw), *x.e, unsafe.Sizeof(*x) > 0)
}
