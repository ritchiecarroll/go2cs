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
type namedFunc func() int
type namedPointer unsafe.Pointer
type holder struct{ p *record }

func words(v any) eface { return *(*eface)(unsafe.Pointer(&v)) }

// load reads the one word of the variable p points to, as json-iterator reads a map.
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

// store writes that word, as json-iterator clears a map for a JSON null.
func store(p, word unsafe.Pointer) { *(*unsafe.Pointer)(p) = word }

// pack builds an interface from two words, as reflect2 and protobuf do.
func pack(typ, data unsafe.Pointer) (back any) {
	var h eface
	h.typ = typ
	h.data = data
	*(*eface)(unsafe.Pointer(&back)) = h
	return back
}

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

	packed(p, m, nm, c, f)
	structs(up)
	directions(c)
	lostDirections(c)
	twoNames(nm, nc)
	nilWords(p, m, c, f)
	stored(m, nm, c, f)
	uintptrWords(p, m, c, f)
}

// packed hands a word loaded from a variable back through a header, under the value's own type and under another of the same
// underlying type.
func packed(p *record, m map[string]int, nm namedMap, c chan int, f func() int) {
	pack(words(m).typ, load(unsafe.Pointer(&m))).(map[string]int)["packed"] = 3
	c <- 5
	fmt.Println("packed:", m["packed"], pack(words(nm).typ, load(unsafe.Pointer(&nm))).(namedMap)["a"],
		<-pack(words(c).typ, load(unsafe.Pointer(&c))).(chan int), pack(words(f).typ, load(unsafe.Pointer(&f))).(func() int)())
	fmt.Println("packed as another type:", pack(words(nm).typ, load(unsafe.Pointer(&m))).(namedMap)["packed"],
		pack(words(namedFunc(nil)).typ, load(unsafe.Pointer(&f))).(namedFunc)(), pack(words(namedFunc(nil)).typ, words(f).data).(namedFunc)())

	// A type over unsafe.Pointer is that pointer word.
	up := unsafe.Pointer(p)
	v := namedPointer(up)
	fmt.Println("named unsafe.Pointer:", words(v).data == up, words(namedPointer(nil)).data == nil,
		(*record)(pack(words(v).typ, up).(namedPointer)).Name, unsafe.Pointer(pack(words(v).typ, nil).(namedPointer)) == nil)
}

// wordHolder has the same one field as protobuf's `type pointer struct{ p unsafe.Pointer }`: a struct, not a pointer type.
type wordHolder struct{ p unsafe.Pointer }
type wordAndNumber struct {
	p unsafe.Pointer
	n int
}

// structs hands a struct that holds an unsafe.Pointer through a header.
func structs(up unsafe.Pointer) {
	fmt.Println("struct of an unsafe.Pointer:", words(wordHolder{up}).data == nil, words(wordHolder{}).data == nil,
		rebuilt(wordHolder{up}).(wordHolder).p == up, rebuilt(wordHolder{}).(wordHolder).p == nil)
	both := rebuilt(wordAndNumber{up, 2}).(wordAndNumber)
	fmt.Println("beside a number:", words(wordAndNumber{up, 2}).data == nil, both.p == up, both.n)
	var v any = wordHolder{up}
	*(*eface)(unsafe.Pointer(&v)) = words(wordHolder{})
	fmt.Println("nil over a live one:", v.(wordHolder).p == nil)
}

func rebuilt(v any) any { return pack(words(v).typ, words(v).data) }

type otherMap map[string]int
type otherChan chan int
type overNamed namedChan
type recvChan <-chan int
type sendChan chan<- int
type recvField struct{ R <-chan int }

// twoNames reads one map and one channel under a second named type.
func twoNames(nm namedMap, nc namedChan) {
	fmt.Println("one map, two names:", pack(words(otherMap(nil)).typ, load(unsafe.Pointer(&nm))).(otherMap)["a"], pack(words(otherMap(nil)).typ, words(nm).data).(otherMap)["a"])
	fmt.Println("one channel, two names:", (chan int)(pack(words(otherChan(nil)).typ, load(unsafe.Pointer(&nc))).(otherChan)) == (chan int)(nc),
		cap(pack(words(recvChan(nil)).typ, load(unsafe.Pointer(&nc))).(recvChan)) == cap(nc))
	fmt.Println("a type over the named one:", pack(words(overNamed(nil)).typ, load(unsafe.Pointer(&nc))).(overNamed) != nil)
	var toMap otherMap
	var toChan otherChan
	store(unsafe.Pointer(&toMap), load(unsafe.Pointer(&nm)))
	store(unsafe.Pointer(&toChan), load(unsafe.Pointer(&nc)))
	toMap["two names"] = 6
	fmt.Println("stored under another name:", nm["two names"], (chan int)(toChan) == (chan int)(nc))
	delete(nm, "two names")
}

// directions asks reflect to widen a channel's direction, which Go refuses, and to keep or narrow it.
func directions(c chan int) {
	var recv <-chan int = c
	named, receive := reflect.TypeOf(namedChan(nil)), reflect.TypeOf(recvChan(nil))
	for _, v := range []reflect.Value{reflect.ValueOf(c), reflect.ValueOf(recv), reflect.ValueOf(recvField{c}).Field(0), reflect.ValueOf(recvChan(c)), reflect.ValueOf(sendChan(c)), reflect.ValueOf(recvChan(nil))} {
		for _, t := range []reflect.Type{named, receive} {
			fmt.Println(v.Type(), "to", t, refused(func() { fmt.Print(v.Convert(t).Type(), " ") }), refused(func() { reflect.New(t).Elem().Set(v) }),
				refused(func() { reflect.MakeMap(reflect.MapOf(reflect.TypeOf(0), t)).SetMapIndex(reflect.ValueOf(1), v) }))
		}
	}
}

// lostDirections starts from channels whose direction only the static type of the place they were read from states.
func lostDirections(c chan int) {
	var recv <-chan int = c
	var send chan<- int = c
	receivers, senders := make(chan (<-chan int), 1), make(chan (chan<- int), 1)
	receivers <- recv
	senders <- send
	key := reflect.ValueOf("k")
	for _, from := range []struct {
		name string
		v    reflect.Value
	}{
		{"recv map", reflect.ValueOf(map[string]<-chan int{"k": recv}).MapIndex(key)},
		{"recv slice", reflect.ValueOf([]<-chan int{recv}).Index(0)},
		{"recv array", reflect.ValueOf([1]<-chan int{recv}).Index(0)},
		{"recv result", reflect.ValueOf(func() <-chan int { return recv }).Call(nil)[0]},
		{"recv received", received(receivers)},
		{"send map", reflect.ValueOf(map[string]chan<- int{"k": send}).MapIndex(key)},
		{"send slice", reflect.ValueOf([]chan<- int{send}).Index(0)},
		{"send array", reflect.ValueOf([1]chan<- int{send}).Index(0)},
		{"send result", reflect.ValueOf(func() chan<- int { return send }).Call(nil)[0]},
		{"send received", received(senders)},
		{"both map", reflect.ValueOf(map[string]chan int{"k": c}).MapIndex(key)},
	} {
		for _, t := range []reflect.Type{reflect.TypeOf(namedChan(nil)), reflect.TypeOf(recvChan(nil)), reflect.TypeOf(sendChan(nil)), reflect.TypeOf(recv), reflect.TypeOf(send)} {
			fmt.Println(from.name, "to", t, refused(func() { fmt.Print(from.v.Convert(t).Type(), " ") }), refused(func() { reflect.New(t).Elem().Set(from.v) }))
		}
	}
}

func received(from any) reflect.Value {
	v, _ := reflect.ValueOf(from).Recv()
	return v
}

func refused(f func()) (no bool) {
	defer func() { no = recover() != nil }()
	f()
	return
}

// nilWords packs a nil Data word, which is the zero value of every type that is one pointer, whatever value it came from.
func nilWords(p *record, m map[string]int, c chan int, f func() int) {
	fmt.Println("nil word:", pack(words(m).typ, nil).(map[string]int) == nil, pack(words(c).typ, nil).(chan int) == nil,
		pack(words(f).typ, nil).(func() int) == nil, pack(words(holder{p}).typ, nil).(holder).p == nil, pack(words(p).typ, nil).(*record) == nil)
	array := pack(words([1]*record{p}).typ, nil)
	fmt.Printf("nil word of an array: %T %d %v\n", array, len(array.([1]*record)), array.([1]*record)[0] == nil)
	word := words(holder{}).data
	fmt.Println("another value's nil word:", pack(words(m).typ, word).(map[string]int) == nil, pack(words([1]*record{}).typ, word).([1]*record)[0] == nil,
		pack(words(&holder{}).typ, word).(*holder) == nil, pack(words(&m).typ, words(map[string]int(nil)).data).(*map[string]int) == nil)
}

// stored writes nil, another variable's word and a Data word into a variable.
func stored(m map[string]int, nm namedMap, c chan int, f func() int) {
	var toMap map[string]int
	var toNamed namedMap
	var toChan chan int
	var toFunc namedFunc
	store(unsafe.Pointer(&toMap), words(m).data)
	store(unsafe.Pointer(&toNamed), load(unsafe.Pointer(&m)))
	store(unsafe.Pointer(&toChan), words(c).data)
	store(unsafe.Pointer(&toFunc), load(unsafe.Pointer(&f)))
	toMap["stored"] = 4
	fmt.Println("stored:", m["stored"], toNamed["stored"], toChan == c, toFunc())

	// One func under two func types is one word, and the second keeps it.
	number := uintptr(load(unsafe.Pointer(&f)))
	fmt.Println("one func, two types:", load(unsafe.Pointer(&toFunc)) == words(f).data, words(toFunc).data == words(f).data)
	f = nil
	collect()
	store(unsafe.Pointer(&f), load(unsafe.Pointer(&toFunc)))
	fmt.Println("after a collection:", f(), uintptr(load(unsafe.Pointer(&f))) == number)

	for _, variable := range []unsafe.Pointer{unsafe.Pointer(&toMap), unsafe.Pointer(&toNamed), unsafe.Pointer(&toChan), unsafe.Pointer(&toFunc)} {
		store(variable, nil)
	}
	fmt.Println("stored nil:", toMap == nil, toNamed == nil, toChan == nil, toFunc == nil, len(m) > 0)

	// reflect puts a map or channel in a variable of its named type.
	reflect.ValueOf(&toNamed).Elem().Set(reflect.ValueOf(m))
	named := reflect.ValueOf(c).Convert(reflect.TypeOf(namedChan(nil))).Interface().(namedChan)
	fmt.Println("reflect:", toNamed["stored"], cap(named) == cap(c))
}

// directions asks reflect for these two map types. A Native AOT program makes only the map types that its code names.
var _, _ any = map[int]namedChan{}, map[int]recvChan{}
