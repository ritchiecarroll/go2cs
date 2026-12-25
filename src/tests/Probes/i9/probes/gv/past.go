package main

import (
	"os"
	"unsafe"
)

// A length past the storage is undefined in Go, so these print only whether the slice was served or refused, on stderr.
func end(name string, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			os.Stderr.WriteString("PAST " + name + ": refused\n")
		}
	}()
	n := f()
	os.Stderr.WriteString("PAST " + name + ": served " + string(rune('0'+n)) + "\n")
}

func past() {
	s := make([]byte, 8)
	a := [4]byte{}
	d := A4{}
	k := uint32(0)
	p := []P{{}, {}}
	end("own type, slice, n 2 at 7", func() int { return len(unsafe.Slice(&s[7], 2)) })
	end("same size, slice, n 2 at 7", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&s[7])), 2)) })
	end("wider, n 1 at 7", func() int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&s[7])), 1)) })
	end("wider, n 1 at 5, uint64", func() int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&s[5])), 1)) })
	end("wider, n 2 at 5", func() int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&s[5])), 2)) })
	end("same size struct wider, n 1", func() int { return len(unsafe.Slice((*P)(unsafe.Pointer(&s[4])), 1)) })
	end("array &a[0] int8 n 5", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 5)) })
	end("array &a byte n 5", func() int { return len(unsafe.Slice((*byte)(unsafe.Pointer(&a)), 5)) })
	end("array &a int8 n 5", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&a)), 5)) })
	end("array &a uint64 n 1", func() int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&a)), 1)) })
	end("array &a[0] uint64 n 1", func() int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&a[0])), 1)) })
	end("defined &d int8 n 5", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&d)), 5)) })
	end("defined &d[0] int8 n 5", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&d[0])), 5)) })
	end("var as bytes n 5", func() int { return len(unsafe.Slice((*byte)(unsafe.Pointer(&k)), 5)) })
	end("var as uint64 n 1", func() int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&k)), 1)) })
	end("var own type n 2", func() int { return len(unsafe.Slice(&k, 2)) })
	end("P field uint32 n 4", func() int { return len(unsafe.Slice((*uint32)(unsafe.Pointer(&p[0].Y)), 4)) })
	end("P field uint64 n 1 at last", func() int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&p[1].Y)), 1)) })
	end("P as Q n 3", func() int { return len(unsafe.Slice((*Q)(unsafe.Pointer(&p[0])), 3)) })
	end("P as int32 n 5", func() int { return len(unsafe.Slice((*int32)(unsafe.Pointer(&p[0])), 5)) })
	v := unsafe.Slice((*int8)(unsafe.Pointer(&s[4])), 4)
	end("view of view, same size n 3 at 2", func() int { return len(unsafe.Slice((*byte)(unsafe.Pointer(&v[2])), 3)) })
	end("view of view, wider n 1 at 3", func() int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&v[3])), 1)) })
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 4)
	end("view of held, own type n 3 at 2", func() int { return len(unsafe.Slice(&b[2], 3)) })
	end("view of held, same size n 3 at 2", func() int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&b[2])), 3)) })
	end("view of held, wider n 1 at 3", func() int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[3])), 1)) })
	end("view of held, wider n 2 at 2", func() int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[2])), 2)) })
	end("unsafe.Add, n 3 at 2", func() int { return len(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&a), 2)), 3)) })
	end("unsafe.Add wider, n 1 at 3", func() int { return len(unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&a), 3)), 1)) })
	end("sub-slice past its cap", func() int { t := s[1:3:3]; return len(unsafe.Slice((*int8)(unsafe.Pointer(&t[0])), 7)) })
	end("sub-slice past its cap, own type", func() int { t := s[1:3:3]; return len(unsafe.Slice(&t[0], 7)) })
	end("sub-slice past its cap, wider", func() int { t := s[2:4:4]; return len(unsafe.Slice((*uint16)(unsafe.Pointer(&t[0])), 3)) })
}
