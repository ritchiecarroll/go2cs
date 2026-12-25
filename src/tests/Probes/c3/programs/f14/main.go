package main

import "fmt"

type Entry struct {
	key [2]int
	n   int
}

func main() {
	es := []Entry{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	k := es[1].key[:]
	es[1] = Entry{[2]int{7, 8}, 4}
	fmt.Println("01", k)
	es[1], es[0] = es[0], es[1]
	fmt.Println("02", k, es)
	copy(es, es[1:])
	es[1] = Entry{}
	fmt.Println("03", k, es)
	es = append(es[:0], es[1:]...)
	k0 := es[0].key[:]
	es[0].key[1] = 5
	fmt.Println("04", k0, es)
	es = append(es[:0], es[0], es[0])
	fmt.Println("05", k0, es)
	k0[0] = 1
	fmt.Println("06", k0, es)
	buf := make([][4]byte, 0, 4)
	full := buf[:4]
	h0 := full[0][:]
	buf = append(buf, [4]byte{1, 2, 3, 4})
	fmt.Println("07", h0, full[0])
	buf = append(buf, [4]byte{5}, [4]byte{6})
	fmt.Println("08", full)
	m := map[string]*[2]int{}
	arrs := make([][2]int, 1, 2)
	m["a"] = &arrs[:2][1]
	arrs = append(arrs, [2]int{4, 4})
	m["a"][0] = 5
	fmt.Println("09", arrs, *m["a"])
}
