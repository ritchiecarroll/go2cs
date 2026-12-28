package main

import (
	"fmt"
	"runtime"
	"time"
	"unique"
	"unsafe"
	"weak"
)

//go:noinline
func weakOf[T any](mk func() *T) weak.Pointer[T] { return weak.Make(mk()) }

//go:noinline
func cleanup[T any](mk func() *T, ran chan int) { runtime.AddCleanup(mk(), func(int) { ran <- 1 }, 1) }

//go:noinline
func finalizer[T any](mk func() *T, ran chan int) { runtime.SetFinalizer(mk(), func(*T) { ran <- 1 }) }

func collect() {
	for range 5 {
		runtime.GC()
	}
	time.Sleep(10 * time.Millisecond)
}

// The object lives and the converted pointer does not: the weak pointer still has its value and the cleanup has not run.
func lives[T any](what string, mk func() *T) {
	ran := make(chan int, 1)
	w := weakOf(mk)
	cleanup(mk, ran)
	h := unique.Make(mk())
	collect()
	fmt.Println(what, "lives", w.Value() == mk(), w == weakOf(mk), len(ran), h == unique.Make(mk()))
}

func notFinal[T any](what string, mk func() *T) {
	ran := make(chan int, 1)
	finalizer(mk, ran)
	collect()
	fmt.Println(what, "not final", len(ran))
}

func objectsThatLive() {
	r, p := &rec{name: "r"}, &small{1, 2}
	a, a2, b := new([4]int64), new([4]int64), []byte("abc")
	s := []int64{1, 2, 3, 4}
	lives("struct with a string", func() *byte { return (*byte)(unsafe.Pointer(r)) })
	lives("struct", func() *byte { return (*byte)(unsafe.Pointer(p)) })
	lives("array", func() *byte { return (*byte)(unsafe.Pointer(a)) })
	lives("array of slice", func() *[4]int64 { return (*[4]int64)(s) })
	lives("struct over array", func() *small { return (*small)(unsafe.Pointer(a)) })
	lives("string of bytes", func() *string { return (*string)(unsafe.Pointer(&b)) })
	lives("memory element", func() *byte { return &unsafe.Slice((*byte)(unsafe.Pointer(a)), 9)[3] })
	notFinal("array of slice", func() *[4]int64 { return (*[4]int64)(s) })
	notFinal("struct over array", func() *small { return (*small)(unsafe.Pointer(a2)) })
	notFinal("struct with a string", func() *byte { return (*byte)(unsafe.Pointer(r)) })
	runtime.KeepAlive(r)
	runtime.KeepAlive(p)
	runtime.KeepAlive(a)
	runtime.KeepAlive(a2)
	runtime.KeepAlive(b)
	runtime.KeepAlive(s)
}
