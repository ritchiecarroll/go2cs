package lib

import (
	"fmt"
	"unsafe"

	"go2cs/P3X1/lib/util"
)

type raw unsafe.Pointer

func Size[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), unsafe.Sizeof(s), unsafe.Alignof(s)) }

func Bits[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), *(*int64)(unsafe.Pointer(&s))) }

func First[S fmt.Stringer](ss []S) string {
	return fmt.Sprint(ss[0].String(), *(*int64)(unsafe.Pointer(&ss[0])), unsafe.Sizeof(ss[0]))
}

func Lit[S fmt.Stringer](s S) string {
	f := func() uintptr { return unsafe.Sizeof(s) }
	return fmt.Sprint(s.String(), f())
}

func Helper[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), sizeAny(s)) }

func sizeAny[T any](v T) uintptr { return unsafe.Sizeof(v) }

func ViaUtil[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), util.Size(s)) }

func ViaDeep[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), util.DeepSize(s)) }

func ViaPtr[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), util.PtrSize(&s)) }

func Named[S fmt.Stringer](s S) string {
	p := raw(&s)
	return fmt.Sprint(s.String(), *(*int64)(p))
}

func Paren[S fmt.Stringer](s S) string {
	return fmt.Sprint(s.String(), (unsafe.Sizeof)(s), *(*int64)((unsafe.Pointer)(&s)))
}

func Many[S fmt.Stringer](xs ...S) string {
	return fmt.Sprint(xs[0].String(), unsafe.Sizeof(xs[0])*uintptr(len(xs)))
}

func Write[S fmt.Stringer](s S, v int64) string {
	*(*int64)(unsafe.Pointer(&s)) = v
	return s.String()
}

func SliceOf[S fmt.Stringer](s S) string {
	one := unsafe.Slice(&s, 1)
	return fmt.Sprint(one[0].String(), len(one), cap(one))
}

func AddOff[S fmt.Stringer](ss []S) string {
	second := (*S)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(ss)), unsafe.Sizeof(ss[0])))
	return (*second).String()
}

// Other asks unsafe about values that are not S.
func Other[S fmt.Stringer](s S) string {
	n := int32(len(s.String()))
	return fmt.Sprint(s.String(), unsafe.Sizeof(n), *(*int32)(unsafe.Pointer(&n)))
}

// Shown, Doubled hand the value to packages the program does not import; both agree.
func Shown[S fmt.Stringer](s S) string { return util.Show(s) }

func Doubled[S fmt.Stringer](s S) string { return util.Twice(s) + util.Show(s) }

// Kinded hands it to one that does not agree, two packages away.
func Kinded[S fmt.Stringer](s S) string { return s.String() + " " + util.Kind(s) }

// Both reads the memory and the type.
func Both[S fmt.Stringer](s S) string {
	return fmt.Sprintf("%v %T %d %v", s, s, unsafe.Sizeof(s), any(s) == any(s))
}
