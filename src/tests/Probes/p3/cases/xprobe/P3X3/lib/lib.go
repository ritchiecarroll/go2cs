package lib

import (
	"fmt"
	"unsafe"

	"go2cs/P3X3/util"
)

type Keyed interface {
	comparable
	String() string
}

func Size[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), ":", unsafe.Sizeof(s)) }

func KeySize[K Keyed](a, b K) string { return fmt.Sprint(a == b, a.String(), ":", unsafe.Sizeof(a)) }

func Pair[A, B fmt.Stringer](a A, b B) string {
	return fmt.Sprint(a.String(), b.String(), ":", unsafe.Sizeof(a))
}

func Bytes[S fmt.Stringer](s S) string {
	return fmt.Sprintf("%s:%x", s.String(), unsafe.String((*byte)(unsafe.Pointer(&s)), unsafe.Sizeof(s)))
}

func View[S fmt.Stringer](s S) string {
	b := (*[1]byte)(unsafe.Pointer(&s))
	return fmt.Sprint(s.String(), ":", b[0])
}

func Deref[S fmt.Stringer](s S) string {
	p := &s
	return fmt.Sprint((*p).String(), ":", unsafe.Sizeof(*p))
}

func FromBits[S fmt.Stringer](s S, v int64) string {
	t := *(*S)(unsafe.Pointer(&v))
	return s.String() + ":" + t.String()
}

func Shown[S fmt.Stringer](s S) string { return util.Show(s) }

func Addr[S fmt.Stringer](s S) string {
	p := uintptr(unsafe.Pointer(&s))
	return fmt.Sprint(s.String(), ":", p != 0)
}

func Go[S fmt.Stringer](s S) string {
	ch := make(chan uintptr, 1)
	go func() { ch <- unsafe.Sizeof(s) }()
	return fmt.Sprint(s.String(), ":", <-ch)
}
