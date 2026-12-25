package main

// A number header read through a pointer and stored in the same statement, while another goroutine collects. Each
// round builds a fresh slice and views it through a second variable's header. In Go both variables name one array.

import (
	"fmt"
	"reflect"
	"runtime"
	"sync/atomic"
	"unsafe"
)

func copyParam(dst, src *reflect.SliceHeader) { *dst = *src }

func copyDirect(b, data *[]byte) {
	*(*reflect.SliceHeader)(unsafe.Pointer(b)) = *(*reflect.SliceHeader)(unsafe.Pointer(data))
}

func copyField(b, data *[]byte) {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(b))
	bh.Data = (*reflect.SliceHeader)(unsafe.Pointer(data)).Data
	bh.Len = len(*data)
	bh.Cap = len(*data)
}

func round(kind int, i int) bool {
	data := make([]byte, 24+i%8)
	data[0] = byte(i)
	var b []byte

	switch kind {
	case 0:
		copyDirect(&b, &data)
	case 1:
		copyParam((*reflect.SliceHeader)(unsafe.Pointer(&b)), (*reflect.SliceHeader)(unsafe.Pointer(&data)))
	default:
		copyField(&b, &data)
	}

	return len(b) == len(data) && &b[0] == &data[0]
}

func main() {
	var stop atomic.Bool
	done := make(chan bool)

	go func() {
		for !stop.Load() {
			runtime.GC()
		}
		done <- true
	}()

	for kind, name := range []string{"direct", "parameter", "field"} {
		bad := 0
		for i := 0; i < 40000; i++ {
			if !round(kind, i) {
				bad++
			}
		}
		fmt.Println(name, "rounds whose two variables name different memory:", bad)
	}

	stop.Store(true)
	<-done
}
