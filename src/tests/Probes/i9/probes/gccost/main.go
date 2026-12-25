package main

import (
	"fmt"
	"reflect"
	"runtime"
	"time"
	"unsafe"
)

type mixed struct {
	S string
	N int
}
type eface struct{ typ, data unsafe.Pointer }

func words(i any) *eface { return (*eface)(unsafe.Pointer(&i)) }

func bench(name string, f func()) {
	best := 1e18
	var allocs float64
	for r := 0; r < 5; r++ {
		const n = 300000
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t := time.Now()
		for i := 0; i < n; i++ {
			f()
		}
		d := float64(time.Since(t).Nanoseconds()) / n
		runtime.ReadMemStats(&b)
		if d < best {
			best, allocs = d, float64(b.TotalAlloc-a.TotalAlloc)/n
		}
	}
	fmt.Printf("COST %-28s %.0f ns %.0f B\n", name, best, allocs)
}

var out uintptr

func main() {
	pm, pi := &mixed{"a", 1}, new(int)
	var am, ai, an, as any = pm, pi, &pm.N, "str"
	t := reflect.TypeOf("")
	fmt.Println("AGREE type word == reflect Pointer of the type:", uintptr(words(as).typ) == reflect.ValueOf(t).Pointer())
	fmt.Println("AGREE type word == reflect.Type data word:", uintptr(words(as).typ) == uintptr(words(t).data))
	fmt.Println("AGREE data word == pointer, *struct:", uintptr(words(am).data) == uintptr(unsafe.Pointer(pm)))
	fmt.Println("AGREE data word == pointer, *int:", uintptr(words(ai).data) == uintptr(unsafe.Pointer(pi)))
	fmt.Println("AGREE data word == pointer, &struct.N:", uintptr(words(an).data) == uintptr(unsafe.Pointer(&pm.N)))
	fmt.Println("AGREE read back through the words:", (*mixed)(words(am).data).S, *(*int)(words(an).data), *(*string)(words(as).data))
	bench("both words, pointer", func() { w := words(am); out += uintptr(w.typ) ^ uintptr(w.data) })
	bench("type word, string", func() { out += uintptr(words(as).typ) })
	bench("type word, *int", func() { out += uintptr(words(ai).typ) })
	fmt.Println(out != 12345)
}
