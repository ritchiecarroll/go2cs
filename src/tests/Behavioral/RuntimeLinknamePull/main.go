// Guards the runtime functions that published modules pull by name with //go:linkname and that Go keeps linkable for
// them: runtime.memhash and nanotime, cputicks and memclrNoHeapPointers (github.com/dgraph-io/ristretto's z/rtutil.go,
// which hashes every key of badger's cache), runtime.nanotime (github.com/ethereum/go-ethereum's common/mclock),
// runtime.mallocgc with no type (github.com/cockroachdb/pebble's internal/rawalloc, the buffer of every write batch) and
// runtime.memmove, and runtime.typehash (github.com/puzpuzpuz/xsync/v3, the hash of a MapOf's keys), whose first
// argument is the Type word of an interface read as a uintptr. Each was a throwing stub. The declarations and the functions over them are the modules' own.
package main

import (
	"fmt"
	"reflect"
	"time"
	"unsafe"
)

//go:linkname NanoTime runtime.nanotime
func NanoTime() int64

//go:linkname CPUTicks runtime.cputicks
func CPUTicks() int64

type stringStruct struct {
	str unsafe.Pointer
	len int
}

//go:noescape
//go:linkname memhash runtime.memhash
func memhash(p unsafe.Pointer, h, s uintptr) uintptr

// MemHash and MemHashString are ristretto's.
func MemHash(data []byte) uint64 {
	ss := (*stringStruct)(unsafe.Pointer(&data))
	return uint64(memhash(ss.str, 0, uintptr(ss.len)))
}

func MemHashString(str string) uint64 {
	ss := (*stringStruct)(unsafe.Pointer(&str))
	return uint64(memhash(ss.str, 0, uintptr(ss.len)))
}

// hashString is xsync's.
func hashString(s string, seed uint64) uint64 {
	if s == "" {
		return seed
	}
	strh := (*reflect.StringHeader)(unsafe.Pointer(&s))
	return uint64(memhash(unsafe.Pointer(strh.Data), uintptr(seed), uintptr(strh.Len)))
}

//go:linkname strhash runtime.strhash
func strhash(p unsafe.Pointer, h uintptr) uintptr

// iface, runtime_typehash and defaultHasher are xsync's.
type iface struct {
	typ  uintptr
	word unsafe.Pointer
}

//go:noescape
//go:linkname runtime_typehash runtime.typehash
func runtime_typehash(t uintptr, p unsafe.Pointer, h uintptr) uintptr

func defaultHasher[T comparable]() func(T, uint64) uint64 {
	var zero T

	if reflect.TypeOf(&zero).Elem().Kind() == reflect.Interface {
		return func(value T, seed uint64) uint64 {
			iValue := any(value)
			i := (*iface)(unsafe.Pointer(&iValue))
			return uint64(runtime_typehash(i.typ, i.word, uintptr(seed)))
		}
	} else {
		var iZero any = zero
		i := (*iface)(unsafe.Pointer(&iZero))
		return func(value T, seed uint64) uint64 {
			return uint64(runtime_typehash(i.typ, unsafe.Pointer(&value), uintptr(seed)))
		}
	}
}

type pair struct {
	n int
	s string
}

type held struct {
	n int
	v any
}

type handle *pair

// checkHash prints whether a key hashes as an equal one does, as another key does, and as it does under another seed.
func checkHash[K comparable](name string, key func() K, other K) {
	hash := defaultHasher[K]()
	fmt.Println("typehash", name, hash(key(), 7) == hash(key(), 7), hash(key(), 7) == hash(other, 7), hash(key(), 7) == hash(key(), 8))
}

func typeHashes() {
	p, q := &pair{1, "x"}, &pair{2, "x"}
	c, d := make(chan int), make(chan int)
	checkHash("int", func() int { return 7 }, 8)
	checkHash("string", func() string { return fmt.Sprint("k", 7) }, "k8")
	checkHash("struct", func() pair { return pair{7, fmt.Sprint("k", 7)} }, pair{7, "k8"})
	checkHash("float", func() float64 { return 1.5 }, 2.5)
	checkHash("pointer", func() *pair { return p }, q)
	checkHash("named pointer", func() handle { return p }, handle(q))
	checkHash("chan", func() chan int { return c }, d)
	checkHash("struct with an interface", func() held { return held{1, fmt.Sprint(5)} }, held{1, 5})

	for _, x := range []struct{ a, b any }{{1, 2}, {"a", "b"}, {pair{1, "a"}, pair{2, "a"}}, {p, q}, {handle(p), handle(q)}, {[2]int{1, 2}, [2]int{2, 1}}} {
		checkHash(fmt.Sprintf("any of %T", x.a), func() any { return x.a }, x.b)
	}

	zero := 0.0
	floats := defaultHasher[float64]()
	fmt.Println("typehash zeros:", floats(zero, 1) == floats(-zero, 1))

	defer func() { fmt.Println("typehash recovered:", recover()) }()
	defaultHasher[any]()([]int{1}, 1)
}

// header reads and writes an interface through iface, whose Type word is a number.
func header() {
	var a, b, c, none any = 5, "text", 6, nil
	h := (*iface)(unsafe.Pointer(&a))
	fmt.Println("header:", h.typ == (*iface)(unsafe.Pointer(&c)).typ, h.typ == (*iface)(unsafe.Pointer(&b)).typ, (*iface)(unsafe.Pointer(&none)).typ)

	*h = *(*iface)(unsafe.Pointer(&b))
	fmt.Println("whole store:", a)

	from := (*iface)(unsafe.Pointer(&c))
	h.typ = from.typ
	h.word = from.word
	fmt.Println("field stores:", a)
}

//go:linkname memclrNoHeapPointers runtime.memclrNoHeapPointers
func memclrNoHeapPointers(p unsafe.Pointer, n uintptr)

// Memclr is ristretto's.
func Memclr(b []byte) {
	if len(b) == 0 {
		return
	}
	p := unsafe.Pointer(&b[0])
	memclrNoHeapPointers(p, uintptr(len(b)))
}

//go:linkname memmove runtime.memmove
func memmove(to, from unsafe.Pointer, n uintptr)

const maxArrayLen = 1<<50 - 1

//go:linkname mallocgc runtime.mallocgc
func mallocgc(size uintptr, typ unsafe.Pointer, needzero bool) unsafe.Pointer

// New is pebble's rawalloc.New.
func New(len, cap int) []byte {
	ptr := mallocgc(uintptr(cap), nil, false)
	return (*[maxArrayLen]byte)(ptr)[:len:cap]
}

// dirtyBytes is bytedance/gopkg's dirtmake.Bytes.
func dirtyBytes(len, cap int) (b []byte) {
	p := mallocgc(uintptr(cap), nil, false)
	return unsafe.Slice((*byte)(p), cap)[:len]
}

//go:linkname throw runtime.throw
func throw(s string)

type flag bool

// bools moves and clears elements that are one byte in Go: a count of bytes is a count of elements.
func bools() {
	on := []bool{true, true, true, true, true, true, true, true}
	off := make([]bool, 8)
	memmove(unsafe.Pointer(&off[0]), unsafe.Pointer(&on[0]), 8)
	fmt.Println("bools moved:", off)
	memclrNoHeapPointers(unsafe.Pointer(&on[4]), 4)
	fmt.Println("bools cleared:", on)
	memmove(unsafe.Pointer(&on[5]), unsafe.Pointer(&on[0]), 3)
	fmt.Println("three moved:", on)

	flags := []flag{true, false, true, true}
	memmove(unsafe.Pointer(&flags[1]), unsafe.Pointer(&flags[0]), 3)
	fmt.Println("flags moved:", flags)
	memclrNoHeapPointers(unsafe.Pointer(&flags[0]), 4)
	fmt.Println("flags cleared:", flags)

	words := []int16{1, 2, 3, 4}
	memmove(unsafe.Pointer(&words[0]), unsafe.Pointer(&words[1]), 6)
	fmt.Println("words moved:", words)
	halves := []float32{1.5, 2.5, 3.5}
	memmove(unsafe.Pointer(&halves[1]), unsafe.Pointer(&halves[0]), 8)
	fmt.Println("floats moved:", halves)
}

func main() {
	a, b := []byte("a key of the cache"), []byte("a key of the cache")
	fmt.Println("equal bytes:", MemHash(a) == MemHash(b), "string:", MemHash(a) == MemHashString("a key of the cache"))
	fmt.Println("other bytes:", MemHash(a) == MemHash([]byte("another key")), "part:", MemHash(a[2:5]) == MemHashString("key"))
	fmt.Println("empty:", MemHash(nil) == MemHash([]byte{}), MemHashString("") == MemHash(nil))

	s := "one string"
	fmt.Println("header:", hashString(s, 7) == hashString("one "+s[4:], 7), hashString(s, 7) == hashString(s, 8), hashString("", 9))

	t := "one " + s[4:]
	fmt.Println("strhash:", strhash(unsafe.Pointer(&s), 3) == strhash(unsafe.Pointer(&t), 3), strhash(unsafe.Pointer(&s), 3) == strhash(unsafe.Pointer(&s), 4))

	seen := map[uint64]bool{}
	for i := 0; i < 1000; i++ {
		seen[MemHashString(fmt.Sprint("key", i))] = true
	}
	fmt.Println("distinct:", len(seen))

	start, ticks := NanoTime(), CPUTicks()
	time.Sleep(20 * time.Millisecond)
	elapsed := time.Duration(NanoTime() - start)
	fmt.Println("nanotime:", elapsed >= 20*time.Millisecond, elapsed < 10*time.Second, "cputicks:", CPUTicks() > ticks)

	buf := []byte{1, 2, 3, 4, 5, 6}
	Memclr(buf[1:4])
	Memclr(nil)
	fmt.Println("cleared:", buf)

	memmove(unsafe.Pointer(&buf[0]), unsafe.Pointer(&buf[2]), 4)
	fmt.Println("moved:", buf)

	bools()

	batch := New(0, 16)
	batch = append(batch, "a write batch"...)
	fmt.Println("rawalloc:", string(batch), len(batch), cap(batch))
	batch = append(batch, " that grows past its buffer"...)
	fmt.Println("grown:", string(batch), len(batch))

	head := New(12, 32)
	copy(head, "header")
	fmt.Println("header bytes:", string(head[:6]), len(head), cap(head))

	raw := dirtyBytes(3, 8)
	copy(raw, "xyz")
	fmt.Println("dirtmake:", string(raw), len(raw), cap(raw))

	typeHashes()
	header()

	if len(seen) == 0 {
		throw("never reached")
	}
}
