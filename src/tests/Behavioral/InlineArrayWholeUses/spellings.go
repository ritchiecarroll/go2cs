package main

import (
	"fmt"
	"unsafe"
)

type gauges struct {
	Marks  [2]float64
	Levels [4]float32
}

type screw struct {
	N int32
	B uint8
}

type stern struct {
	Screws [4]screw
	Last   int16
}

// barge holds a map, so it has no address, and both of its embedded structs hold their arrays inline.
type barge struct {
	Crew map[string]int
	gauges
	N int64
	stern
}

var number uintptr

// spellings names one int32, the N of b.Screws[0], in thirteen ways, and compares each with each other one. What had a number
// before it decides how go2cs finds the place that a moved pointer names, so each round takes another number first.
func spellings() {
	firsts := []struct {
		name string
		take func(b *barge) uintptr
	}{
		{"none", func(b *barge) uintptr { return 0 }},
		{"last", func(b *barge) uintptr { return uintptr(unsafe.Pointer(&b.stern.Last)) }},
		{"moved last", func(b *barge) uintptr {
			return uintptr(unsafe.Pointer((*int16)(unsafe.Add(unsafe.Pointer(&b.stern), 32))))
		}},
		{"stern", func(b *barge) uintptr { return uintptr(unsafe.Pointer(&b.stern)) }},
		{"second screw", func(b *barge) uintptr { return uintptr(unsafe.Pointer((*int32)(unsafe.Add(unsafe.Pointer(b), 56)))) }},
		{"gauges", func(b *barge) uintptr { return uintptr(unsafe.Pointer(&b.gauges)) }},
	}

	for _, first := range firsts {
		b := new(barge)
		number = first.take(b)
		names := []string{"cast", "add 0", "from b", "from Last", "from gauges", "from N", "in two steps", "from a level",
			"screw", "moved screw", "array", "moved array", "slice"}
		ways := []*int32{
			(*int32)(unsafe.Pointer(&b.stern)),
			(*int32)(unsafe.Add(unsafe.Pointer(&b.stern), 0)),
			(*int32)(unsafe.Add(unsafe.Pointer(b), 48)),
			(*int32)(unsafe.Add(unsafe.Pointer(&b.stern.Last), -32)),
			(*int32)(unsafe.Add(unsafe.Pointer(&b.gauges), 40)),
			(*int32)(unsafe.Add(unsafe.Pointer(&b.N), 8)),
			(*int32)(unsafe.Add(unsafe.Add(unsafe.Pointer(&b.gauges), 16), 24)),
			(*int32)(unsafe.Add(unsafe.Pointer((*float32)(unsafe.Add(unsafe.Pointer(&b.gauges), 16))), 24)),
			&(*screw)(unsafe.Pointer(&b.stern)).N,
			&(*screw)(unsafe.Add(unsafe.Pointer(b), 48)).N,
			&(*[4]screw)(unsafe.Pointer(&b.stern))[0].N,
			&(*[4]screw)(unsafe.Add(unsafe.Pointer(b), 48))[0].N,
			&unsafe.Slice((*screw)(unsafe.Pointer(&b.stern)), 4)[0].N,
		}
		second := (*int32)(unsafe.Add(unsafe.Pointer(b), 56))
		equal, asKeys, others := 0, 0, 0

		for i, p := range ways {
			for j, q := range ways {
				if p == q {
					equal++
				} else {
					fmt.Println("spellings: unequal:", first.name, names[i], names[j])
				}
				if (map[*int32]int{p: 1})[q] == 1 {
					asKeys++
				}
			}
			if p != second && second != p {
				others++
			}
		}

		*ways[0] = 7
		fmt.Println("spellings:", first.name, equal, asKeys, others, *ways[7], *ways[12])
	}
}
