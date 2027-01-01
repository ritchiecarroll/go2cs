//go:build linux || darwin

// A slice of more than 2 GB of mapped memory, which .NET has no span for: its length, its elements and pointers to them,
// slices of it, copies over the 2 GB and 4 GB lines, an append in place, a range, the same memory as a defined type, as a
// pointer to an array longer than any file (the way bbolt holds its map) and as wider elements, and searches that read all
// of it. go2cs refused such a slice when it was made, so etcd's server did not start with its default quota, which maps
// 10 GB (issue 99). The file is sparse: it takes the pages that the program writes.
package main

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"syscall"
	"unsafe"
)

const size = 5 << 30

type mapping []byte

// A bound no file has: bbolt and others hold a mapping as a pointer to such an array.
type whole = *[0xFFFFFFFFFFFF]byte

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()
	f()
}

func main() {
	f, err := os.CreateTemp("", "mapped")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := f.Truncate(size); err != nil {
		fmt.Println(err)
		return
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("len and cap", len(b), cap(b))

	// One byte on each side of 2 GB and of 4 GB, by the slice and by pointers.
	for i, at := range []int{0, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<32 + 5, size - 1} {
		b[at] = byte(i + 1)
	}
	p := &b[1<<32+5]
	*p += 100
	q := (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 1<<32 + 5))
	fmt.Println("elements", b[0], b[1<<31-1], b[1<<31], b[1<<32-1], b[1<<32], b[5], *q, b[size-1], p == q)

	// Slices of it, and copies over the lines.
	s := b[1<<31-4 : 1<<31+4]
	copy(s, "acrossit")
	fmt.Println("slice", string(b[1<<31-4:1<<31+4]), len(b[1<<31:]), cap(b[1<<32:1<<32+1]), cap(b[1:2:1<<32]))
	n := copy(b[1<<32-4:], s)
	fmt.Println("copy into the rest", n, string(b[1<<32-4:1<<32+4]))
	small := make([]byte, 8)
	fmt.Println("copy out of the rest", copy(small, b[1<<32-4:]), string(small))
	fmt.Println("append", string(append(b[1<<31-4:1<<31:1<<31+8], "XY"...)), string(b[1<<31:1<<31+2]))
	arr := [4]byte(b[1<<31-4:])
	fmt.Println("array", string(arr[:]))

	b[3<<30] = 7
	count, last := 0, 0
	for i := range b[1<<32-2 : 1<<32+2] {
		count++
		last = i
	}
	fmt.Println("range", count, last)
	far := 0
	for i, v := range b[3<<30-1000:] {
		if v == 7 {
			far = i
			break
		}
	}
	fmt.Println("range over 2 GB and more finds", far)

	// The same memory under a defined type, as an array pointer, and as wider elements.
	m := mapping(b)
	m[1<<32+9] = 9
	copy(m[1<<32+10:], "named")
	r := &m[1<<32+9]
	fmt.Println("defined type", len(m), *r, string(m[1<<32+10:1<<32+15]))
	a := (whole)(unsafe.Pointer(&b[0]))
	x := a[1<<32+9]
	t := a[1<<32+10 : 1<<32+15]
	y := &a[1<<32+10]
	fmt.Println("array pointer", x, string(t), *y, len(a))
	a[1<<32+9]++
	u := unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), size/8)
	u[size/8-1] = 0x0102030405060708
	fmt.Println("uint64", len(u), b[size-1], b[1<<32+9])
	z := unsafe.Slice(&b[1<<31], 5<<29)
	z[1<<31] = 77
	fmt.Println("unsafe.Slice", len(z), b[1<<32], unsafe.SliceData(z) == &b[1<<31])

	// Searches, whose bodies go2cs has by hand, over all of it.
	b[size-3], b[size-2] = 200, 201
	fmt.Println("search", bytes.IndexByte(b, 200), bytes.Index(b, []byte{200, 201}), bytes.IndexByte(b[1<<32:], 202))
	fmt.Println("count and compare", bytes.Count(b, []byte{200}), bytes.Compare(b[1<<32+64:], b[1<<31+64:3<<30+64]))
	fmt.Println("crc32", crc32.ChecksumIEEE(b[1<<31-64:]))
	try("a length past the address space", func() { _ = unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), 1<<61) })
	// From len and not from the constant: Go on arm64 names a constant index past 31 by a wrong number.
	try("an index past the end", func() { i := len(b); _ = b[i] })
	try("a bound past the end", func() { i := len(b) + 1; _ = b[:i] })

	if err := syscall.Munmap(b); err != nil {
		fmt.Println(err)
	}
	fmt.Println("done")
}
