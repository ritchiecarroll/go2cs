package main

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"unsafe"
)

// A slice of one struct type read as a slice of another with the same fields, the form Kubernetes' conversion-gen emits:
// `out.Env = *(*[]api.ExecEnvVar)(unsafe.Pointer(&in.Env))`. Go's two slices share one array.

type EnvA struct{ Name, Value string }
type EnvB struct{ Name, Value string }

type NumA struct {
	N int32
	F float64
}
type NumB struct {
	N int32
	F float64
}

type TreeA struct {
	Name string
	Kids []TreeA
}
type TreeB struct {
	Name string
	Kids []TreeB
}

type Str string

// One size, other offsets: Go reads the bytes where they lie, whatever the fields are called.
type HeadA struct {
	A, B int32
	C    int64
}
type HeadB struct {
	C    int64
	A, B int32
}
type PadA struct {
	A int32
	B int64
}
type PadB struct {
	B int64
	A int32
}
type SwapA struct{ First, Second string }
type SwapB struct{ Second, First string }

type KeyA struct {
	K [3]byte
	N string
}
type KeyB struct {
	K [3]byte
	N string
}

// A struct whose array field is another length, read through a pointer: Go reads 4 elements, past the [3]byte it
// was given. The bytes past it are not Go's to promise, so a line prints only the length, or that the read was
// refused by name, which go2cs does for a length it cannot alias.
type Key3 struct{ K [3]byte }
type Key4 struct{ K [4]byte }

// The same with an array of arrays, where the inner length or the outer one differs. Row 1 of a [2][4]byte starts
// at byte 4 of the [2][3]byte's six, so Go reads its first element as the source's 6.
type Grid23 struct{ K [2][3]byte }
type Grid24 struct{ K [2][4]byte }
type Grid32 struct{ K [3][2]byte }
type Grid42 struct{ K [4][2]byte }

type ConfigA struct {
	Command string
	Args    []string
	Env     []EnvA
	Deep    [][]EnvA
	Pair    [2]EnvA
}
type ConfigB struct {
	Command string
	Args    []string
	Env     []EnvB
	Deep    [][]EnvB
	Pair    [2]EnvB
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func fourOrRefused(f func() int) string { return wantOrRefused(4, f) }

// wantOrRefused prints "<want> or refused" for Go's answer and for a refusal by name, and any other answer as itself.
func wantOrRefused(want int, f func() int) (s string) {
	same := fmt.Sprintf("%d or refused", want)
	defer func() {
		if r := recover(); r != nil {
			s = same
			if strings.Contains(fmt.Sprint(r), "index out of range") {
				s = "index out of range"
			}
		}
	}()
	if n := f(); n != want {
		return fmt.Sprint(n)
	}
	return same
}

func live() []EnvA {
	s := make([]EnvA, 2, 4)
	s[0], s[1] = EnvA{"a", "1"}, EnvA{"b", "2"}
	return s
}

func main() {
	try("nil", func() any {
		var in ConfigA
		out := *(*[]EnvB)(unsafe.Pointer(&in.Env))
		return fmt.Sprint(out == nil, len(out), cap(out))
	})
	try("empty", func() any {
		in := ConfigA{Env: []EnvA{}}
		out := *(*[]EnvB)(unsafe.Pointer(&in.Env))
		return fmt.Sprint(out == nil, len(out))
	})
	try("read", func() any {
		in := ConfigA{Env: live()}
		out := *(*[]EnvB)(unsafe.Pointer(&in.Env))
		return fmt.Sprint(out, len(out), cap(out))
	})
	try("stored pointer", func() any {
		in := ConfigA{Env: live()}
		p := unsafe.Pointer(&in.Env)
		v := (*[]EnvB)(p)
		(*v)[0].Name = "stored"
		*v = append(*v, EnvB{"c", "3"})
		return fmt.Sprint(in.Env)
	})
	try("write both ways", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		v[0].Value = "view"
		s[1] = EnvA{"c", "source"}
		return fmt.Sprint(s, v)
	})
	try("pointer to element", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		p := &v[1]
		p.Name = "through"
		return fmt.Sprint(s)
	})
	try("append within capacity", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		v = append(v, EnvB{"c", "3"})
		return fmt.Sprint(s[:3], len(s), v)
	})
	try("append within capacity, through the source", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		s = append(s, EnvA{"c", "source"})
		return fmt.Sprint(v[:3], len(v), cap(v))
	})
	try("append past capacity", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		v = append(v, EnvB{"c", "3"}, EnvB{"d", "4"}, EnvB{"e", "5"})
		v[0].Name = "moved"
		return fmt.Sprint(s, v)
	})
	try("store through the pointer", func() any {
		s := live()
		p := (*[]EnvB)(unsafe.Pointer(&s))
		*p = append(*p, EnvB{"c", "3"})
		*p = (*p)[1:]
		return fmt.Sprint(s, len(s), cap(s))
	})
	try("store an ordinary slice", func() any {
		s := live()
		*(*[]EnvB)(unsafe.Pointer(&s)) = []EnvB{{"x", "y"}}
		s = append(s, EnvA{"z", "w"})
		return fmt.Sprint(s)
	})
	try("copy", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		own := make([]EnvB, 2)
		n := copy(own, v)
		own[0].Name = "own"
		m := copy(v, own)
		return fmt.Sprint(n, m, s, own)
	})
	try("range and reslice", func() any {
		s := live()
		v := (*(*[]EnvB)(unsafe.Pointer(&s)))[1:]
		r := ""
		for i, e := range v {
			r += fmt.Sprint(i, e.Name, e.Value)
		}
		return r
	})
	try("sub-slice shares", func() any {
		s := live()
		v := (*(*[]EnvB)(unsafe.Pointer(&s)))[1:2:3]
		v[0].Name = "sub"
		first := fmt.Sprint(s)
		s[1:][0].Value = "source"
		v = append(v, EnvB{"c", "3"})
		v = append(v[1:], EnvB{"own", "array"})
		v[0].Name = "apart"
		return fmt.Sprint(first, s[:3], v)
	})
	try("slices and sort", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		c := slices.Clone(v)
		sort.Slice(v, func(i, j int) bool { return v[i].Name > v[j].Name })
		slices.Reverse(c)
		return fmt.Sprint(s, c, slices.Equal(v, c), slices.Contains(v, EnvB{"a", "1"}))
	})
	try("reflect", func() any {
		s := live()
		v := reflect.ValueOf(*(*[]EnvB)(unsafe.Pointer(&s)))
		v.Index(0).Field(1).SetString("set")
		w := reflect.Append(v, reflect.ValueOf(EnvB{"r", "r"}))
		return fmt.Sprint(v.Type(), v.Len(), s, w.Len(), w.Interface().([]EnvB)[2], reflect.DeepEqual(v.Interface(), []EnvB{{"a", "set"}, {"b", "2"}}))
	})
	try("data pointer", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		return unsafe.Pointer(unsafe.SliceData(s)) == unsafe.Pointer(unsafe.SliceData(v))
	})
	try("interface", func() any {
		s := live()
		var i any = *(*[]EnvB)(unsafe.Pointer(&s))
		_, isA := i.([]EnvA)
		b, isB := i.([]EnvB)
		return fmt.Sprintf("%v %v %T %v", isA, isB, i, b)
	})
	try("collected", func() any {
		s := live()
		v := *(*[]EnvB)(unsafe.Pointer(&s))
		s = nil
		var keep [][]byte
		for i := range 2000 {
			v[i%2].Value = fmt.Sprint("v", i)
			keep = append(keep, make([]byte, 4096))
		}
		runtime.GC()
		return fmt.Sprint(v, len(keep))
	})
	try("numbers", func() any {
		s := []NumA{{1, 1.5}, {2, 2.5}}
		v := *(*[]NumB)(unsafe.Pointer(&s))
		v[1].N = 9
		return fmt.Sprint(s, v)
	})
	try("other offsets", func() any {
		s := []HeadA{{1, 2, 3}, {-4, 5, -6}}
		v := *(*[]HeadB)(unsafe.Pointer(&s))
		read := fmt.Sprint(v)
		v[0].C = 7<<32 | 8
		s[1].C = 9<<32 | 10
		return fmt.Sprint(read, s, v)
	})
	try("other offsets, padded", func() any {
		s := []PadA{{1, 2}, {-3, 5<<32 | 4}}
		v := *(*[]PadB)(unsafe.Pointer(&s))
		read := fmt.Sprint(int32(v[0].B), v[0].A, int32(v[1].B), v[1].A)
		v[0].A = 6
		return fmt.Sprint(read, int32(s[0].B))
	})
	try("other names", func() any {
		s := []SwapA{{"1st", "2nd"}}
		v := *(*[]SwapB)(unsafe.Pointer(&s))
		v[0].First = "last"
		return fmt.Sprintf("%+v %+v", s, v)
	})
	try("array field", func() any {
		s := make([]KeyA, 2)
		v := *(*[]KeyB)(unsafe.Pointer(&s))
		v[0].K[1] = 7
		s[1].K[2] = 8
		e := v[1]
		e.K[0] = 9
		return fmt.Sprint(s, v, e)
	})
	try("strings", func() any {
		s := []Str{"a", "b"}
		v := *(*[]string)(unsafe.Pointer(&s))
		v[0] = "x"
		w := *(*[]Str)(unsafe.Pointer(&v))
		w[1] = "y"
		return fmt.Sprint(s, v, w)
	})
	try("signs", func() any {
		s := []int32{-1, 2}
		v := *(*[]uint32)(unsafe.Pointer(&s))
		v[1] = 1 << 31
		return fmt.Sprint(s, v)
	})
	try("recursive", func() any {
		s := []TreeA{{"root", []TreeA{{"kid", nil}}}}
		v := *(*[]TreeB)(unsafe.Pointer(&s))
		v[0].Kids[0].Name = "renamed"
		return fmt.Sprint(s, v)
	})
	try("whole struct", func() any {
		in := ConfigA{"run", []string{"-v"}, live(), [][]EnvA{live()}, [2]EnvA{{"p", "q"}}}
		out := *(*ConfigB)(unsafe.Pointer(&in))
		out.Env[0].Name = "shared"
		out.Deep[0][1].Value = "deep"
		out.Pair[0].Name = "copied"
		return fmt.Sprint(in, out)
	})
	try("pointer form, another length", func() any {
		k := Key3{K: [3]byte{1, 2, 3}}
		v := (*Key4)(unsafe.Pointer(&k))
		count := 0
		return fmt.Sprintf("%s, %s, %s, %s",
			fourOrRefused(func() int { return len(v.K[:]) }),
			fourOrRefused(func() int {
				for range v.K[:] {
					count++
				}
				return count
			}),
			fourOrRefused(func() int { a := v.K; return len(a[:]) }),
			fourOrRefused(func() int { i := 3; _ = v.K[i]; return 4 }),
		)
	})
	try("many dimensions, another length", func() any {
		g := Grid23{K: [2][3]byte{{1, 2, 3}, {5, 6, 7}}}
		v := (*Grid24)(unsafe.Pointer(&g))
		h := Grid32{K: [3][2]byte{{1, 2}, {3, 4}, {5, 6}}}
		w := (*Grid42)(unsafe.Pointer(&h))
		return fmt.Sprintf("%s, %s, %s",
			fourOrRefused(func() int { return len(v.K[0][:]) }),
			wantOrRefused(6, func() int { return int(v.K[1][0]) }),
			fourOrRefused(func() int { return len(w.K[:]) }),
		)
	})
	maps()
}
