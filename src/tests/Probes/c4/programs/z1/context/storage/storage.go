package storage

import (
	"errors"
	"fmt"
	"sync"
	"net/http"
	app1 "example.com/registry/r3022/context/app"
)

func ptr[T any](v T) *T { return &v }

type base struct {
	*app1.Cache
	http.Handler
	sync.Locker
	error
}

func (x base) Self() any { return 22 }
func (x base) Name() string { return "storage.base" }

func MakeLbase() base { return base{Locker: &sync.Mutex{}, Handler: http.NotFoundHandler(), error: errors.New("e"), Cache: ptr(app1.MakeUCache())} }

type types int

func (x types) Name() string { return "storage.types" }
func (x types) Get(k string) (int, bool) { return 23 + len(k), true }

func MakeLtypes() types { return types(23) }

type App = base

func MakeUApp() App { return MakeLbase() }

type Storage struct {
	k int
	App
}

func (x Storage) Join(p ...string) string { return "storage.Storage" + fmt.Sprint(len(p)) }

func MakeUStorage() Storage { return Storage{App: MakeUApp(), k: 27} }

func use0() {
	x := MakeLbase()
	_ = x
	fmt.Println("storage.base")
}

func use1() {
	x := MakeLtypes()
	_ = x
	fmt.Println("storage.types")
}

func use2() {
	x := MakeUApp()
	_ = x
	fmt.Println("storage.App")
}

func use3() {
	x := MakeUStorage()
	_ = x
	fmt.Println("storage.Storage")
}

// Check uses each type of the package.
func Check() {
	use0()
	use1()
	use2()
	use3()
}
