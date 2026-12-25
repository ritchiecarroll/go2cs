// rdq compares random pairs of values whose state is not in exported fields with reflect.DeepEqual.
package main

import (
	"bufio"
	"bytes"
	"container/list"
	"container/ring"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/crc32"
	"hash/maphash"
	"math/big"
	"math/rand"
	rand2 "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"text/template"
	"time"
	"unique"
	"weak"
)

type rng struct{ s uint64 }

func (r *rng) n(k int) int {
	r.s ^= r.s << 13
	r.s ^= r.s >> 7
	r.s ^= r.s << 17
	return int((r.s >> 11) % uint64(k))
}

type T struct {
	A int
	B string
}

type kind struct {
	name string
	make func(r *rng) any
}

var (
	pool   = [4]*T{{1, "a"}, {1, "a"}, {2, "b"}, nil}
	mapsV  = [3]map[string]int{{"a": 1}, {"a": 1}, nil}
	slices = [3][]int{{1, 2}, {1, 2}, nil}
	chans  = [2]chan int{make(chan int), make(chan int, 2)}
	ctxKey = "k"
	bg     = context.Background()
	res    = [2]*regexp.Regexp{regexp.MustCompile("a+b"), regexp.MustCompile("a*b")}
)

var kinds = []kind{
	{"Value of pointer", func(r *rng) any { return reflect.ValueOf(pool[r.n(4)]) }},
	{"Value of map", func(r *rng) any { return reflect.ValueOf(mapsV[r.n(3)]) }},
	{"Value of chan", func(r *rng) any { return reflect.ValueOf(chans[r.n(2)]) }},
	{"Value of elem", func(r *rng) any { return reflect.ValueOf(pool[r.n(3)]).Elem() }},
	{"Value of field", func(r *rng) any { return reflect.ValueOf(pool[r.n(3)]).Elem().Field(r.n(2)) }},
	{"Value of slice elem", func(r *rng) any { return reflect.ValueOf(slices[r.n(2)]).Index(r.n(2)) }},
	{"Value zero", func(r *rng) any { return reflect.Zero(reflect.TypeOf(T{})) }},
	{"Value invalid or not", func(r *rng) any {
		if r.n(2) == 0 {
			return reflect.Value{}
		}
		return reflect.ValueOf(pool[0])
	}},
	{"Value of small int", func(r *rng) any { x := r.n(3); return reflect.ValueOf(x) }},
	{"Value of bool", func(r *rng) any { x := r.n(2) == 0; return reflect.ValueOf(x) }},
	{"Value of byte", func(r *rng) any { x := byte(r.n(3)); return reflect.ValueOf(x) }},
	{"Value of empty string", func(r *rng) any { x := strings.Repeat("a", 0); return reflect.ValueOf(x) }},
	{"Value of nil slice", func(r *rng) any { return reflect.ValueOf([]int(nil)) }},
	{"Value of zero int64", func(r *rng) any { x := int64(r.n(2)); return reflect.ValueOf(x) }},
	{"Value of empty struct", func(r *rng) any { return reflect.ValueOf(struct{}{}) }},
	{"Type", func(r *rng) any {
		return []reflect.Type{reflect.TypeOf(1), reflect.TypeOf(""), reflect.TypeOf(T{})}[r.n(3)]
	}},
	{"atomic.Pointer", func(r *rng) any {
		p := new(atomic.Pointer[T])
		if r.n(3) > 0 {
			p.Store(pool[r.n(4)])
		}
		return p
	}},
	{"atomic.Value", func(r *rng) any {
		p := new(atomic.Value)
		if r.n(3) > 0 {
			p.Store(r.n(2))
		}
		return p
	}},
	{"atomic.Value of pointer", func(r *rng) any { p := new(atomic.Value); p.Store(pool[r.n(3)]); return p }},
	{"atomic.Int64", func(r *rng) any { p := new(atomic.Int64); p.Store(int64(r.n(2))); return p }},
	{"atomic.Bool", func(r *rng) any { p := new(atomic.Bool); p.Store(r.n(2) == 0); return p }},
	{"atomic.Uint32", func(r *rng) any { p := new(atomic.Uint32); p.Add(uint32(r.n(2))); return p }},
	{"sync.Map", func(r *rng) any {
		p := new(sync.Map)
		if r.n(2) == 0 {
			p.Store("a", 1)
		}
		return p
	}},
	{"sync.Mutex", func(r *rng) any {
		p := new(sync.Mutex)
		switch r.n(3) {
		case 0:
			p.Lock()
		case 1:
			p.Lock()
			p.Unlock()
		}
		return p
	}},
	{"sync.RWMutex", func(r *rng) any {
		p := new(sync.RWMutex)
		switch r.n(5) {
		case 0:
			p.Lock()
		case 1:
			p.Lock()
			p.Unlock()
		case 2:
			p.RLock()
		case 3:
			p.RLock()
			p.RUnlock()
		}
		return p
	}},
	{"sync.Once", func(r *rng) any {
		p := new(sync.Once)
		if r.n(2) == 0 {
			p.Do(func() {})
		}
		return p
	}},
	{"sync.WaitGroup", func(r *rng) any {
		p := new(sync.WaitGroup)
		k := r.n(3)
		p.Add(k)
		if k > 1 {
			p.Done()
			p.Done()
		}
		return p
	}},
	{"sync.Pool", func(r *rng) any {
		p := new(sync.Pool)
		switch r.n(3) {
		case 0:
			p.Put(1)
		case 1:
			p.New = func() any { return 1 }
		}
		return p
	}},
	{"sync.Cond", func(r *rng) any { return sync.NewCond(new(sync.Mutex)) }},
	{"time.Time", func(r *rng) any {
		return time.Unix(int64(r.n(2)), 0).In([]*time.Location{time.UTC, time.FixedZone("x", 60)}[r.n(2)])
	}},
	{"time.Location", func(r *rng) any { return time.FixedZone("x", r.n(2)*60) }},
	{"bytes.Buffer", func(r *rng) any {
		b := bytes.NewBufferString("abc"[:r.n(3)])
		if r.n(2) == 0 {
			b.ReadByte()
		}
		return b
	}},
	{"strings.Builder", func(r *rng) any { b := new(strings.Builder); b.WriteString("abc"[:r.n(3)]); return b }},
	{"strings.Reader", func(r *rng) any {
		b := strings.NewReader("abc")
		if r.n(2) == 0 {
			b.ReadByte()
		}
		return b
	}},
	{"strings.Replacer", func(r *rng) any { return strings.NewReplacer("a", "bc"[:1+r.n(2)]) }},
	{"bufio.Reader", func(r *rng) any {
		b := bufio.NewReader(strings.NewReader("abc"))
		if r.n(2) == 0 {
			b.Peek(1)
		}
		return b
	}},
	{"big.Int", func(r *rng) any { return big.NewInt(int64(r.n(2))) }},
	{"big.Float", func(r *rng) any { return big.NewFloat(float64(r.n(2))) }},
	{"big.Rat", func(r *rng) any { return big.NewRat(int64(r.n(2)), 3) }},
	{"list.List", func(r *rng) any {
		l := list.New()
		for i := r.n(3); i > 0; i-- {
			l.PushBack(i)
		}
		return l
	}},
	{"ring.Ring", func(r *rng) any { return ring.New(1 + r.n(2)) }},
	{"regexp", func(r *rng) any { return res[r.n(2)] }},
	{"context.WithValue", func(r *rng) any { return context.WithValue(bg, ctxKey, r.n(2)) }},
	{"context.WithCancel", func(r *rng) any {
		c, f := context.WithCancel(bg)
		if r.n(2) == 0 {
			f()
		}
		return c
	}},
	{"errors.New", func(r *rng) any { return errors.New("ab"[:1+r.n(2)]) }},
	{"fmt.Errorf", func(r *rng) any { return fmt.Errorf("x %w", errors.New("ab"[:1+r.n(2)])) }},
	{"errors.Join", func(r *rng) any { return errors.Join(errors.New("ab"[:1+r.n(2)]), os.ErrNotExist) }},
	{"netip.Addr", func(r *rng) any { return netip.MustParseAddr([]string{"1.2.3.4", "::1", "::1%a", "::1%b"}[r.n(4)]) }},
	{"netip.Prefix", func(r *rng) any { return netip.MustParsePrefix([]string{"1.2.3.0/24", "1.2.3.0/25"}[r.n(2)]) }},
	{"net.IPNet", func(r *rng) any { _, n, _ := net.ParseCIDR([]string{"1.2.3.0/24", "1.2.3.0/25"}[r.n(2)]); return n }},
	{"unique.Handle", func(r *rng) any { return unique.Make([]string{"a", "b"}[r.n(2)]) }},
	{"weak.Pointer", func(r *rng) any { return weak.Make(pool[r.n(3)]) }},
	{"url", func(r *rng) any { u, _ := url.Parse([]string{"http://a/b?c=d", "http://u:p@a/b"}[r.n(2)]); return u }},
	{"http.Header", func(r *rng) any { h := http.Header{}; h.Add("a", strconv.Itoa(r.n(2))); return h }},
	{"http.Request", func(r *rng) any { q, _ := http.NewRequest("GET", "http://a/"+strconv.Itoa(r.n(2)), nil); return q }},
	{"sha256", func(r *rng) any { h := sha256.New(); h.Write([]byte("ab"[:r.n(2)])); return h }},
	{"crc32", func(r *rng) any { h := crc32.NewIEEE(); h.Write([]byte("ab"[:r.n(2)])); return h }},
	{"maphash.Seed", func(r *rng) any { return maphash.MakeSeed() }},
	{"rand.Rand", func(r *rng) any { return rand.New(rand.NewSource(int64(r.n(2)))) }},
	{"rand/v2 PCG", func(r *rng) any {
		p := rand2.NewPCG(1, uint64(r.n(2)))
		if r.n(2) == 0 {
			p.Uint64()
		}
		return p
	}},
	{"rand/v2 ChaCha8", func(r *rng) any {
		p := rand2.NewChaCha8([32]byte{byte(r.n(2))})
		if r.n(2) == 0 {
			p.Uint64()
		}
		return p
	}},
	{"template", func(r *rng) any {
		return template.Must(template.New("x").Parse([]string{"a{{.}}", "b{{.}}"}[r.n(2)])).Tree
	}},
	{"syscall error", func(r *rng) any { _, e := os.Open([]string{"/nope", "/nopf"}[r.n(2)]); return e }},
}

type box struct {
	Name string
	V    any
	in   any
}

func pair(r *rng, k kind) (a, b any, how string) {
	a, b = k.make(r), k.make(r)
	switch r.n(8) {
	case 0:
		b, how = a, "same"
	case 1:
		a, b, how = box{"n", a, 1}, box{"n", b, 1}, "in a struct"
	case 2:
		a, b, how = &box{"n", 1, a}, &box{"n", 1, b}, "in an unexported field"
	case 3:
		a, b, how = []any{1, a}, []any{1, b}, "in a slice"
	case 4:
		a, b, how = map[string]any{"k": a}, map[string]any{"k": b}, "in a map"
	case 5:
		a, b, how = [2]any{a, b}, [2]any{a, b}, "same in an array"
	}
	return
}

func main() {
	seed, rounds := 1, 6
	if len(os.Args) > 1 {
		seed, _ = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) > 2 {
		rounds, _ = strconv.Atoi(os.Args[2])
	}
	r := &rng{uint64(seed)*0x9E3779B97F4A7C15 + 1}
	for _, k := range kinds {
		for i := range rounds {
			a, b, how := pair(r, k)
			func() {
				defer func() {
					if e := recover(); e != nil {
						fmt.Println(k.name, i, how, "panic", e)
					}
				}()
				fmt.Println(k.name, i, how, reflect.DeepEqual(a, b), reflect.DeepEqual(b, a))
			}()
		}
	}
}
