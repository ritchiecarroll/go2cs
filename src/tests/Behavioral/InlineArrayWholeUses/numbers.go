package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type buoy struct {
	N     int64
	Marks [4]float64
}

type channel struct {
	Depth float64
	Buoys [8]buoy
	Tail  [3]uint32
}

// at makes a pointer from a number that came through a variable.
func at(number uintptr) unsafe.Pointer { return unsafe.Pointer(number) }

func marks(c *channel) reflect.Value {
	return reflect.ValueOf(c).Elem().FieldByName("Buoys").Index(2).FieldByName("Marks")
}

// alone gives a pointer to c.Buoys[2].Marks[0], as an *int64 made from the array's number. Nothing else keeps c.
//
//go:noinline
func alone() *int64 {
	c := new(channel)
	marks(c).Index(1).SetFloat(1.5)

	return (*int64)(unsafe.Pointer(marks(c).UnsafeAddr()))
}

// numbers names the array c.Buoys[2].Marks by its number, as a pointer to another type, and compares it with each other
// pointer to that place. It then asks whether such a pointer alone keeps the struct.
func numbers() {
	c := new(channel)
	offset := unsafe.Offsetof(c.Buoys) + 2*unsafe.Sizeof(buoy{}) + unsafe.Offsetof(buoy{}.Marks)
	names := []string{"add", "reflect", "float64", "int64", "array", "array of bits", "in one step", "number", "uint32"}
	ways := []func() unsafe.Pointer{
		func() unsafe.Pointer { return unsafe.Add(unsafe.Pointer(c), offset) },
		func() unsafe.Pointer { return marks(c).Addr().UnsafePointer() },
		func() unsafe.Pointer { return unsafe.Pointer((*float64)(at(marks(c).UnsafeAddr()))) },
		func() unsafe.Pointer { return unsafe.Pointer((*int64)(at(marks(c).UnsafeAddr()))) },
		func() unsafe.Pointer { return unsafe.Pointer((*[4]float64)(at(marks(c).UnsafeAddr()))) },
		func() unsafe.Pointer { return unsafe.Pointer((*[2]uint64)(at(marks(c).UnsafeAddr()))) },
		func() unsafe.Pointer { return unsafe.Pointer((*int64)(unsafe.Pointer(marks(c).UnsafeAddr()))) },
		func() unsafe.Pointer { return at(marks(c).UnsafeAddr()) },
		func() unsafe.Pointer { return unsafe.Pointer((*uint32)(at(marks(c).Addr().Pointer()))) },
	}
	second := unsafe.Add(unsafe.Pointer(c), offset+8)
	equal, asKeys, others := 0, 0, 0

	for i, p := range ways {
		for j, q := range ways {
			if p() == q() {
				equal++
			} else {
				fmt.Println("numbers: unequal:", names[i], names[j])
			}
			if (map[unsafe.Pointer]int{p(): 1})[q()] == 1 {
				asKeys++
			}
		}
		if p() != second && second != p() {
			others++
		}
	}

	*(*float64)(ways[3]()) = 2.5
	fmt.Println("numbers:", equal, asKeys, others, *(*float64)(ways[8]()), marks(c).Index(0).Float())

	lost := 0

	for range 20 {
		p := alone()
		junk := make([][]byte, 200)

		for i := range junk {
			junk[i] = make([]byte, 512)

			for j := range junk[i] {
				junk[i][j] = 0xff
			}
		}

		runtime.GC()

		if *(*float64)(unsafe.Add(unsafe.Pointer(p), 8)) != 1.5 {
			lost++
		}

		runtime.KeepAlive(junk)
	}

	fmt.Println("numbers: lost", lost)
}
