package main

type Local struct{ n int }

func (v *Local) Set(a *Local) *Local { v.n = a.n; return v }

type Holder struct{ arr [2]Local }

func viaArrayPtr(e *[2]Local, x *Local)  { e[0].Set(x) }
func viaExplicit(e *[2]Local, x *Local)  { (*e)[0].Set(x) }
func viaSlice(s []Local, x *Local)       { s[0].Set(x) }
func viaHolder(h *Holder, x *Local)      { h.arr[0].Set(x) }
func viaPtrPtr(e **[2]Local, x *Local)   { (*e)[1].Set(x) }
func viaRangeIdx(e *[2]Local, x *Local) {
	for i := range e {
		e[i].Set(x)
	}
}

func main() {
	x := Local{4}
	var a [2]Local
	a[0].Set(&x)
	viaArrayPtr(&a, &x)
	viaExplicit(&a, &x)
	s := make([]Local, 1)
	viaSlice(s, &x)
	h := &Holder{}
	viaHolder(h, &x)
	pa := &a
	viaPtrPtr(&pa, &x)
	viaRangeIdx(&a, &x)
	println(a[0].n, a[1].n, s[0].n, h.arr[0].n)
}
