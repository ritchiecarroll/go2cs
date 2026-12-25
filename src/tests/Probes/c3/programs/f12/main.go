package main

import "fmt"

type Entry struct {
	key [2]int
	n   int
}

func main() {
	es := []Entry{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	p := &es[1].key
	q := &es[1].key[0]
	k := es[1].key[:]
	es = append(es[:1], Entry{[2]int{5, 6}, 3})
	fmt.Println("01", *p, *q, k)
	clear(es)
	fmt.Println("02", *p, *q, k)
	es[1] = Entry{[2]int{7, 8}, 4}
	fmt.Println("03", *p, *q, k)
	es[1], es[0] = es[0], es[1]
	fmt.Println("04", *p, *q, k, es)
	var e Entry
	ek := e.key[:]
	e = es[0]
	fmt.Println("05", ek, e)
	e = Entry{}
	fmt.Println("06", ek)
	pe := &e
	*pe = Entry{key: [2]int{1, 1}}
	fmt.Println("07", ek)
	arr := [2]Entry{}
	ak := arr[1].key[:]
	arr = [2]Entry{{}, {key: [2]int{4, 4}}}
	fmt.Println("08", ak)
	arr[1] = Entry{key: [2]int{5, 5}}
	fmt.Println("09", ak)
	func() { arr[1] = func() Entry { return Entry{key: [2]int{6, 6}} }() }()
	fmt.Println("10", ak)
	m := [2][2]int{}
	mk := m[1][:]
	m[1] = [2]int{1, 2}
	fmt.Println("11", mk)
	m = [2][2]int{{3, 3}, {4, 4}}
	fmt.Println("12", mk)
	for i, v := range [][2]int{{5, 5}, {6, 6}} {
		m[i] = v
	}
	fmt.Println("13", mk)
	i := 0
	for i, m[1] = range [][2]int{{7, 7}, {8, 8}} {
		_ = i
	}
	fmt.Println("14", mk)
	ch := make(chan [2]int, 1)
	ch <- [2]int{9, 9}
	m[1] = <-ch
	fmt.Println("15", mk)
	ch <- [2]int{10, 9}
	m[1], _ = <-ch
	fmt.Println("16", mk)
	mp := map[int][2]int{1: {11, 11}}
	m[1] = mp[1]
	fmt.Println("17", mk)
	m[1], _ = mp[5]
	fmt.Println("18", mk)
	m[1], _ = any([2]int{12, 12}).([2]int)
	fmt.Println("19", mk)
	m[1], _ = func() ([2]int, error) { return [2]int{13, 13}, nil }()
	fmt.Println("20", mk)
	ch <- [2]int{14, 14}
	select {
	case m[1] = <-ch:
	}
	fmt.Println("21", mk)
	copy(m[:], [][2]int{{0, 0}, {15, 15}})
	fmt.Println("22", mk)
	named := func() (r [2]int) {
		rs := r[:]
		defer func() { fmt.Println("23", rs) }()
		return [2]int{16, 16}
	}
	named()
	type D struct{ in Entry }
	var d D
	dk := d.in.key[:]
	d.in = Entry{key: [2]int{17, 17}}
	fmt.Println("24", dk)
	d = D{in: Entry{key: [2]int{18, 18}}}
	fmt.Println("25", dk)
	var pp *D = &d
	pp.in.key = [2]int{19, 19}
	fmt.Println("26", dk)
	pp.in = es[0]
	fmt.Println("27", dk)
	*pp = D{}
	fmt.Println("28", dk)
}
