// What the views cost: the same loop through the field and through the view. Times go to the last line only.
package main

import (
	"fmt"
	"time"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }
type Enum int32
type sub struct{ id int64 }
type msg struct {
	e    *Enum
	subs []*sub
	es   []Enum
}

func main() {
	const n = 300000
	x := &msg{}
	t0 := time.Now()
	sum := int64(0)
	for i := 0; i < n; i++ {
		e := Enum(i)
		x.e = &e
		sum += int64(*x.e)
	}
	t1 := time.Now()
	vp := (**int32)(unsafe.Pointer(&x.e))
	for i := 0; i < n; i++ {
		v := int32(i)
		*vp = &v
		sum += int64(**vp)
	}
	t2 := time.Now()
	for i := 0; i < n; i++ {
		x.subs = append(x.subs, &sub{int64(i)})
	}
	t3 := time.Now()
	y := &msg{}
	sp := (*[]pointer)(unsafe.Pointer(&y.subs))
	for i := 0; i < n; i++ {
		*sp = append(*sp, pointer{unsafe.Pointer(&sub{int64(i)})})
	}
	t4 := time.Now()
	for _, s := range *sp {
		sum += (*sub)(s.p).id
	}
	t5 := time.Now()
	ep := (*[]int32)(unsafe.Pointer(&y.es))
	for i := 0; i < n; i++ {
		*ep = append(*ep, int32(i))
	}
	for _, v := range *ep {
		sum += int64(v)
	}
	t6 := time.Now()
	fmt.Println(sum, len(x.subs), len(y.subs), len(y.es))
	fmt.Println("ms: field", t1.Sub(t0).Milliseconds(), "view", t2.Sub(t1).Milliseconds(), "append", t3.Sub(t2).Milliseconds(), "append through the view", t4.Sub(t3).Milliseconds(), "range over the view", t5.Sub(t4).Milliseconds(), "enums", t6.Sub(t5).Milliseconds())
}
