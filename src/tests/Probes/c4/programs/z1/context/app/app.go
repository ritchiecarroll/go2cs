package app

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"sort"
	context0 "example.com/registry/r3022/context"
)

func ptr[T any](v T) *T { return &v }

type Cache struct {
	io.Reader
	sort.Interface
}


func MakeUCache() Cache { return Cache{Reader: strings.NewReader("abc"), Interface: sort.IntSlice{2, 1}} }

type store interface {
	Read(p []byte) (int, error)
	Self() any
	Err() error
}

type implstore struct{ n int }
func (i implstore) Read(p []byte) (int, error) { return len(p) + i.n, nil }
func (i implstore) Self() any { return i.n }
func (i implstore) Err() error { return nil }

func MakeLstore() store { return implstore{18} }

type config struct {
	Cache
	store
	context0.App
}


func MakeLconfig() config { return config{App: context0.MakeUApp(), store: MakeLstore(), Cache: MakeUCache()} }

type example struct {
	config
	Cache
	sync.Locker
}


func MakeLexample() example { return example{Cache: MakeUCache(), config: MakeLconfig(), Locker: &sync.Mutex{}} }

func use0() {
	x := MakeUCache()
	_ = x
	fmt.Println("app.Cache")
}

func use1() {
	x := MakeLstore()
	_ = x
	fmt.Println("app.store")
}

func use2() {
	x := MakeLconfig()
	_ = x
	fmt.Println("app.config")
}

func use3() {
	x := MakeLexample()
	_ = x
	fmt.Println("app.example")
}

// Check uses each type of the package.
func Check() {
	use0()
	use1()
	use2()
	use3()
}
