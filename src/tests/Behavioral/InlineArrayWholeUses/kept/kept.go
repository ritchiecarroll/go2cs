// Package kept makes a pointer to an array from an array's address, or from a slice of it, where neither is in sight of the
// other. The pointer is Go's own: read whole, stored whole, ranged, sliced and boxed.
package kept

import (
	"fmt"
	"unsafe"
)

type rec struct {
	Id uint32
	A  [4]uint32
}

// at has the struct converted whole, as one that is read over raw memory is.
func at(b []byte) *rec { return (*rec)(unsafe.Pointer(&b[0])) }

func ofSlice(s []uint32) *[4]uint32         { return (*[4]uint32)(s) }
func ofPointer(p unsafe.Pointer) *[4]uint32 { return (*[4]uint32)(p) }
func ofElement(p *uint32) *[4]uint32        { return (*[4]uint32)(unsafe.Pointer(p)) }

func use(name string, p *[4]uint32, r *rec) {
	p[2] = 5
	fmt.Println(name, p[2], r.A[2], len(p), *p, p)
	*p = [4]uint32{1, 2, 3, 4}
	total := uint32(0)

	for _, v := range p {
		total += v
	}

	s := p[1:]
	s[0] = 9
	fmt.Println(name, total, s, r.A, *any(p).(*[4]uint32), unsafe.Pointer(p) == unsafe.Pointer(&r.A))
}

func Run() {
	_ = at
	rs := make([]rec, 4)
	use("slice", ofSlice(rs[1].A[:]), &rs[1])
	use("pointer", ofPointer(unsafe.Pointer(&rs[2].A)), &rs[2])
	use("element", ofElement(&rs[3].A[0]), &rs[3])

	r := new(rec)
	use("new", ofPointer(unsafe.Pointer(&r.A)), r)
	fmt.Println(rs)
}
