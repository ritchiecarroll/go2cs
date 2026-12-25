# usage: gen-m3.sh outdir -- module m3: own types named as the standard library's packages, System's namespaces and golib's names, in paths with those segments
O="$1"; mkdir -p "$O/io/fs/sync/os/pk" "$O/System/IO/Text/Collections/sysn" "$O/golib/builtin/slice/channel/glb" "$O/fmt/errors/time/nest"
printf 'module m3\n\ngo 1.24\n' > "$O/go.mod"
cat > "$O/io/fs/sync/os/pk/a.go" <<'EOF'
package pk

type io struct{ a int }
type fs struct{ b int }
type sync struct{ c int }
type m3 struct{ d int }
type pk struct{ e int }
type os[T any] struct{ g T }
type time struct{ f int }

type own struct {
	*io
	fs
	*sync
	m3
	*pk
	*os[int]
	time
}

func newOwn() own { return own{&io{1}, fs{2}, &sync{3}, m3{4}, &pk{5}, &os[int]{7}, time{6}} }

func (o own) sum() int { return o.a + o.b + o.c + o.d + o.e + o.f + o.g }
EOF
cat > "$O/io/fs/sync/os/pk/b.go" <<'EOF'
package pk

import (
	"errors"
	stdio "io"
	iofs "io/fs"
	stdos "os"
	"strings"
	stdsync "sync"
	"sync/atomic"
)

type foreign struct {
	stdio.Reader
	*iofs.PathError
	stdsync.Mutex
	atomic.Int32
	*strings.Builder
	*stdos.File
}

func Run() (int, int32, int, string, string) {
	f := &foreign{Reader: strings.NewReader("abc"), PathError: &iofs.PathError{Op: "op", Path: "p", Err: errors.New("x")}, Builder: &strings.Builder{}}
	f.Lock()
	f.Add(3)
	f.Unlock()
	f.Builder.WriteString("hi")
	buf := make([]byte, 2)
	n, _ := f.Reader.Read(buf)
	return newOwn().sum() + n, f.Load(), f.Len(), f.Op, f.Error()
}
EOF
cat > "$O/System/IO/Text/Collections/sysn/sysn.go" <<'EOF'
package sysn

type IO struct{ b int }
type Text struct{ c int }
type Collections struct{ e int }
type sysn struct{ d int }

type all struct {
	IO
	*Text
	*Collections
	sysn
}

func Run() int {
	a := all{IO{2}, &Text{3}, &Collections{5}, sysn{4}}
	return a.b + a.c + a.d + a.e
}
EOF
cat > "$O/golib/builtin/slice/channel/glb/glb.go" <<'EOF'
package glb

type golib struct{ a int }
type slice struct{ b int }
type channel struct{ c int }
type glb struct{ d int }

type all struct {
	*golib
	slice
	*channel
	glb
}

func Run() int {
	a := all{&golib{1}, slice{2}, &channel{3}, glb{4}}
	return a.a + a.b + a.c + a.d
}
EOF
cat > "$O/fmt/errors/time/nest/nest.go" <<'EOF'
package nest

import (
	stdfmt "fmt"
	stdtime "time"
)

type fmt struct{ a int }
type errors struct{ b int }
type time struct{ c stdtime.Duration }
type nest struct{ d int }

type all struct {
	*fmt
	errors
	*time
	nest
	stdtime.Month
	stdfmt.Stringer
}

func Run() (int, string) {
	a := all{&fmt{1}, errors{2}, &time{3}, nest{4}, stdtime.March, stdtime.Duration(5)}
	return a.a + a.b + int(a.c) + a.d, a.Month.String() + stdfmt.Sprint(a.Stringer)
}
EOF
cat > "$O/main.go" <<'EOF'
package main

import (
	"fmt"

	"m3/System/IO/Text/Collections/sysn"
	"m3/fmt/errors/time/nest"
	"m3/golib/builtin/slice/channel/glb"
	"m3/io/fs/sync/os/pk"
)

func main() {
	fmt.Println(pk.Run())
	fmt.Println(sysn.Run())
	fmt.Println(glb.Run())
	fmt.Println(nest.Run())
}
EOF
