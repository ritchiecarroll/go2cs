package main

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type Base struct {
	ID   int
	tags []string
}

func (b Base) Describe() string   { return fmt.Sprintf("Base(%d)", b.ID) }
func (b *Base) SetID(i int)       { b.ID = i }
func (b *Base) Tag(t ...string) *Base { b.tags = append(b.tags, t...); return b }

type Named interface{ Describe() string }
type Mid struct {
	Base
	Name string
}
type Top struct {
	*Mid
	Named2
	Extra map[string]int
}
type Named2 struct{ Label string }

func (n Named2) Hello() string   { return "hi " + n.Label }
func (m Mid) Describe() string   { return "Mid:" + m.Base.Describe() }

type Store interface {
	Get(k string) (string, error)
	Put(k, v string) error
}
type memStore struct {
	mu sync.Mutex
	m  map[string]string
}
type NotFound struct{ Key string }

func (n NotFound) Error() string { return "no key " + n.Key }
func (n NotFound) Is(t error) bool { return t == os.ErrNotExist }

func (s *memStore) Get(k string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.m[k]; ok {
		return v, nil
	}
	return "", NotFound{k}
}
func (s *memStore) Put(k, v string) error {
	if k == "" {
		return errors.New("empty key")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = v
	return nil
}

type loggingStore struct {
	Store
	log *strings.Builder
}

func (l loggingStore) Put(k, v string) error {
	err := l.Store.Put(k, v)
	fmt.Fprintf(l.log, "put(%s)=%v;", k, err)
	return err
}

type Option func(*Config)
type Config struct {
	Host    string
	Port    int
	Timeout time.Duration
	Retry   struct{ Max int }
}

func WithPort(p int) Option { return func(c *Config) { c.Port = p } }
func WithRetry(n int) Option { return func(c *Config) { c.Retry.Max = n } }
func New(opts ...Option) *Config {
	c := &Config{Host: "localhost", Port: 80, Timeout: 5 * time.Second}
	for _, o := range opts {
		o(c)
	}
	return c
}

func count(n int) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		defer fmt.Print("<end>")
		for i := 0; i < n; i++ {
			if !yield(i, strings.Repeat("#", i)) {
				return
			}
		}
	}
}
func gen[T any](xs ...T) <-chan T {
	c := make(chan T)
	go func() {
		defer close(c)
		for _, x := range xs {
			c <- x
		}
	}()
	return c
}
func sq(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for v := range in {
			out <- v * v
		}
		close(out)
	}()
	return out
}
func named() (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			s, err = s+"!", fmt.Errorf("wrapped: %v", r)
		}
	}()
	s = "partial"
	var m map[string]int
	m["x"] = 1
	return "full", nil
}

type State int

const (
	Idle State = iota
	Running
	Done
)

var stateNames = map[State]string{Idle: "idle", Running: "running", Done: "done"}
var transitions = map[State][]State{Idle: {Running}, Running: {Done, Idle}}
var order = compute()

func compute() []State { return []State{Done, base} }

const base = Running

func init() { stateNames[Done] += "*" }

func (s State) String() string { return stateNames[s] }

type upper struct{ w io.Writer }

func (u upper) Write(p []byte) (int, error) { return u.w.Write([]byte(strings.ToUpper(string(p)))) }

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v ...T) Set[T] {
	for _, x := range v {
		s[x] = struct{}{}
	}
	return s
}
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

type LinkedList[T any] struct {
	head *node[T]
	size int
}
type node[T any] struct {
	v    T
	next *node[T]
}

func (l *LinkedList[T]) Push(v T) { l.head = &node[T]{v, l.head}; l.size++ }
func (l *LinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.v) {
				return
			}
		}
	}
}
func GroupBy[K comparable, V any](xs []V, f func(V) K) map[K][]V {
	out := make(map[K][]V)
	for _, x := range xs {
		k := f(x)
		out[k] = append(out[k], x)
	}
	return out
}

func main() {
	t := Top{Mid: &Mid{Base{ID: 1}, "m"}, Named2: Named2{"L"}, Extra: map[string]int{}}
	t.SetID(7)
	t.Tag("a", "b").Tag("c")
	t.ID++
	t.Extra["k"]++
	t.Label += "!"
	var n Named = t
	fmt.Println(n.Describe(), t.Base.Describe(), t.ID, t.tags, t.Hello(), t.Name, len(t.Mid.Base.tags))
	var sb strings.Builder
	var st Store = loggingStore{&memStore{m: map[string]string{}}, &sb}
	fmt.Println(st.Put("a", "1"), st.Put("", "2"))
	_, err := st.Get("zz")
	var nf NotFound
	fmt.Println(err, errors.Is(err, os.ErrNotExist), errors.As(err, &nf), nf.Key, sb.String())
	fmt.Printf("%+v %v\n", *New(WithPort(8080), WithRetry(3)), New().Timeout)
	for i, s := range count(5) {
		if i == 1 {
			continue
		}
		if i == 3 {
			break
		}
		fmt.Print(i, s, " ")
	}
	fmt.Println()
	sum := 0
	for v := range sq(sq(gen(1, 2, 3))) {
		sum += v
	}
	fmt.Println(sum)
	fmt.Println(named())
	for i := 0; i < 3; i++ {
		defer func(n int) { fmt.Print("d", n, i, " ") }(i * 10)
	}
	fmt.Println(order, transitions[Running], transitions[Done] == nil, State(9), fmt.Sprintf("%d|%v|%s", Done, Done, Done))
	fmt.Fprintf(upper{os.Stdout}, "shout %d %v\n", 3, Idle)
	s := Set[string]{}.Add("x", "y")
	fmt.Println(s.Has("x"), s.Has("z"), len(s), s)
	var ll LinkedList[float64]
	for _, v := range []float64{1.5, 2, 3.25} {
		ll.Push(v)
	}
	fmt.Println(slices.Collect(ll.All()), ll.size)
	g := GroupBy([]string{"apple", "avocado", "bean", "cherry", "corn"}, func(s string) byte { return s[0] })
	keys := slices.Sorted(maps.Keys(g))
	for _, k := range keys {
		fmt.Printf("%c:%v ", k, g[k])
	}
	fmt.Println()
	arr := [3]int{1, 2, 3}
	for i, v := range arr {
		arr[2] = 10
		if i == 2 {
			fmt.Println("array range copy:", v)
		}
	}
	sl := arr[:]
	for i, v := range sl {
		sl[2] = 20
		if i == 2 {
			fmt.Println("slice range:", v)
		}
	}
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]
	b = append(b, 99)
	c := append(a[:1:1], 50)
	a = append(a[:2], a[3:]...)
	fmt.Println(a, b, c, len(b), cap(b), a[len(a)-1])
	a = slices.Insert(a, 1, 7, 8)
	a = slices.DeleteFunc(a, func(x int) bool { return x%2 == 0 })
	fmt.Println(a, slices.Max(a), slices.Equal(a, []int{1, 7}), slices.IndexFunc(a, func(x int) bool { return x > 1 }))
	type kv struct {
		k string
		v int
	}
	kvs := []kv{{"b", 2}, {"a", 2}, {"c", 1}}
	sort.SliceStable(kvs, func(i, j int) bool { return kvs[i].v < kvs[j].v })
	fmt.Printf("%v %+v\n", kvs, kvs[0])
	x := 1
	{
		x := x + 1
		x++
		_ = x
	}
	if x, err := fmt.Sscan("12", &x); err == nil {
		fmt.Println(x)
	}
	fmt.Println(x)
	p1, p2 := &Config{Port: 1}, &Config{Port: 1}
	fmt.Println(p1 == p2, *p1 == *p2, p1 != nil)
	var mu sync.RWMutex
	cond := make(chan struct{})
	res := make([]int, 4)
	var wg sync.WaitGroup
	for i := range res {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-cond
			mu.Lock()
			res[i] += i * i
			mu.Unlock()
		}(i)
	}
	close(cond)
	wg.Wait()
	fmt.Println(res)
	done := make(chan bool)
	data := make(chan int)
	go func() {
		defer close(done)
		for {
			select {
			case v, ok := <-data:
				if !ok {
					return
				}
				fmt.Print("got ", v, "; ")
			case <-time.After(3 * time.Second):
				fmt.Println("timeout")
				return
			}
		}
	}()
	for i := range 3 {
		data <- i
	}
	close(data)
	<-done
	fmt.Println()
	var np *Mid
	func() {
		defer func() { fmt.Println("r:", recover()) }()
		var e error = fmt.Errorf("x %w", io.EOF)
		var i any = e
		fmt.Println(errors.Unwrap(e) == io.EOF, i.(fmt.Stringer) == nil)
	}()
	func() {
		defer func() { r := recover(); e, ok := r.(error); fmt.Println(ok, e) }()
		fmt.Println(np.Describe())
	}()
	panic(fmt.Sprintf("fatal %d", 1))
}
