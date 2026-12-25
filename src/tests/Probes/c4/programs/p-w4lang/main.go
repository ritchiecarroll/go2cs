package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"
)

type Num interface{ ~int | ~float64 }

func Sum[T Num](xs ...T) (s T) { for _, x := range xs { s += x }; return }
func Map[T, U any](s iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(y func(U) bool) { for x := range s { if !y(f(x)) { return } } }
}

type Tree[T cmp.Ordered] struct{ l, r *Tree[T]; v T }

func (t *Tree[T]) Ins(v T) *Tree[T] {
	if t == nil { return &Tree[T]{v: v} }
	if v < t.v { t.l = t.l.Ins(v) } else { t.r = t.r.Ins(v) }
	return t
}
func (t *Tree[T]) All() iter.Seq[T] { return func(y func(T) bool) { t.push(y) } }
func (t *Tree[T]) push(y func(T) bool) bool { return t == nil || t.l.push(y) && y(t.v) && t.r.push(y) }

type Animal interface{ Sound() string }
type Dog struct{ name string }

func (d *Dog) Sound() string { if d == nil { return "nil dog" }; return d.name }

type Puppy struct{ *Dog; age int }
type MyErr struct{ code int }

func (e *MyErr) Error() string { return fmt.Sprint("code ", e.code) }
func mayFail(b bool) error { var e *MyErr; if b { e = &MyErr{3} }; return e }

type Rec struct {
	Name string            `json:"name"`
	Tags []string          `json:"tags,omitempty"`
	M    map[string]any    `json:"m"`
	T    time.Duration
	P    *Rec              `json:"p,omitempty"`
}

func deferOrder() (r int) { defer func() { r *= 2 }(); for i := range 3 { defer func() { r += i }() }; return 10 }

func main() {
	fmt.Println(Sum(1, 2, 3), Sum(1.5, 2))
	var t *Tree[string]
	for _, w := range strings.Fields("the quick brown fox jumps over") { t = t.Ins(w) }
	for s := range Map(t.All(), strings.ToUpper) { if s == "QUICK" { break }; fmt.Print(s, " ") }
	fmt.Println()
	var fs []func() int
	for i := 0; i < 3; i++ { fs = append(fs, func() int { i += 10; return i }) }
	for _, f := range fs { fmt.Print(f(), f(), " ") }
	fmt.Println(deferOrder())
	var a Animal = (*Dog)(nil)
	fmt.Println(a == nil, a.Sound(), Puppy{&Dog{"rex"}, 1}.Sound(), mayFail(false) == nil)
	var me *MyErr
	w := fmt.Errorf("wrap: %w", mayFail(true))
	fmt.Println(errors.As(w, &me), me.code, w)
	m := map[int]bool{}
	for i := range 50 { m[i] = true }
	diff := false
	first := fmt.Sprint(slices.Collect(maps.Keys(m)))
	for range 10 { if fmt.Sprint(slices.Collect(maps.Keys(m))) != first { diff = true } }
	fmt.Println("random order", diff, len(m))
	b, err := json.Marshal(Rec{"n", []string{"a"}, map[string]any{"z": 1, "a": []int{1}}, time.Second, &Rec{}})
	fmt.Println(string(b), err)
	var r Rec
	fmt.Println(json.Unmarshal(b, &r), r.M["z"], r.P.Name == "")
	template.Must(template.New("x").Parse("{{range $i, $e := .}}{{$i}}={{$e | printf \"%q\"}};{{end}}\n")).Execute(os.Stdout, []string{"p", "q"})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "hi %s %v", r.URL.Path, r.TLS != nil) }))
	resp, err := srv.Client().Get(srv.URL + "/x")
	if err != nil { fmt.Println(err) } else { bb, _ := io.ReadAll(resp.Body); fmt.Println(string(bb), resp.StatusCode); resp.Body.Close() }
	srv.Close()
	h2 := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.Proto) }))
	h2.EnableHTTP2 = true
	h2.StartTLS()
	resp, err = h2.Client().Get(h2.URL)
	if err != nil { fmt.Println(err) } else { bb, _ := io.ReadAll(resp.Body); fmt.Println(string(bb), resp.Proto); resp.Body.Close() }
	h2.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	c := make(chan int)
	var wg sync.WaitGroup
	for i := range 4 { wg.Add(1); go func() { defer wg.Done(); c <- i }() }
	go func() { wg.Wait(); close(c) }()
	var got []int
	for v := range c { got = append(got, v) }
	sort.Ints(got)
	fmt.Println(got)
	select {
	case <-ctx.Done(): fmt.Println(ctx.Err())
	case <-time.After(5 * time.Second): fmt.Println("late")
	}
	func() {
		defer func() { fmt.Println("rec", recover()) }()
		var arr []int
		_ = arr[len(m)]
	}()
outer:
	for i := range 3 { for j := range 3 { if j == 2 { continue outer }; if i == 2 { break outer }; fmt.Print(i, j, " ") } }
	fmt.Println()
	next, stop := iter.Pull(t.All())
	v1, ok1 := next()
	stop()
	_, ok2 := next()
	fmt.Println(v1, ok1, ok2)
}
