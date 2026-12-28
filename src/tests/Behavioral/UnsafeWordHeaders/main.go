package main

import (
	"fmt"
	"reflect"
	"sync"
	"unsafe"
)

// What a JSON library that works on unsafe.Pointer words does (segmentio/encoding's json, which go-sdk uses), without
// the library.

type iface struct {
	typ unsafe.Pointer
	ptr unsafe.Pointer
}

type slice struct {
	data unsafe.Pointer
	len  int
	cap  int
}

type empty struct{}
type pointer *int
type pointerToEmpty *empty
type labels map[string]int
type raw []byte

type one struct{ P *int }

type words struct {
	Count  *int
	Empty  *empty
	Unit   *struct{}
	None   *[0]int
	Units  *[3]struct{}
	Named  pointer
	NamedE pointerToEmpty
	Nested *one
}

// The runtime's noescape, which hides a pointer from the escape analysis.
//
//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func noescapeOf[T any](p *T) *T {
	x := uintptr(unsafe.Pointer(p))
	return (*T)(unsafe.Pointer(x ^ 0))
}

// The address of a reflect.Value's own value.
func wordOf(v *reflect.Value) unsafe.Pointer {
	return (*iface)(unsafe.Pointer(v)).ptr
}

// A slice variable grown through its header, by an array that reflect makes.
func grow(t reflect.Type, s *slice, n int) slice {
	array := reflect.New(reflect.ArrayOf(n, t.Elem()))
	reflect.Copy(array.Elem(), reflect.NewAt(t, unsafe.Pointer(s)).Elem())
	return slice{data: unsafe.Pointer(array.Pointer()), len: s.len, cap: n}
}

func text(p unsafe.Pointer) string {
	return *(*string)(p)
}

func store(p, v unsafe.Pointer) {
	*(*unsafe.Pointer)(p) = v
}

func setNew(v reflect.Value) (stored bool, err any) {
	defer func() { err = recover() }()
	p := v.Addr().UnsafePointer()
	n := unsafe.Pointer(reflect.New(v.Type().Elem()).Pointer())
	*(*unsafe.Pointer)(p) = n
	return *(*unsafe.Pointer)(p) == n && !v.IsNil(), nil
}

func noescapes() {
	n, p := 5, (*int)(nil)
	fmt.Println(*(*int)(noescape(unsafe.Pointer(&n))), noescape(nil) == nil)
	*(**int)(noescape(unsafe.Pointer(&p))) = &n
	*p = 6
	m := map[string]int{"a": 1}
	(*(*map[string]int)(noescape(unsafe.Pointer(&m))))["b"] = 2
	*noescapeOf(&n)++
	fmt.Println(n, p == &n, len(m), *noescapeOf(&p) == p)
}

func values() {
	m := map[string][]int{"k": {1, 2}}

	for it := reflect.ValueOf(m).MapRange(); it.Next(); {
		k, v := it.Key(), it.Value()
		fmt.Println(*(*string)(wordOf(&k)), *(*[]int)(wordOf(&v)))
	}

	// The word of a value that is one word is that word, not its address.
	n := 7
	v := reflect.ValueOf(&n)
	fmt.Println(*(*int)(wordOf(&v)))
}

func containers() {
	m := map[string]int{"a": 1}
	word := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	fmt.Println(*(*map[string]int)(unsafe.Pointer(&word)), *(*labels)(unsafe.Pointer(&word)))
	reflect.NewAt(reflect.TypeFor[map[string]int](), unsafe.Pointer(&word)).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
	fmt.Println(len(m), m["b"])

	n := 9
	o := one{&n}
	word = *(*unsafe.Pointer)(unsafe.Pointer(&o))
	held := reflect.NewAt(reflect.TypeFor[one](), unsafe.Pointer(&word)).Elem().Interface().(one)
	fmt.Println(held.P == &n, *held.P)

	word = nil
	fmt.Println(*(*map[string]int)(unsafe.Pointer(&word)) == nil, reflect.NewAt(reflect.TypeFor[one](), unsafe.Pointer(&word)).Elem().Field(0).IsNil())
}

func slices() {
	s := []string{"a", "b"}
	h := (*slice)(unsafe.Pointer(&s))
	*h = grow(reflect.TypeOf(s), h, 5)
	h.len++
	s[2] = "c"
	fmt.Println(s, len(s), cap(s))

	var none []one
	h = (*slice)(unsafe.Pointer(&none))
	*h = grow(reflect.TypeOf(none), h, 2)
	fmt.Println(len(none), cap(none), none == nil)

	b, r := []byte("bytes"), raw("raw text")
	fmt.Println(text(unsafe.Pointer(&b)), text(unsafe.Pointer(&r)), len(text(unsafe.Pointer(new([]byte)))))
}

func pointers() {
	var w words
	v := reflect.ValueOf(&w).Elem()

	for i := range v.NumField() {
		stored, err := setNew(v.Field(i))
		fmt.Println(v.Type().Field(i).Name, stored, err)
	}

	*w.Count, *w.Named = 3, 4
	w.Nested.P = w.Count
	fmt.Println(*w.Count, *w.Named, *w.Nested.P, *w.Empty, len(*w.None), len(w.Units))
	word := *(*unsafe.Pointer)(unsafe.Pointer(&w.Named))
	fmt.Println(*(*int)(word), word == unsafe.Pointer(w.Named))
	store(unsafe.Pointer(&w.Named), unsafe.Pointer(w.Count))
	fmt.Println(*w.Named, (*int)(w.Named) == w.Count)
	store(unsafe.Pointer(&w.Named), nil)
	fmt.Println(w.Named == nil)
}

// The first word of a struct or an array is its first field's or element's.
func firstWords() {
	n := 9
	p := unsafe.Pointer(&n)
	two := struct {
		P *int
		N int
	}{&n, 1}
	nested := struct{ O one }{one{&n}}
	array := [2]*int{&n, nil}
	count := struct{ N int }{5}
	pair := struct{ A, B int32 }{1, 2}
	bytes := [8]byte{1, 2}
	labels := struct{ M map[string]int }{map[string]int{"a": 1}}
	text := struct {
		S string
		N int
	}{"abc", 1}
	fmt.Println(*(*unsafe.Pointer)(unsafe.Pointer(&two)) == p, *(*unsafe.Pointer)(unsafe.Pointer(&nested)) == p, *(*unsafe.Pointer)(unsafe.Pointer(&array)) == p)
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&count))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&pair))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&bytes))))
	fmt.Println(*(*unsafe.Pointer)(unsafe.Pointer(&labels)) == *(*unsafe.Pointer)(unsafe.Pointer(&labels.M)), *(*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&text))))
	two.P, labels.M = nil, nil
	fmt.Println(*(*unsafe.Pointer)(unsafe.Pointer(&two)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&labels)) == nil)
}

type counted struct {
	N    int
	P    *int
	Text string
	F    float64
	Two  [2]int64
	A, B int32
	Nest struct {
		K uint
		M map[string]int
	}
}

func word[T any](v *T) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(v)) }

func load(p unsafe.Pointer) uintptr { return uintptr(*(*unsafe.Pointer)(p)) }

// The word of a number is the number: of a variable, an element, a field, and a struct that begins with one.
func numbers() {
	i, u, f, list, bytes := 54, uint64(55), 1.5, []int{56, 57}, []byte{1, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0}
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&i))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&u))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&f))))
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&list[1]))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&bytes[8]))))

	c := &counted{N: 61, P: &i, Text: "t", F: 2.5, Two: [2]int64{62, 63}, A: 1, B: 2}
	c.Nest.K = 64
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(c))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&c.N))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&c.F))))
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&c.Two))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&c.Two[1]))), uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&c.Nest))))
	fmt.Println(load(unsafe.Pointer(c)), load(unsafe.Pointer(&c.F)), load(unsafe.Pointer(&c.Two)), load(unsafe.Pointer(&c.Nest)))
	fmt.Println(load(unsafe.Add(unsafe.Pointer(c), unsafe.Offsetof(c.F))), load(unsafe.Add(unsafe.Pointer(c), unsafe.Offsetof(c.A))), load(unsafe.Add(unsafe.Pointer(c), unsafe.Offsetof(c.P))) == uintptr(unsafe.Pointer(&i)))
	fmt.Println(uintptr(word(&i)), uintptr(word(&c.F)), uintptr(word(c)), word(&c.P) == unsafe.Pointer(&i))
}

// The word of an interface that holds a struct or an array of one map is the map.
func oneMap() {
	type inner struct{ M map[string]int }
	type outer struct{ I inner }

	for _, v := range []any{inner{map[string]int{"a": 1}}, outer{inner{map[string]int{"b": 2}}}, [1]map[string]int{{"c": 3}}, inner{}} {
		p := (*iface)(unsafe.Pointer(&v)).ptr
		m := *(*map[string]int)(unsafe.Pointer(&p))
		fmt.Println(m, m == nil, *(*labels)(unsafe.Pointer(&p)))
	}
}

type numbered struct {
	typ  uintptr
	word unsafe.Pointer
}

// four reads one view in four goroutines at once, and tells how many reads were right.
func four(name string, right func() bool) {
	var group sync.WaitGroup
	var counts [4]int
	start := make(chan struct{})

	for g := range counts {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			for range 5000 {
				if right() {
					counts[g]++
				}
			}
		}()
	}

	close(start)
	group.Wait()
	fmt.Println(name, counts)
}

// A hasher as xsync's MapOf makes one: every goroutine that uses the map reads the header of the one key.
func hasher[K comparable](key K) func() uintptr {
	var k any = key
	i := (*numbered)(unsafe.Pointer(&k))
	return func() uintptr { return i.typ }
}

// A read of a header that is only a read, by several goroutines.
func readers() {
	hash := hasher("key")
	want := hash()
	four("xsync", func() bool { return hash() == want && want != 0 })

	var v any = 42
	words := (*iface)(unsafe.Pointer(&v))
	four("interface", func() bool { return words.typ != nil && *(*int)(words.ptr) == 42 })
	pair := (*[2]unsafe.Pointer)(unsafe.Pointer(&v))
	four("two words", func() bool { return pair[0] == words.typ && *(*int)(pair[1]) == 42 })
	fmt.Println(words.ptr == words.ptr, pair[1] == pair[1])

	value := reflect.ValueOf("text")
	four("Value", func() bool { return *(*string)(wordOf(&value)) == "text" })
	ofValue := (*iface)(unsafe.Pointer(&value))
	four("one view of a Value", func() bool { return ofValue.typ != nil && *(*string)(ofValue.ptr) == "text" })

	b, s := []byte("0123456789"), "0123456789"
	for i := range 3 {
		b, s = b[1:], s[1:]
		data, text := uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(unsafe.StringData(s)))
		ofSlice := (*reflect.SliceHeader)(unsafe.Pointer(&b))
		four("slice", func() bool { return ofSlice.Data == data && ofSlice.Len == 9-i })
		first := (*reflect.StringHeader)(unsafe.Pointer(&b))
		four("slice's first words", func() bool { return first.Data == data && first.Len == 9-i })
		ofString := (*reflect.StringHeader)(unsafe.Pointer(&s))
		four("string", func() bool { return ofString.Data == text && ofString.Len == 9-i })
	}

	header := struct {
		data     *byte
		len, cap int
	}{&b[0], 3, 5}
	of := (*[]byte)(unsafe.Pointer(&header))
	four("slice of a header", func() bool { return len(*of) == 3 && cap(*of) == 5 && (*of)[2] == '5' })
	four("string of a slice", func() bool { return text(unsafe.Pointer(&b)) == "3456789" })
}

func main() {
	firstWords()
	numbers()
	oneMap()
	noescapes()
	values()
	containers()
	slices()
	pointers()
	readers()
}
