package b

func Show(v, n, r, d, w any) (out []bool) {
	add := func(ok bool) { out = append(out, ok) }
	_, ok := v.(struct{ V interface{ M([2]int) [2]int } })
	add(ok)
	_, ok = v.(struct{ V interface{ M([3]int) [3]int } })
	add(ok)
	_, ok = n.(struct{ V interface{ P([2]int) } })
	add(ok)
	_, ok = n.(struct{ V interface{ P([3]int) } })
	add(ok)
	_, ok = r.(struct{ V interface{ R() [2]int } })
	add(ok)
	_, ok = r.(struct{ V interface{ R() [3]int } })
	add(ok)
	_, ok = d.(struct{ V interface{ D(chan<- int) } })
	add(ok)
	_, ok = d.(struct{ V interface{ D(chan int) } })
	add(ok)
	_, ok = w.(struct{ V interface{ W(...int) } })
	add(ok)
	_, ok = w.(struct{ V interface{ W([]int) } })
	add(ok)
	return
}

func Slice(x any) (ok bool, msg any) {
	defer func() { msg = recover() }()
	_, ok = x.(struct {
		V []interface{ M([2]int) [2]int }
	})
	return
}
