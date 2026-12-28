package main

import "fmt"

// An assertion to such a parameter, and a type switch on it: the array's length is part of the type, and the constraint states it.

type asker[T interface{ ~[4]byte }] struct{ v T }

func (c asker[T]) as(x any) (T, bool) { v, ok := x.(T); return v, ok }

func (c asker[T]) assigned(x any) (v T, ok bool) { v, ok = x.(T); return }

func (c asker[T]) must(x any) (r T, err any) {
	defer func() { err = recover() != nil }()
	r = x.(T)
	return
}

func (c asker[T]) sw(x any) string {
	switch v := x.(type) {
	case T:
		return fmt.Sprint("T", v)
	case []T:
		return fmt.Sprint("slice", v)
	case [2]T:
		return fmt.Sprint("two", v)
	case map[T]int:
		return fmt.Sprint("map", v)
	case *T:
		return fmt.Sprint("ptr", *v)
	case [8]byte:
		return "eight"
	}
	return "none"
}

func (c asker[T]) slices(x any) (int, bool) { v, ok := x.([]T); return len(v), ok }

func (c asker[T]) twos(x any) ([2]T, bool) { v, ok := x.([2]T); return v, ok }

func (c asker[T]) maps(x any) bool { _, ok := x.(map[T]int); return ok }

func (c asker[T]) chans(x any) bool { _, ok := x.(chan T); return ok }

func (c asker[T]) ptrs(x any) bool { _, ok := x.(*T); return ok }

func Asked[T interface{ [4]byte }](x any) (T, bool) { v, ok := x.(T); return v, ok }

func AskedIf[T interface{ [4]byte }](x any) string {
	if v, ok := x.(T); ok {
		return fmt.Sprint("yes", v)
	} else {
		return fmt.Sprint("no", v, len(v))
	}
}

func askAll[T interface{ ~[4]byte }](label string) {
	var c asker[T]
	xs := []any{nil, 1, [4]byte{1}, addr{2}, [8]byte{3}, [2]byte{4}, []([4]byte){{5}}, []addr{{6}}, [][8]byte{{7}}, [2][4]byte{{8}}, [2]addr{{9}}, [2][8]byte{},
		map[[4]byte]int{{1}: 1}, map[addr]int{{1}: 2}, map[[8]byte]int{}, new([4]byte), new(addr), new([8]byte), make(chan [4]byte), make(chan addr), make(chan [8]byte), [][4]byte{}, []addr(nil), [][8]byte{}}
	for i, x := range xs {
		v, ok := c.as(x)
		w, ok2 := c.assigned(x)
		m, bad := c.must(x)
		n, ok3 := c.slices(x)
		t, ok4 := c.twos(x)
		fmt.Println(label, i, v, ok, w, ok2, m, bad, c.sw(x), n, ok3, t, ok4, c.maps(x), c.ptrs(x))
		if i > 17 {
			fmt.Println(c.chans(x))
		}
	}
}

func assertArms() {
	askAll[[4]byte]("array")
	askAll[addr]("named")
	fmt.Println(Asked[[4]byte](1))
	fmt.Println(Asked[[4]byte]([8]byte{1}))
	fmt.Println(AskedIf[[4]byte]([8]byte{1}), AskedIf[[4]byte]([4]byte{1}))
}
