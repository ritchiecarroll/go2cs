package lib

import (
	"fmt"
	"unsafe"

	"ForeignValueTypeConstraint/lib/util"
)

type Keyed interface {
	comparable
	String() string
}

// SameUtil and IdentUtil hand their values to a package the program does not import.
func SameUtil[K Keyed](a, b K) bool { return util.Same(a, b) && a.String() != "" }

func IdentUtil[S fmt.Stringer](s S) string { return util.Ident(s).String() }

// Size, Bits and Data read the memory of the value itself, SizeUtil through two more functions.
func Size[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), unsafe.Sizeof(s), unsafe.Alignof(s)) }

func Bits[S fmt.Stringer](s S) string {
	p := &s
	return fmt.Sprint(s.String(), *(*int64)(unsafe.Pointer(p)))
}

func Data[S fmt.Stringer](ss ...S) string {
	return fmt.Sprint(ss[0].String(), *(*int64)(unsafe.Pointer(unsafe.SliceData(ss))))
}

func SizeUtil[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), util.Size(s)) }

// Counted asks unsafe about a number only.
func Counted[S fmt.Stringer](s S) string {
	n := int32(len(s.String()))
	return fmt.Sprint(s.String(), unsafe.Sizeof(n))
}
