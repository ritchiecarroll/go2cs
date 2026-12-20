package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

// An interface's two words, as reflect2 and goccy/go-json read them. Both libraries key a cache on the NUMBER of the
// type word, so one type must keep one number for the life of the process.
type eface struct {
	typ, data unsafe.Pointer
}

type record struct {
	Name string
	N    int
}

type namedMap map[string]int
type namedChan chan int

func words(v any) eface { return *(*eface)(unsafe.Pointer(&v)) }

// load reads the one word of the variable p points to, as json-iterator reads a map.
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

func collect() {
	for i := 0; i < 5; i++ {
		runtime.GC()
	}
}

// cache is reflect2's shape: a name for each type, found again by uintptr(type word).
var cache = map[uintptr]string{}

func typeName(v any) (name string, hit bool) {
	key := uintptr(words(v).typ)
	if name, hit = cache[key]; !hit {
		name = reflect.TypeOf(v).String()
		cache[key] = name
	}
	return name, hit
}

func main() {
	values := []any{"", 1, record{}, []int{}, map[string]int{}, &record{}, namedMap{}}
	for _, v := range values {
		typeName(v)
	}
	collect()
	for _, v := range values {
		name, hit := typeName(v)
		fmt.Printf("%s: found after a collection %v\n", name, hit)
	}
	fmt.Println("types cached:", len(cache))

	// A pointer's data word is the pointer.
	p := &record{Name: "p"}
	fmt.Println("pointer:", words(p).data == unsafe.Pointer(p), uintptr(words(p).data) == uintptr(unsafe.Pointer(p)))

	// A map, channel or func is one word. Loaded from the variable, read from an interface and asked of reflect, it is one number.
	m := map[string]int{"a": 1}
	nm := namedMap{"a": 1}
	c := make(chan int, 1)
	nc := make(namedChan, 1)
	f := func() int { return p.N }
	rows := []struct {
		name     string
		v        any
		variable unsafe.Pointer
	}{{"map", m, unsafe.Pointer(&m)}, {"named map", nm, unsafe.Pointer(&nm)}, {"chan", c, unsafe.Pointer(&c)}, {"named chan", nc, unsafe.Pointer(&nc)}}
	for _, r := range rows {
		word := load(r.variable)
		fmt.Printf("%s: load == load %v, load == data word %v, load == reflect %v\n", r.name, load(r.variable) == word,
			words(r.v).data == word && uintptr(words(r.v).data) == uintptr(word), reflect.ValueOf(r.v).Pointer() == uintptr(word))
		number := uintptr(word)
		collect()
		fmt.Printf("%s: after a collection load %v, data word %v\n", r.name, uintptr(load(r.variable)) == number, uintptr(words(r.v).data) == number)
	}
	fmt.Println("func:", words(f).data == *(*unsafe.Pointer)(unsafe.Pointer(&f)), words(f).data == words(f).data)
	fmt.Println("func through a pointer:", load(unsafe.Pointer(&f)) == words(f).data, uintptr(load(unsafe.Pointer(&f))) == uintptr(words(f).data))
	up := unsafe.Pointer(p)
	fmt.Println("unsafe.Pointer:", words(up).data == up, uintptr(words(up).data) == uintptr(up), words(unsafe.Pointer(nil)).data == nil)
	fmt.Println("two maps:", words(map[string]int{}).data == words(map[string]int{}).data)
	fmt.Println("nil:", words(map[string]int(nil)).data == nil, words(namedMap(nil)).data == nil, words((chan int)(nil)).data == nil,
		words(namedChan(nil)).data == nil, words((func())(nil)).data == nil, words((*record)(nil)).data == nil)

	// The header written back whole keeps the value.
	var back any
	*(*eface)(unsafe.Pointer(&back)) = words(m)
	back.(map[string]int)["b"] = 2
	fmt.Println("round trip:", m["b"], len(m))
	*(*eface)(unsafe.Pointer(&back)) = words(up)
	fmt.Println("round trip of an unsafe.Pointer:", back.(unsafe.Pointer) == up, (*record)(back.(unsafe.Pointer)).Name)
}
