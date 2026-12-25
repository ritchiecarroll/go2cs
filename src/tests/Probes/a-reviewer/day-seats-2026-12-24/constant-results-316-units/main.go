// A func literal with a numeric result whose return is a constant without a type: what the result is to %T, to a type
// assertion, to a map with keys of type any and to a generic that infers from the literal. Generated.
package main

import "fmt"

type MyInt int
type MyI32 int32
type MyI8 int8
type Dur int64
type MyU8 uint8
type MyU uint
type MyF float64
type MyF32 float32
type MyC complex128

const k = 4
const kf = 2.5

func is[K any](v any) bool { _, ok := v.(K); return ok }

func infer[T any](f func() T) string { return fmt.Sprintf("%T", f()) }

func hit[K comparable](want K, got any) string {
	m := map[any]string{want: "hit"}
	if s, ok := m[got]; ok {
		return s
	}
	return "miss"
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("u%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("u%04d %s\n", n, f())
}

func u0001() string {
	f := func() int { return 7 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("int|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(7), f()), infer(func() int { return 7 }), f, g(false, 0), g(false, 0))
}

func u0002() string {
	f := func() int { return 1 + 2 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("int|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(1+2), f()), infer(func() int { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0003() string {
	f := func() int { return 1 << 3 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("int|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(1<<3), f()), infer(func() int { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0004() string {
	f := func() int { return 6 / 2.0 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("int|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(6/2.0), f()), infer(func() int { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0005() string {
	f := func() int { return 'a' }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("int|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int('a'), f()), infer(func() int { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0006() string {
	f := func() int { return 'a' + 1 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("int|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int('a'+1), f()), infer(func() int { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0007() string {
	f := func() int { return -5 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("int|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(-5), f()), infer(func() int { return -5 }), f, g(false, 0), g(false, 0))
}

func u0008() string {
	f := func() int { return 2 * 1.5 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("int|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(2*1.5), f()), infer(func() int { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0009() string {
	f := func() int { return k }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("int|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(k), f()), infer(func() int { return k }), f, g(false, 0), g(false, 0))
}

func u0010() string {
	f := func() int { return k + 1 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("int|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(k+1), f()), infer(func() int { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0011() string {
	f := func() int { return 7 % 4 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("int|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(7%4), f()), infer(func() int { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0012() string {
	f := func() int { return (3) }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("int|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int((3)), f()), infer(func() int { return (3) }), f, g(false, 0), g(false, 0))
}

func u0013() string {
	f := func() int { return 10 - 3*2 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("int|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(10-3*2), f()), infer(func() int { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0014() string {
	f := func() int { return ^1 }
	g := func(c bool, x int) int {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("int|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int](f()), hit(int(^1), f()), infer(func() int { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0015() string {
	f := func() int8 { return 7 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("int8|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(7), f()), infer(func() int8 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0016() string {
	f := func() int8 { return 1 + 2 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("int8|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(1+2), f()), infer(func() int8 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0017() string {
	f := func() int8 { return 1 << 3 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("int8|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(1<<3), f()), infer(func() int8 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0018() string {
	f := func() int8 { return 6 / 2.0 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("int8|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(6/2.0), f()), infer(func() int8 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0019() string {
	f := func() int8 { return 'a' }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("int8|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8('a'), f()), infer(func() int8 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0020() string {
	f := func() int8 { return 'a' + 1 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("int8|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8('a'+1), f()), infer(func() int8 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0021() string {
	f := func() int8 { return -5 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("int8|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(-5), f()), infer(func() int8 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0022() string {
	f := func() int8 { return 2 * 1.5 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("int8|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(2*1.5), f()), infer(func() int8 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0023() string {
	f := func() int8 { return k }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("int8|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(k), f()), infer(func() int8 { return k }), f, g(false, 0), g(false, 0))
}

func u0024() string {
	f := func() int8 { return k + 1 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("int8|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(k+1), f()), infer(func() int8 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0025() string {
	f := func() int8 { return 7 % 4 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("int8|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(7%4), f()), infer(func() int8 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0026() string {
	f := func() int8 { return (3) }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("int8|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8((3)), f()), infer(func() int8 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0027() string {
	f := func() int8 { return 10 - 3*2 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("int8|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(10-3*2), f()), infer(func() int8 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0028() string {
	f := func() int8 { return ^1 }
	g := func(c bool, x int8) int8 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("int8|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int8](f()), hit(int8(^1), f()), infer(func() int8 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0029() string {
	f := func() int16 { return 7 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("int16|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(7), f()), infer(func() int16 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0030() string {
	f := func() int16 { return 1 + 2 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("int16|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(1+2), f()), infer(func() int16 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0031() string {
	f := func() int16 { return 1 << 3 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("int16|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(1<<3), f()), infer(func() int16 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0032() string {
	f := func() int16 { return 6 / 2.0 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("int16|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(6/2.0), f()), infer(func() int16 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0033() string {
	f := func() int16 { return 'a' }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("int16|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16('a'), f()), infer(func() int16 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0034() string {
	f := func() int16 { return 'a' + 1 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("int16|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16('a'+1), f()), infer(func() int16 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0035() string {
	f := func() int16 { return -5 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("int16|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(-5), f()), infer(func() int16 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0036() string {
	f := func() int16 { return 2 * 1.5 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("int16|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(2*1.5), f()), infer(func() int16 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0037() string {
	f := func() int16 { return k }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("int16|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(k), f()), infer(func() int16 { return k }), f, g(false, 0), g(false, 0))
}

func u0038() string {
	f := func() int16 { return k + 1 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("int16|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(k+1), f()), infer(func() int16 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0039() string {
	f := func() int16 { return 7 % 4 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("int16|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(7%4), f()), infer(func() int16 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0040() string {
	f := func() int16 { return (3) }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("int16|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16((3)), f()), infer(func() int16 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0041() string {
	f := func() int16 { return 10 - 3*2 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("int16|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(10-3*2), f()), infer(func() int16 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0042() string {
	f := func() int16 { return ^1 }
	g := func(c bool, x int16) int16 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("int16|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int16](f()), hit(int16(^1), f()), infer(func() int16 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0043() string {
	f := func() int32 { return 7 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("int32|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(7), f()), infer(func() int32 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0044() string {
	f := func() int32 { return 1 + 2 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("int32|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(1+2), f()), infer(func() int32 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0045() string {
	f := func() int32 { return 1 << 3 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("int32|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(1<<3), f()), infer(func() int32 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0046() string {
	f := func() int32 { return 6 / 2.0 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("int32|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(6/2.0), f()), infer(func() int32 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0047() string {
	f := func() int32 { return 'a' }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("int32|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32('a'), f()), infer(func() int32 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0048() string {
	f := func() int32 { return 'a' + 1 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("int32|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32('a'+1), f()), infer(func() int32 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0049() string {
	f := func() int32 { return -5 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("int32|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(-5), f()), infer(func() int32 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0050() string {
	f := func() int32 { return 2 * 1.5 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("int32|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(2*1.5), f()), infer(func() int32 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0051() string {
	f := func() int32 { return k }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("int32|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(k), f()), infer(func() int32 { return k }), f, g(false, 0), g(false, 0))
}

func u0052() string {
	f := func() int32 { return k + 1 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("int32|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(k+1), f()), infer(func() int32 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0053() string {
	f := func() int32 { return 7 % 4 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("int32|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(7%4), f()), infer(func() int32 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0054() string {
	f := func() int32 { return (3) }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("int32|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32((3)), f()), infer(func() int32 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0055() string {
	f := func() int32 { return 10 - 3*2 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("int32|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(10-3*2), f()), infer(func() int32 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0056() string {
	f := func() int32 { return ^1 }
	g := func(c bool, x int32) int32 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("int32|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int32](f()), hit(int32(^1), f()), infer(func() int32 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0057() string {
	f := func() int64 { return 7 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("int64|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(7), f()), infer(func() int64 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0058() string {
	f := func() int64 { return 1 + 2 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("int64|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(1+2), f()), infer(func() int64 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0059() string {
	f := func() int64 { return 1 << 3 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("int64|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(1<<3), f()), infer(func() int64 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0060() string {
	f := func() int64 { return 6 / 2.0 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("int64|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(6/2.0), f()), infer(func() int64 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0061() string {
	f := func() int64 { return 'a' }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("int64|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64('a'), f()), infer(func() int64 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0062() string {
	f := func() int64 { return 'a' + 1 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("int64|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64('a'+1), f()), infer(func() int64 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0063() string {
	f := func() int64 { return -5 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("int64|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(-5), f()), infer(func() int64 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0064() string {
	f := func() int64 { return 2 * 1.5 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("int64|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(2*1.5), f()), infer(func() int64 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0065() string {
	f := func() int64 { return k }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("int64|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(k), f()), infer(func() int64 { return k }), f, g(false, 0), g(false, 0))
}

func u0066() string {
	f := func() int64 { return k + 1 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("int64|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(k+1), f()), infer(func() int64 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0067() string {
	f := func() int64 { return 7 % 4 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("int64|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(7%4), f()), infer(func() int64 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0068() string {
	f := func() int64 { return (3) }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("int64|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64((3)), f()), infer(func() int64 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0069() string {
	f := func() int64 { return 10 - 3*2 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("int64|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(10-3*2), f()), infer(func() int64 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0070() string {
	f := func() int64 { return ^1 }
	g := func(c bool, x int64) int64 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("int64|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[int64](f()), hit(int64(^1), f()), infer(func() int64 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0071() string {
	f := func() MyInt { return 7 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyInt|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(7), f()), infer(func() MyInt { return 7 }), f, g(false, 0), g(false, 0))
}

func u0072() string {
	f := func() MyInt { return 1 + 2 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyInt|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(1+2), f()), infer(func() MyInt { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0073() string {
	f := func() MyInt { return 1 << 3 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyInt|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(1<<3), f()), infer(func() MyInt { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0074() string {
	f := func() MyInt { return 6 / 2.0 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyInt|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(6/2.0), f()), infer(func() MyInt { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0075() string {
	f := func() MyInt { return 'a' }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyInt|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt('a'), f()), infer(func() MyInt { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0076() string {
	f := func() MyInt { return 'a' + 1 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("MyInt|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt('a'+1), f()), infer(func() MyInt { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0077() string {
	f := func() MyInt { return -5 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyInt|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(-5), f()), infer(func() MyInt { return -5 }), f, g(false, 0), g(false, 0))
}

func u0078() string {
	f := func() MyInt { return 2 * 1.5 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("MyInt|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(2*1.5), f()), infer(func() MyInt { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0079() string {
	f := func() MyInt { return k }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyInt|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(k), f()), infer(func() MyInt { return k }), f, g(false, 0), g(false, 0))
}

func u0080() string {
	f := func() MyInt { return k + 1 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyInt|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(k+1), f()), infer(func() MyInt { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0081() string {
	f := func() MyInt { return 7 % 4 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("MyInt|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(7%4), f()), infer(func() MyInt { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0082() string {
	f := func() MyInt { return (3) }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("MyInt|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt((3)), f()), infer(func() MyInt { return (3) }), f, g(false, 0), g(false, 0))
}

func u0083() string {
	f := func() MyInt { return 10 - 3*2 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("MyInt|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(10-3*2), f()), infer(func() MyInt { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0084() string {
	f := func() MyInt { return ^1 }
	g := func(c bool, x MyInt) MyInt {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("MyInt|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyInt](f()), hit(MyInt(^1), f()), infer(func() MyInt { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0085() string {
	f := func() MyI32 { return 7 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyI32|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(7), f()), infer(func() MyI32 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0086() string {
	f := func() MyI32 { return 1 + 2 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyI32|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(1+2), f()), infer(func() MyI32 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0087() string {
	f := func() MyI32 { return 1 << 3 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyI32|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(1<<3), f()), infer(func() MyI32 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0088() string {
	f := func() MyI32 { return 6 / 2.0 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyI32|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(6/2.0), f()), infer(func() MyI32 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0089() string {
	f := func() MyI32 { return 'a' }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyI32|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32('a'), f()), infer(func() MyI32 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0090() string {
	f := func() MyI32 { return 'a' + 1 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("MyI32|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32('a'+1), f()), infer(func() MyI32 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0091() string {
	f := func() MyI32 { return -5 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyI32|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(-5), f()), infer(func() MyI32 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0092() string {
	f := func() MyI32 { return 2 * 1.5 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("MyI32|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(2*1.5), f()), infer(func() MyI32 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0093() string {
	f := func() MyI32 { return k }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyI32|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(k), f()), infer(func() MyI32 { return k }), f, g(false, 0), g(false, 0))
}

func u0094() string {
	f := func() MyI32 { return k + 1 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyI32|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(k+1), f()), infer(func() MyI32 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0095() string {
	f := func() MyI32 { return 7 % 4 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("MyI32|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(7%4), f()), infer(func() MyI32 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0096() string {
	f := func() MyI32 { return (3) }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("MyI32|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32((3)), f()), infer(func() MyI32 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0097() string {
	f := func() MyI32 { return 10 - 3*2 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("MyI32|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(10-3*2), f()), infer(func() MyI32 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0098() string {
	f := func() MyI32 { return ^1 }
	g := func(c bool, x MyI32) MyI32 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("MyI32|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI32](f()), hit(MyI32(^1), f()), infer(func() MyI32 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0099() string {
	f := func() MyI8 { return 7 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyI8|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(7), f()), infer(func() MyI8 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0100() string {
	f := func() MyI8 { return 1 + 2 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyI8|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(1+2), f()), infer(func() MyI8 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0101() string {
	f := func() MyI8 { return 1 << 3 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyI8|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(1<<3), f()), infer(func() MyI8 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0102() string {
	f := func() MyI8 { return 6 / 2.0 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyI8|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(6/2.0), f()), infer(func() MyI8 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0103() string {
	f := func() MyI8 { return 'a' }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyI8|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8('a'), f()), infer(func() MyI8 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0104() string {
	f := func() MyI8 { return 'a' + 1 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("MyI8|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8('a'+1), f()), infer(func() MyI8 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0105() string {
	f := func() MyI8 { return -5 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyI8|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(-5), f()), infer(func() MyI8 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0106() string {
	f := func() MyI8 { return 2 * 1.5 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("MyI8|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(2*1.5), f()), infer(func() MyI8 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0107() string {
	f := func() MyI8 { return k }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyI8|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(k), f()), infer(func() MyI8 { return k }), f, g(false, 0), g(false, 0))
}

func u0108() string {
	f := func() MyI8 { return k + 1 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyI8|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(k+1), f()), infer(func() MyI8 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0109() string {
	f := func() MyI8 { return 7 % 4 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("MyI8|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(7%4), f()), infer(func() MyI8 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0110() string {
	f := func() MyI8 { return (3) }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("MyI8|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8((3)), f()), infer(func() MyI8 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0111() string {
	f := func() MyI8 { return 10 - 3*2 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("MyI8|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(10-3*2), f()), infer(func() MyI8 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0112() string {
	f := func() MyI8 { return ^1 }
	g := func(c bool, x MyI8) MyI8 {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("MyI8|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyI8](f()), hit(MyI8(^1), f()), infer(func() MyI8 { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0113() string {
	f := func() Dur { return 7 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("Dur|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(7), f()), infer(func() Dur { return 7 }), f, g(false, 0), g(false, 0))
}

func u0114() string {
	f := func() Dur { return 1 + 2 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("Dur|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(1+2), f()), infer(func() Dur { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0115() string {
	f := func() Dur { return 1 << 3 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("Dur|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(1<<3), f()), infer(func() Dur { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0116() string {
	f := func() Dur { return 6 / 2.0 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("Dur|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(6/2.0), f()), infer(func() Dur { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0117() string {
	f := func() Dur { return 'a' }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("Dur|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur('a'), f()), infer(func() Dur { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0118() string {
	f := func() Dur { return 'a' + 1 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("Dur|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur('a'+1), f()), infer(func() Dur { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0119() string {
	f := func() Dur { return -5 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("Dur|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(-5), f()), infer(func() Dur { return -5 }), f, g(false, 0), g(false, 0))
}

func u0120() string {
	f := func() Dur { return 2 * 1.5 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("Dur|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(2*1.5), f()), infer(func() Dur { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0121() string {
	f := func() Dur { return k }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("Dur|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(k), f()), infer(func() Dur { return k }), f, g(false, 0), g(false, 0))
}

func u0122() string {
	f := func() Dur { return k + 1 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("Dur|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(k+1), f()), infer(func() Dur { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0123() string {
	f := func() Dur { return 7 % 4 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("Dur|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(7%4), f()), infer(func() Dur { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0124() string {
	f := func() Dur { return (3) }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("Dur|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur((3)), f()), infer(func() Dur { return (3) }), f, g(false, 0), g(false, 0))
}

func u0125() string {
	f := func() Dur { return 10 - 3*2 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("Dur|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(10-3*2), f()), infer(func() Dur { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0126() string {
	f := func() Dur { return ^1 }
	g := func(c bool, x Dur) Dur {
		if c {
			return x
		}
		return ^1
	}
	return fmt.Sprintf("Dur|^1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[Dur](f()), hit(Dur(^1), f()), infer(func() Dur { return ^1 }), f, g(false, 0), g(false, 0))
}

func u0127() string {
	f := func() uint { return 7 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uint|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(7), f()), infer(func() uint { return 7 }), f, g(false, 0), g(false, 0))
}

func u0128() string {
	f := func() uint { return 1 + 2 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uint|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(1+2), f()), infer(func() uint { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0129() string {
	f := func() uint { return 1 << 3 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uint|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(1<<3), f()), infer(func() uint { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0130() string {
	f := func() uint { return 6 / 2.0 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uint|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(6/2.0), f()), infer(func() uint { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0131() string {
	f := func() uint { return 'a' }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uint|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint('a'), f()), infer(func() uint { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0132() string {
	f := func() uint { return 'a' + 1 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uint|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint('a'+1), f()), infer(func() uint { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0133() string {
	f := func() uint { return 2 * 1.5 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uint|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(2*1.5), f()), infer(func() uint { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0134() string {
	f := func() uint { return k }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uint|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(k), f()), infer(func() uint { return k }), f, g(false, 0), g(false, 0))
}

func u0135() string {
	f := func() uint { return k + 1 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uint|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(k+1), f()), infer(func() uint { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0136() string {
	f := func() uint { return 7 % 4 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uint|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(7%4), f()), infer(func() uint { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0137() string {
	f := func() uint { return (3) }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uint|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint((3)), f()), infer(func() uint { return (3) }), f, g(false, 0), g(false, 0))
}

func u0138() string {
	f := func() uint { return 10 - 3*2 }
	g := func(c bool, x uint) uint {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uint|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint](f()), hit(uint(10-3*2), f()), infer(func() uint { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0139() string {
	f := func() uint8 { return 7 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uint8|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(7), f()), infer(func() uint8 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0140() string {
	f := func() uint8 { return 1 + 2 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uint8|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(1+2), f()), infer(func() uint8 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0141() string {
	f := func() uint8 { return 1 << 3 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uint8|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(1<<3), f()), infer(func() uint8 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0142() string {
	f := func() uint8 { return 6 / 2.0 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uint8|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(6/2.0), f()), infer(func() uint8 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0143() string {
	f := func() uint8 { return 'a' }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uint8|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8('a'), f()), infer(func() uint8 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0144() string {
	f := func() uint8 { return 'a' + 1 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uint8|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8('a'+1), f()), infer(func() uint8 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0145() string {
	f := func() uint8 { return 2 * 1.5 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uint8|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(2*1.5), f()), infer(func() uint8 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0146() string {
	f := func() uint8 { return k }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uint8|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(k), f()), infer(func() uint8 { return k }), f, g(false, 0), g(false, 0))
}

func u0147() string {
	f := func() uint8 { return k + 1 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uint8|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(k+1), f()), infer(func() uint8 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0148() string {
	f := func() uint8 { return 7 % 4 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uint8|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(7%4), f()), infer(func() uint8 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0149() string {
	f := func() uint8 { return (3) }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uint8|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8((3)), f()), infer(func() uint8 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0150() string {
	f := func() uint8 { return 10 - 3*2 }
	g := func(c bool, x uint8) uint8 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uint8|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint8](f()), hit(uint8(10-3*2), f()), infer(func() uint8 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0151() string {
	f := func() uint16 { return 7 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uint16|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(7), f()), infer(func() uint16 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0152() string {
	f := func() uint16 { return 1 + 2 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uint16|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(1+2), f()), infer(func() uint16 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0153() string {
	f := func() uint16 { return 1 << 3 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uint16|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(1<<3), f()), infer(func() uint16 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0154() string {
	f := func() uint16 { return 6 / 2.0 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uint16|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(6/2.0), f()), infer(func() uint16 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0155() string {
	f := func() uint16 { return 'a' }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uint16|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16('a'), f()), infer(func() uint16 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0156() string {
	f := func() uint16 { return 'a' + 1 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uint16|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16('a'+1), f()), infer(func() uint16 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0157() string {
	f := func() uint16 { return 2 * 1.5 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uint16|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(2*1.5), f()), infer(func() uint16 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0158() string {
	f := func() uint16 { return k }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uint16|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(k), f()), infer(func() uint16 { return k }), f, g(false, 0), g(false, 0))
}

func u0159() string {
	f := func() uint16 { return k + 1 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uint16|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(k+1), f()), infer(func() uint16 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0160() string {
	f := func() uint16 { return 7 % 4 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uint16|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(7%4), f()), infer(func() uint16 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0161() string {
	f := func() uint16 { return (3) }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uint16|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16((3)), f()), infer(func() uint16 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0162() string {
	f := func() uint16 { return 10 - 3*2 }
	g := func(c bool, x uint16) uint16 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uint16|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint16](f()), hit(uint16(10-3*2), f()), infer(func() uint16 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0163() string {
	f := func() uint32 { return 7 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uint32|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(7), f()), infer(func() uint32 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0164() string {
	f := func() uint32 { return 1 + 2 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uint32|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(1+2), f()), infer(func() uint32 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0165() string {
	f := func() uint32 { return 1 << 3 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uint32|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(1<<3), f()), infer(func() uint32 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0166() string {
	f := func() uint32 { return 6 / 2.0 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uint32|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(6/2.0), f()), infer(func() uint32 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0167() string {
	f := func() uint32 { return 'a' }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uint32|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32('a'), f()), infer(func() uint32 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0168() string {
	f := func() uint32 { return 'a' + 1 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uint32|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32('a'+1), f()), infer(func() uint32 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0169() string {
	f := func() uint32 { return 2 * 1.5 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uint32|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(2*1.5), f()), infer(func() uint32 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0170() string {
	f := func() uint32 { return k }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uint32|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(k), f()), infer(func() uint32 { return k }), f, g(false, 0), g(false, 0))
}

func u0171() string {
	f := func() uint32 { return k + 1 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uint32|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(k+1), f()), infer(func() uint32 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0172() string {
	f := func() uint32 { return 7 % 4 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uint32|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(7%4), f()), infer(func() uint32 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0173() string {
	f := func() uint32 { return (3) }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uint32|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32((3)), f()), infer(func() uint32 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0174() string {
	f := func() uint32 { return 10 - 3*2 }
	g := func(c bool, x uint32) uint32 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uint32|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint32](f()), hit(uint32(10-3*2), f()), infer(func() uint32 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0175() string {
	f := func() uint64 { return 7 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uint64|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(7), f()), infer(func() uint64 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0176() string {
	f := func() uint64 { return 1 + 2 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uint64|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(1+2), f()), infer(func() uint64 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0177() string {
	f := func() uint64 { return 1 << 3 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uint64|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(1<<3), f()), infer(func() uint64 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0178() string {
	f := func() uint64 { return 6 / 2.0 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uint64|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(6/2.0), f()), infer(func() uint64 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0179() string {
	f := func() uint64 { return 'a' }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uint64|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64('a'), f()), infer(func() uint64 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0180() string {
	f := func() uint64 { return 'a' + 1 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uint64|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64('a'+1), f()), infer(func() uint64 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0181() string {
	f := func() uint64 { return 2 * 1.5 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uint64|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(2*1.5), f()), infer(func() uint64 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0182() string {
	f := func() uint64 { return k }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uint64|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(k), f()), infer(func() uint64 { return k }), f, g(false, 0), g(false, 0))
}

func u0183() string {
	f := func() uint64 { return k + 1 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uint64|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(k+1), f()), infer(func() uint64 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0184() string {
	f := func() uint64 { return 7 % 4 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uint64|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(7%4), f()), infer(func() uint64 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0185() string {
	f := func() uint64 { return (3) }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uint64|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64((3)), f()), infer(func() uint64 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0186() string {
	f := func() uint64 { return 10 - 3*2 }
	g := func(c bool, x uint64) uint64 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uint64|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uint64](f()), hit(uint64(10-3*2), f()), infer(func() uint64 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0187() string {
	f := func() uintptr { return 7 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("uintptr|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(7), f()), infer(func() uintptr { return 7 }), f, g(false, 0), g(false, 0))
}

func u0188() string {
	f := func() uintptr { return 1 + 2 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("uintptr|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(1+2), f()), infer(func() uintptr { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0189() string {
	f := func() uintptr { return 1 << 3 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("uintptr|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(1<<3), f()), infer(func() uintptr { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0190() string {
	f := func() uintptr { return 6 / 2.0 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("uintptr|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(6/2.0), f()), infer(func() uintptr { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0191() string {
	f := func() uintptr { return 'a' }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("uintptr|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr('a'), f()), infer(func() uintptr { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0192() string {
	f := func() uintptr { return 'a' + 1 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("uintptr|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr('a'+1), f()), infer(func() uintptr { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0193() string {
	f := func() uintptr { return 2 * 1.5 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("uintptr|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(2*1.5), f()), infer(func() uintptr { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0194() string {
	f := func() uintptr { return k }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("uintptr|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(k), f()), infer(func() uintptr { return k }), f, g(false, 0), g(false, 0))
}

func u0195() string {
	f := func() uintptr { return k + 1 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("uintptr|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(k+1), f()), infer(func() uintptr { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0196() string {
	f := func() uintptr { return 7 % 4 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("uintptr|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(7%4), f()), infer(func() uintptr { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0197() string {
	f := func() uintptr { return (3) }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("uintptr|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr((3)), f()), infer(func() uintptr { return (3) }), f, g(false, 0), g(false, 0))
}

func u0198() string {
	f := func() uintptr { return 10 - 3*2 }
	g := func(c bool, x uintptr) uintptr {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("uintptr|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[uintptr](f()), hit(uintptr(10-3*2), f()), infer(func() uintptr { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0199() string {
	f := func() MyU8 { return 7 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyU8|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(7), f()), infer(func() MyU8 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0200() string {
	f := func() MyU8 { return 1 + 2 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyU8|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(1+2), f()), infer(func() MyU8 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0201() string {
	f := func() MyU8 { return 1 << 3 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyU8|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(1<<3), f()), infer(func() MyU8 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0202() string {
	f := func() MyU8 { return 6 / 2.0 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyU8|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(6/2.0), f()), infer(func() MyU8 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0203() string {
	f := func() MyU8 { return 'a' }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyU8|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8('a'), f()), infer(func() MyU8 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0204() string {
	f := func() MyU8 { return 'a' + 1 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("MyU8|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8('a'+1), f()), infer(func() MyU8 { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0205() string {
	f := func() MyU8 { return 2 * 1.5 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("MyU8|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(2*1.5), f()), infer(func() MyU8 { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0206() string {
	f := func() MyU8 { return k }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyU8|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(k), f()), infer(func() MyU8 { return k }), f, g(false, 0), g(false, 0))
}

func u0207() string {
	f := func() MyU8 { return k + 1 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyU8|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(k+1), f()), infer(func() MyU8 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0208() string {
	f := func() MyU8 { return 7 % 4 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("MyU8|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(7%4), f()), infer(func() MyU8 { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0209() string {
	f := func() MyU8 { return (3) }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("MyU8|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8((3)), f()), infer(func() MyU8 { return (3) }), f, g(false, 0), g(false, 0))
}

func u0210() string {
	f := func() MyU8 { return 10 - 3*2 }
	g := func(c bool, x MyU8) MyU8 {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("MyU8|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU8](f()), hit(MyU8(10-3*2), f()), infer(func() MyU8 { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0211() string {
	f := func() MyU { return 7 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyU|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(7), f()), infer(func() MyU { return 7 }), f, g(false, 0), g(false, 0))
}

func u0212() string {
	f := func() MyU { return 1 + 2 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyU|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(1+2), f()), infer(func() MyU { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0213() string {
	f := func() MyU { return 1 << 3 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyU|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(1<<3), f()), infer(func() MyU { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0214() string {
	f := func() MyU { return 6 / 2.0 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyU|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(6/2.0), f()), infer(func() MyU { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0215() string {
	f := func() MyU { return 'a' }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyU|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU('a'), f()), infer(func() MyU { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0216() string {
	f := func() MyU { return 'a' + 1 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 'a' + 1
	}
	return fmt.Sprintf("MyU|'a' + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU('a'+1), f()), infer(func() MyU { return 'a' + 1 }), f, g(false, 0), g(false, 0))
}

func u0217() string {
	f := func() MyU { return 2 * 1.5 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 2 * 1.5
	}
	return fmt.Sprintf("MyU|2 * 1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(2*1.5), f()), infer(func() MyU { return 2 * 1.5 }), f, g(false, 0), g(false, 0))
}

func u0218() string {
	f := func() MyU { return k }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyU|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(k), f()), infer(func() MyU { return k }), f, g(false, 0), g(false, 0))
}

func u0219() string {
	f := func() MyU { return k + 1 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyU|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(k+1), f()), infer(func() MyU { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0220() string {
	f := func() MyU { return 7 % 4 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 7 % 4
	}
	return fmt.Sprintf("MyU|7 %% 4|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(7%4), f()), infer(func() MyU { return 7 % 4 }), f, g(false, 0), g(false, 0))
}

func u0221() string {
	f := func() MyU { return (3) }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return (3)
	}
	return fmt.Sprintf("MyU|(3)|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU((3)), f()), infer(func() MyU { return (3) }), f, g(false, 0), g(false, 0))
}

func u0222() string {
	f := func() MyU { return 10 - 3*2 }
	g := func(c bool, x MyU) MyU {
		if c {
			return x
		}
		return 10 - 3*2
	}
	return fmt.Sprintf("MyU|10 - 3*2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyU](f()), hit(MyU(10-3*2), f()), infer(func() MyU { return 10 - 3*2 }), f, g(false, 0), g(false, 0))
}

func u0223() string {
	f := func() float32 { return 7 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("float32|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(7), f()), infer(func() float32 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0224() string {
	f := func() float32 { return 1 + 2 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("float32|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(1+2), f()), infer(func() float32 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0225() string {
	f := func() float32 { return 1 << 3 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("float32|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(1<<3), f()), infer(func() float32 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0226() string {
	f := func() float32 { return 6 / 2.0 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("float32|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(6/2.0), f()), infer(func() float32 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0227() string {
	f := func() float32 { return 1 / 2 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 1 / 2
	}
	return fmt.Sprintf("float32|1 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(1/2), f()), infer(func() float32 { return 1 / 2 }), f, g(false, 0), g(false, 0))
}

func u0228() string {
	f := func() float32 { return 0.5 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 0.5
	}
	return fmt.Sprintf("float32|0.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(0.5), f()), infer(func() float32 { return 0.5 }), f, g(false, 0), g(false, 0))
}

func u0229() string {
	f := func() float32 { return 1.5 + 1 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("float32|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(1.5+1), f()), infer(func() float32 { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0230() string {
	f := func() float32 { return 'a' }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("float32|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32('a'), f()), infer(func() float32 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0231() string {
	f := func() float32 { return -5 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("float32|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(-5), f()), infer(func() float32 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0232() string {
	f := func() float32 { return k }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("float32|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(k), f()), infer(func() float32 { return k }), f, g(false, 0), g(false, 0))
}

func u0233() string {
	f := func() float32 { return k + 1 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("float32|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(k+1), f()), infer(func() float32 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0234() string {
	f := func() float32 { return kf }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return kf
	}
	return fmt.Sprintf("float32|kf|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(kf), f()), infer(func() float32 { return kf }), f, g(false, 0), g(false, 0))
}

func u0235() string {
	f := func() float32 { return kf * 2 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("float32|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(kf*2), f()), infer(func() float32 { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0236() string {
	f := func() float32 { return 1e3 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 1e3
	}
	return fmt.Sprintf("float32|1e3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(1e3), f()), infer(func() float32 { return 1e3 }), f, g(false, 0), g(false, 0))
}

func u0237() string {
	f := func() float32 { return 3 / 2 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return 3 / 2
	}
	return fmt.Sprintf("float32|3 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(3/2), f()), infer(func() float32 { return 3 / 2 }), f, g(false, 0), g(false, 0))
}

func u0238() string {
	f := func() float32 { return -0.25 }
	g := func(c bool, x float32) float32 {
		if c {
			return x
		}
		return -0.25
	}
	return fmt.Sprintf("float32|-0.25|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float32](f()), hit(float32(-0.25), f()), infer(func() float32 { return -0.25 }), f, g(false, 0), g(false, 0))
}

func u0239() string {
	f := func() float64 { return 7 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("float64|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(7), f()), infer(func() float64 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0240() string {
	f := func() float64 { return 1 + 2 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("float64|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(1+2), f()), infer(func() float64 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0241() string {
	f := func() float64 { return 1 << 3 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("float64|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(1<<3), f()), infer(func() float64 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0242() string {
	f := func() float64 { return 6 / 2.0 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("float64|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(6/2.0), f()), infer(func() float64 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0243() string {
	f := func() float64 { return 1 / 2 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 1 / 2
	}
	return fmt.Sprintf("float64|1 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(1/2), f()), infer(func() float64 { return 1 / 2 }), f, g(false, 0), g(false, 0))
}

func u0244() string {
	f := func() float64 { return 0.5 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 0.5
	}
	return fmt.Sprintf("float64|0.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(0.5), f()), infer(func() float64 { return 0.5 }), f, g(false, 0), g(false, 0))
}

func u0245() string {
	f := func() float64 { return 1.5 + 1 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("float64|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(1.5+1), f()), infer(func() float64 { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0246() string {
	f := func() float64 { return 'a' }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("float64|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64('a'), f()), infer(func() float64 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0247() string {
	f := func() float64 { return -5 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("float64|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(-5), f()), infer(func() float64 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0248() string {
	f := func() float64 { return k }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("float64|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(k), f()), infer(func() float64 { return k }), f, g(false, 0), g(false, 0))
}

func u0249() string {
	f := func() float64 { return k + 1 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("float64|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(k+1), f()), infer(func() float64 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0250() string {
	f := func() float64 { return kf }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return kf
	}
	return fmt.Sprintf("float64|kf|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(kf), f()), infer(func() float64 { return kf }), f, g(false, 0), g(false, 0))
}

func u0251() string {
	f := func() float64 { return kf * 2 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("float64|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(kf*2), f()), infer(func() float64 { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0252() string {
	f := func() float64 { return 1e3 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 1e3
	}
	return fmt.Sprintf("float64|1e3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(1e3), f()), infer(func() float64 { return 1e3 }), f, g(false, 0), g(false, 0))
}

func u0253() string {
	f := func() float64 { return 3 / 2 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return 3 / 2
	}
	return fmt.Sprintf("float64|3 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(3/2), f()), infer(func() float64 { return 3 / 2 }), f, g(false, 0), g(false, 0))
}

func u0254() string {
	f := func() float64 { return -0.25 }
	g := func(c bool, x float64) float64 {
		if c {
			return x
		}
		return -0.25
	}
	return fmt.Sprintf("float64|-0.25|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[float64](f()), hit(float64(-0.25), f()), infer(func() float64 { return -0.25 }), f, g(false, 0), g(false, 0))
}

func u0255() string {
	f := func() MyF { return 7 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyF|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(7), f()), infer(func() MyF { return 7 }), f, g(false, 0), g(false, 0))
}

func u0256() string {
	f := func() MyF { return 1 + 2 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyF|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(1+2), f()), infer(func() MyF { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0257() string {
	f := func() MyF { return 1 << 3 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyF|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(1<<3), f()), infer(func() MyF { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0258() string {
	f := func() MyF { return 6 / 2.0 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyF|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(6/2.0), f()), infer(func() MyF { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0259() string {
	f := func() MyF { return 1 / 2 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 1 / 2
	}
	return fmt.Sprintf("MyF|1 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(1/2), f()), infer(func() MyF { return 1 / 2 }), f, g(false, 0), g(false, 0))
}

func u0260() string {
	f := func() MyF { return 0.5 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 0.5
	}
	return fmt.Sprintf("MyF|0.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(0.5), f()), infer(func() MyF { return 0.5 }), f, g(false, 0), g(false, 0))
}

func u0261() string {
	f := func() MyF { return 1.5 + 1 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("MyF|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(1.5+1), f()), infer(func() MyF { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0262() string {
	f := func() MyF { return 'a' }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyF|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF('a'), f()), infer(func() MyF { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0263() string {
	f := func() MyF { return -5 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyF|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(-5), f()), infer(func() MyF { return -5 }), f, g(false, 0), g(false, 0))
}

func u0264() string {
	f := func() MyF { return k }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyF|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(k), f()), infer(func() MyF { return k }), f, g(false, 0), g(false, 0))
}

func u0265() string {
	f := func() MyF { return k + 1 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyF|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(k+1), f()), infer(func() MyF { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0266() string {
	f := func() MyF { return kf }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return kf
	}
	return fmt.Sprintf("MyF|kf|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(kf), f()), infer(func() MyF { return kf }), f, g(false, 0), g(false, 0))
}

func u0267() string {
	f := func() MyF { return kf * 2 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("MyF|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(kf*2), f()), infer(func() MyF { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0268() string {
	f := func() MyF { return 1e3 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 1e3
	}
	return fmt.Sprintf("MyF|1e3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(1e3), f()), infer(func() MyF { return 1e3 }), f, g(false, 0), g(false, 0))
}

func u0269() string {
	f := func() MyF { return 3 / 2 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return 3 / 2
	}
	return fmt.Sprintf("MyF|3 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(3/2), f()), infer(func() MyF { return 3 / 2 }), f, g(false, 0), g(false, 0))
}

func u0270() string {
	f := func() MyF { return -0.25 }
	g := func(c bool, x MyF) MyF {
		if c {
			return x
		}
		return -0.25
	}
	return fmt.Sprintf("MyF|-0.25|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF](f()), hit(MyF(-0.25), f()), infer(func() MyF { return -0.25 }), f, g(false, 0), g(false, 0))
}

func u0271() string {
	f := func() MyF32 { return 7 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyF32|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(7), f()), infer(func() MyF32 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0272() string {
	f := func() MyF32 { return 1 + 2 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyF32|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(1+2), f()), infer(func() MyF32 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0273() string {
	f := func() MyF32 { return 1 << 3 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 1 << 3
	}
	return fmt.Sprintf("MyF32|1 << 3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(1<<3), f()), infer(func() MyF32 { return 1 << 3 }), f, g(false, 0), g(false, 0))
}

func u0274() string {
	f := func() MyF32 { return 6 / 2.0 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 6 / 2.0
	}
	return fmt.Sprintf("MyF32|6 / 2.0|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(6/2.0), f()), infer(func() MyF32 { return 6 / 2.0 }), f, g(false, 0), g(false, 0))
}

func u0275() string {
	f := func() MyF32 { return 1 / 2 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 1 / 2
	}
	return fmt.Sprintf("MyF32|1 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(1/2), f()), infer(func() MyF32 { return 1 / 2 }), f, g(false, 0), g(false, 0))
}

func u0276() string {
	f := func() MyF32 { return 0.5 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 0.5
	}
	return fmt.Sprintf("MyF32|0.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(0.5), f()), infer(func() MyF32 { return 0.5 }), f, g(false, 0), g(false, 0))
}

func u0277() string {
	f := func() MyF32 { return 1.5 + 1 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("MyF32|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(1.5+1), f()), infer(func() MyF32 { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0278() string {
	f := func() MyF32 { return 'a' }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 'a'
	}
	return fmt.Sprintf("MyF32|'a'|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32('a'), f()), infer(func() MyF32 { return 'a' }), f, g(false, 0), g(false, 0))
}

func u0279() string {
	f := func() MyF32 { return -5 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyF32|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(-5), f()), infer(func() MyF32 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0280() string {
	f := func() MyF32 { return k }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyF32|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(k), f()), infer(func() MyF32 { return k }), f, g(false, 0), g(false, 0))
}

func u0281() string {
	f := func() MyF32 { return k + 1 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return k + 1
	}
	return fmt.Sprintf("MyF32|k + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(k+1), f()), infer(func() MyF32 { return k + 1 }), f, g(false, 0), g(false, 0))
}

func u0282() string {
	f := func() MyF32 { return kf }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return kf
	}
	return fmt.Sprintf("MyF32|kf|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(kf), f()), infer(func() MyF32 { return kf }), f, g(false, 0), g(false, 0))
}

func u0283() string {
	f := func() MyF32 { return kf * 2 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("MyF32|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(kf*2), f()), infer(func() MyF32 { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0284() string {
	f := func() MyF32 { return 1e3 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 1e3
	}
	return fmt.Sprintf("MyF32|1e3|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(1e3), f()), infer(func() MyF32 { return 1e3 }), f, g(false, 0), g(false, 0))
}

func u0285() string {
	f := func() MyF32 { return 3 / 2 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return 3 / 2
	}
	return fmt.Sprintf("MyF32|3 / 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(3/2), f()), infer(func() MyF32 { return 3 / 2 }), f, g(false, 0), g(false, 0))
}

func u0286() string {
	f := func() MyF32 { return -0.25 }
	g := func(c bool, x MyF32) MyF32 {
		if c {
			return x
		}
		return -0.25
	}
	return fmt.Sprintf("MyF32|-0.25|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyF32](f()), hit(MyF32(-0.25), f()), infer(func() MyF32 { return -0.25 }), f, g(false, 0), g(false, 0))
}

func u0287() string {
	f := func() complex64 { return 7 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("complex64|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(7), f()), infer(func() complex64 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0288() string {
	f := func() complex64 { return 1 + 2 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("complex64|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(1+2), f()), infer(func() complex64 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0289() string {
	f := func() complex64 { return 1 + 2i }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 1 + 2i
	}
	return fmt.Sprintf("complex64|1 + 2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(1+2i), f()), infer(func() complex64 { return 1 + 2i }), f, g(false, 0), g(false, 0))
}

func u0290() string {
	f := func() complex64 { return 2i }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 2i
	}
	return fmt.Sprintf("complex64|2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(2i), f()), infer(func() complex64 { return 2i }), f, g(false, 0), g(false, 0))
}

func u0291() string {
	f := func() complex64 { return 1.5 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 1.5
	}
	return fmt.Sprintf("complex64|1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(1.5), f()), infer(func() complex64 { return 1.5 }), f, g(false, 0), g(false, 0))
}

func u0292() string {
	f := func() complex64 { return k }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("complex64|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(k), f()), infer(func() complex64 { return k }), f, g(false, 0), g(false, 0))
}

func u0293() string {
	f := func() complex64 { return kf * 2 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("complex64|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(kf*2), f()), infer(func() complex64 { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0294() string {
	f := func() complex64 { return -5 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("complex64|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(-5), f()), infer(func() complex64 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0295() string {
	f := func() complex64 { return (1 + 2i) * 2 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return (1 + 2i) * 2
	}
	return fmt.Sprintf("complex64|(1 + 2i) * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64((1+2i)*2), f()), infer(func() complex64 { return (1 + 2i) * 2 }), f, g(false, 0), g(false, 0))
}

func u0296() string {
	f := func() complex64 { return 1.5 + 1 }
	g := func(c bool, x complex64) complex64 {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("complex64|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex64](f()), hit(complex64(1.5+1), f()), infer(func() complex64 { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0297() string {
	f := func() complex128 { return 7 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("complex128|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(7), f()), infer(func() complex128 { return 7 }), f, g(false, 0), g(false, 0))
}

func u0298() string {
	f := func() complex128 { return 1 + 2 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("complex128|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(1+2), f()), infer(func() complex128 { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0299() string {
	f := func() complex128 { return 1 + 2i }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 1 + 2i
	}
	return fmt.Sprintf("complex128|1 + 2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(1+2i), f()), infer(func() complex128 { return 1 + 2i }), f, g(false, 0), g(false, 0))
}

func u0300() string {
	f := func() complex128 { return 2i }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 2i
	}
	return fmt.Sprintf("complex128|2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(2i), f()), infer(func() complex128 { return 2i }), f, g(false, 0), g(false, 0))
}

func u0301() string {
	f := func() complex128 { return 1.5 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 1.5
	}
	return fmt.Sprintf("complex128|1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(1.5), f()), infer(func() complex128 { return 1.5 }), f, g(false, 0), g(false, 0))
}

func u0302() string {
	f := func() complex128 { return k }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("complex128|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(k), f()), infer(func() complex128 { return k }), f, g(false, 0), g(false, 0))
}

func u0303() string {
	f := func() complex128 { return kf * 2 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("complex128|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(kf*2), f()), infer(func() complex128 { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0304() string {
	f := func() complex128 { return -5 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("complex128|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(-5), f()), infer(func() complex128 { return -5 }), f, g(false, 0), g(false, 0))
}

func u0305() string {
	f := func() complex128 { return (1 + 2i) * 2 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return (1 + 2i) * 2
	}
	return fmt.Sprintf("complex128|(1 + 2i) * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128((1+2i)*2), f()), infer(func() complex128 { return (1 + 2i) * 2 }), f, g(false, 0), g(false, 0))
}

func u0306() string {
	f := func() complex128 { return 1.5 + 1 }
	g := func(c bool, x complex128) complex128 {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("complex128|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[complex128](f()), hit(complex128(1.5+1), f()), infer(func() complex128 { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func u0307() string {
	f := func() MyC { return 7 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 7
	}
	return fmt.Sprintf("MyC|7|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(7), f()), infer(func() MyC { return 7 }), f, g(false, 0), g(false, 0))
}

func u0308() string {
	f := func() MyC { return 1 + 2 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 1 + 2
	}
	return fmt.Sprintf("MyC|1 + 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(1+2), f()), infer(func() MyC { return 1 + 2 }), f, g(false, 0), g(false, 0))
}

func u0309() string {
	f := func() MyC { return 1 + 2i }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 1 + 2i
	}
	return fmt.Sprintf("MyC|1 + 2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(1+2i), f()), infer(func() MyC { return 1 + 2i }), f, g(false, 0), g(false, 0))
}

func u0310() string {
	f := func() MyC { return 2i }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 2i
	}
	return fmt.Sprintf("MyC|2i|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(2i), f()), infer(func() MyC { return 2i }), f, g(false, 0), g(false, 0))
}

func u0311() string {
	f := func() MyC { return 1.5 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 1.5
	}
	return fmt.Sprintf("MyC|1.5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(1.5), f()), infer(func() MyC { return 1.5 }), f, g(false, 0), g(false, 0))
}

func u0312() string {
	f := func() MyC { return k }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return k
	}
	return fmt.Sprintf("MyC|k|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(k), f()), infer(func() MyC { return k }), f, g(false, 0), g(false, 0))
}

func u0313() string {
	f := func() MyC { return kf * 2 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return kf * 2
	}
	return fmt.Sprintf("MyC|kf * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(kf*2), f()), infer(func() MyC { return kf * 2 }), f, g(false, 0), g(false, 0))
}

func u0314() string {
	f := func() MyC { return -5 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return -5
	}
	return fmt.Sprintf("MyC|-5|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(-5), f()), infer(func() MyC { return -5 }), f, g(false, 0), g(false, 0))
}

func u0315() string {
	f := func() MyC { return (1 + 2i) * 2 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return (1 + 2i) * 2
	}
	return fmt.Sprintf("MyC|(1 + 2i) * 2|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC((1+2i)*2), f()), infer(func() MyC { return (1 + 2i) * 2 }), f, g(false, 0), g(false, 0))
}

func u0316() string {
	f := func() MyC { return 1.5 + 1 }
	g := func(c bool, x MyC) MyC {
		if c {
			return x
		}
		return 1.5 + 1
	}
	return fmt.Sprintf("MyC|1.5 + 1|%T=%v|%v|%v|%v|%T|%T=%v", f(), f(), is[MyC](f()), hit(MyC(1.5+1), f()), infer(func() MyC { return 1.5 + 1 }), f, g(false, 0), g(false, 0))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(25, u0025)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
	show(44, u0044)
	show(45, u0045)
	show(46, u0046)
	show(47, u0047)
	show(48, u0048)
	show(49, u0049)
	show(50, u0050)
	show(51, u0051)
	show(52, u0052)
	show(53, u0053)
	show(54, u0054)
	show(55, u0055)
	show(56, u0056)
	show(57, u0057)
	show(58, u0058)
	show(59, u0059)
	show(60, u0060)
	show(61, u0061)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(67, u0067)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(74, u0074)
	show(75, u0075)
	show(76, u0076)
	show(77, u0077)
	show(78, u0078)
	show(79, u0079)
	show(80, u0080)
	show(81, u0081)
	show(82, u0082)
	show(83, u0083)
	show(84, u0084)
	show(85, u0085)
	show(86, u0086)
	show(87, u0087)
	show(88, u0088)
	show(89, u0089)
	show(90, u0090)
	show(91, u0091)
	show(92, u0092)
	show(93, u0093)
	show(94, u0094)
	show(95, u0095)
	show(96, u0096)
	show(97, u0097)
	show(98, u0098)
	show(99, u0099)
	show(100, u0100)
	show(101, u0101)
	show(102, u0102)
	show(103, u0103)
	show(104, u0104)
	show(105, u0105)
	show(106, u0106)
	show(107, u0107)
	show(108, u0108)
	show(109, u0109)
	show(110, u0110)
	show(111, u0111)
	show(112, u0112)
	show(113, u0113)
	show(114, u0114)
	show(115, u0115)
	show(116, u0116)
	show(117, u0117)
	show(118, u0118)
	show(119, u0119)
	show(120, u0120)
	show(121, u0121)
	show(122, u0122)
	show(123, u0123)
	show(124, u0124)
	show(125, u0125)
	show(126, u0126)
	show(127, u0127)
	show(128, u0128)
	show(129, u0129)
	show(130, u0130)
	show(131, u0131)
	show(132, u0132)
	show(133, u0133)
	show(134, u0134)
	show(135, u0135)
	show(136, u0136)
	show(137, u0137)
	show(138, u0138)
	show(139, u0139)
	show(140, u0140)
	show(141, u0141)
	show(142, u0142)
	show(143, u0143)
	show(144, u0144)
	show(145, u0145)
	show(146, u0146)
	show(147, u0147)
	show(148, u0148)
	show(149, u0149)
	show(150, u0150)
	show(151, u0151)
	show(152, u0152)
	show(153, u0153)
	show(154, u0154)
	show(155, u0155)
	show(156, u0156)
	show(157, u0157)
	show(158, u0158)
	show(159, u0159)
	show(160, u0160)
	show(161, u0161)
	show(162, u0162)
	show(163, u0163)
	show(164, u0164)
	show(165, u0165)
	show(166, u0166)
	show(167, u0167)
	show(168, u0168)
	show(169, u0169)
	show(170, u0170)
	show(171, u0171)
	show(172, u0172)
	show(173, u0173)
	show(174, u0174)
	show(175, u0175)
	show(176, u0176)
	show(177, u0177)
	show(178, u0178)
	show(179, u0179)
	show(180, u0180)
	show(181, u0181)
	show(182, u0182)
	show(183, u0183)
	show(184, u0184)
	show(185, u0185)
	show(186, u0186)
	show(187, u0187)
	show(188, u0188)
	show(189, u0189)
	show(190, u0190)
	show(191, u0191)
	show(192, u0192)
	show(193, u0193)
	show(194, u0194)
	show(195, u0195)
	show(196, u0196)
	show(197, u0197)
	show(198, u0198)
	show(199, u0199)
	show(200, u0200)
	show(201, u0201)
	show(202, u0202)
	show(203, u0203)
	show(204, u0204)
	show(205, u0205)
	show(206, u0206)
	show(207, u0207)
	show(208, u0208)
	show(209, u0209)
	show(210, u0210)
	show(211, u0211)
	show(212, u0212)
	show(213, u0213)
	show(214, u0214)
	show(215, u0215)
	show(216, u0216)
	show(217, u0217)
	show(218, u0218)
	show(219, u0219)
	show(220, u0220)
	show(221, u0221)
	show(222, u0222)
	show(223, u0223)
	show(224, u0224)
	show(225, u0225)
	show(226, u0226)
	show(227, u0227)
	show(228, u0228)
	show(229, u0229)
	show(230, u0230)
	show(231, u0231)
	show(232, u0232)
	show(233, u0233)
	show(234, u0234)
	show(235, u0235)
	show(236, u0236)
	show(237, u0237)
	show(238, u0238)
	show(239, u0239)
	show(240, u0240)
	show(241, u0241)
	show(242, u0242)
	show(243, u0243)
	show(244, u0244)
	show(245, u0245)
	show(246, u0246)
	show(247, u0247)
	show(248, u0248)
	show(249, u0249)
	show(250, u0250)
	show(251, u0251)
	show(252, u0252)
	show(253, u0253)
	show(254, u0254)
	show(255, u0255)
	show(256, u0256)
	show(257, u0257)
	show(258, u0258)
	show(259, u0259)
	show(260, u0260)
	show(261, u0261)
	show(262, u0262)
	show(263, u0263)
	show(264, u0264)
	show(265, u0265)
	show(266, u0266)
	show(267, u0267)
	show(268, u0268)
	show(269, u0269)
	show(270, u0270)
	show(271, u0271)
	show(272, u0272)
	show(273, u0273)
	show(274, u0274)
	show(275, u0275)
	show(276, u0276)
	show(277, u0277)
	show(278, u0278)
	show(279, u0279)
	show(280, u0280)
	show(281, u0281)
	show(282, u0282)
	show(283, u0283)
	show(284, u0284)
	show(285, u0285)
	show(286, u0286)
	show(287, u0287)
	show(288, u0288)
	show(289, u0289)
	show(290, u0290)
	show(291, u0291)
	show(292, u0292)
	show(293, u0293)
	show(294, u0294)
	show(295, u0295)
	show(296, u0296)
	show(297, u0297)
	show(298, u0298)
	show(299, u0299)
	show(300, u0300)
	show(301, u0301)
	show(302, u0302)
	show(303, u0303)
	show(304, u0304)
	show(305, u0305)
	show(306, u0306)
	show(307, u0307)
	show(308, u0308)
	show(309, u0309)
	show(310, u0310)
	show(311, u0311)
	show(312, u0312)
	show(313, u0313)
	show(314, u0314)
	show(315, u0315)
	show(316, u0316)
}
