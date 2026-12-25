package context

import (
	"fmt"
	"bytes"
	"sync"
	"net/http"
	"io/fs"
)

func ptr[T any](v T) *T { return &v }

type store struct {
	http.Handler
	bytes.Buffer
	Err int
	sync.Locker
	fs.FileInfo
}

func (x store) secret() int { return 11 + 100 }
func (x store) Write(p []byte) (n int, err error) { return len(p) + 11, nil }

func MakeLstore() store { return store{FileInfo: fs.FileInfo(nil), Handler: http.NotFoundHandler(), Buffer: bytes.Buffer{}, Locker: &sync.Mutex{}, Err: 11} }

type option struct {
	store
}


func MakeLoption() option { return option{store: MakeLstore()} }

type server interface {
	Pair(a, b int) (x, y int)
	Area() int
	Get(k string) (int, bool)
	Join(p ...string) string
}

type implserver struct{ n int }
func (i implserver) Pair(a, b int) (x, y int) { return b + i.n, a }
func (i implserver) Area() int { return i.n }
func (i implserver) Get(k string) (int, bool) { return i.n + len(k), true }
func (i implserver) Join(p ...string) string { return "implserver" + fmt.Sprint(len(p)) }

func MakeLserver() server { return implserver{15} }

type App store

func MakeUApp() App { return App(MakeLstore()) }

func use0() {
	x := MakeLstore()
	_ = x
	fmt.Println("context.store")
}

func use1() {
	x := MakeLoption()
	_ = x
	fmt.Println("context.option")
}

func use2() {
	x := MakeLserver()
	_ = x
	fmt.Println("context.server")
}

func use3() {
	x := MakeUApp()
	_ = x
	fmt.Println("context.App")
}

// Check uses each type of the package.
func Check() {
	use0()
	use1()
	use2()
	use3()
}
