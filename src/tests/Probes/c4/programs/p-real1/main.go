package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"container/list"
	"container/ring"
	"encoding/base64"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"hash/fnv"
	"io"
	"math/big"
	"math/rand"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"text/scanner"
	"unicode"
	"crypto/md5"
	"crypto/sha256"
)

type Weekday uint

const (
	Sun Weekday = iota
	Mon
	Tue
)

var names = [...]string{Sun: "Sun", Mon: "Mon", Tue: "Tue"}

func (d Weekday) String() string {
	if int(d) < len(names) {
		return names[d]
	}
	return fmt.Sprintf("Weekday(%d)", uint(d))
}

type Flags uint8

const (
	A Flags = 1 << iota
	B
	_
	D
	All = A | B | D
)

func (f Flags) Has(x Flags) bool { return f&x != 0 }
func (f *Flags) Set(x Flags)     { *f |= x }
func (f *Flags) Clear(x Flags)   { *f &^= x }

type LRU struct {
	cap int
	ll  *list.List
	m   map[string]*list.Element
}
type entry struct {
	k string
	v any
}

func (c *LRU) Get(k string) (any, bool) {
	if e, ok := c.m[k]; ok {
		c.ll.MoveToFront(e)
		return e.Value.(*entry).v, true
	}
	return nil, false
}
func (c *LRU) Put(k string, v any) {
	if e, ok := c.m[k]; ok {
		e.Value.(*entry).v = v
		c.ll.MoveToFront(e)
		return
	}
	c.m[k] = c.ll.PushFront(&entry{k, v})
	if c.ll.Len() > c.cap {
		b := c.ll.Back()
		delete(c.m, b.Value.(*entry).k)
		c.ll.Remove(b)
	}
}

type Item struct {
	s   string
	p   int
	idx int
}
type PQ []*Item

func (q PQ) Len() int            { return len(q) }
func (q PQ) Less(i, j int) bool  { return q[i].p > q[j].p }
func (q PQ) Swap(i, j int)       { q[i], q[j] = q[j], q[i]; q[i].idx = i; q[j].idx = j }
func (q *PQ) Push(x any)         { it := x.(*Item); it.idx = len(*q); *q = append(*q, it) }
func (q *PQ) Pop() any           { o := *q; n := len(o); it := o[n-1]; o[n-1] = nil; *q = o[:n-1]; return it }

type Expr interface{ Eval(env map[string]float64) (float64, error) }
type (
	Numb  float64
	Var   string
	BinOp struct {
		Op   byte
		L, R Expr
	}
)

var ErrDiv = errors.New("division by zero")

func (n Numb) Eval(map[string]float64) (float64, error) { return float64(n), nil }
func (v Var) Eval(e map[string]float64) (float64, error) {
	if x, ok := e[string(v)]; ok {
		return x, nil
	}
	return 0, fmt.Errorf("undefined %q", string(v))
}
func (b *BinOp) Eval(e map[string]float64) (r float64, err error) {
	l, err := b.L.Eval(e)
	if err != nil {
		return 0, fmt.Errorf("left: %w", err)
	}
	rr, err := b.R.Eval(e)
	if err != nil {
		return
	}
	switch b.Op {
	case '+':
		r = l + rr
	case '*':
		r = l * rr
	case '/':
		if rr == 0 {
			return 0, ErrDiv
		}
		r = l / rr
	default:
		panic("bad op " + string(b.Op))
	}
	return
}

type Option func(*Server)
type Server struct {
	host string
	port int
	tags []string
	log  func(string, ...any)
}

func WithPort(p int) Option          { return func(s *Server) { s.port = p } }
func WithTags(t ...string) Option    { return func(s *Server) { s.tags = append(s.tags, t...) } }
func NewServer(h string, o ...Option) *Server {
	s := &Server{host: h, port: 80, log: func(f string, a ...any) { fmt.Printf("[log] "+f+"\n", a...) }}
	for _, f := range o {
		f(s)
	}
	return s
}

type Handler func(string) string
type MW func(Handler) Handler

func chain(h Handler, m ...MW) Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

type State int

const (
	Idle State = iota
	Run
	Stop
)

var trans = map[State]map[string]State{Idle: {"start": Run}, Run: {"stop": Stop, "pause": Idle}}

type Matrix [3][3]int

func (m Matrix) Mul(o Matrix) (r Matrix) {
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				r[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return
}

type Person struct {
	XMLName xml.Name `xml:"person"`
	Name    string   `xml:"name,attr"`
	Emails  []string `xml:"contact>email"`
	Age     int      `xml:"age,omitempty"`
}
type upper struct{ r io.Reader }

func (u upper) Read(b []byte) (int, error) {
	n, err := u.r.Read(b)
	copy(b, bytes.ToUpper(b[:n]))
	return n, err
}

func main() {
	fmt.Println(Mon, Weekday(9), []Weekday{Sun, Tue}, map[Weekday]int{Tue: 1, Sun: 2})
	fmt.Printf("%v %d %s %x %q %+v %#v\n", Mon, Mon, Mon, Mon, Mon, Mon, Mon)
	var f Flags
	f.Set(A | D)
	f.Clear(A)
	fmt.Println(f, f.Has(D), f.Has(A), All, ^f, All&^B)
	c := &LRU{2, list.New(), map[string]*list.Element{}}
	c.Put("a", 1)
	c.Put("b", "x")
	c.Get("a")
	c.Put("c", nil)
	_, ok := c.Get("b")
	v, ok2 := c.Get("c")
	fmt.Println(ok, v, ok2, len(c.m), c.ll.Len())
	pq := &PQ{}
	heap.Init(pq)
	for i, s := range strings.Fields("low high mid top") {
		heap.Push(pq, &Item{s: s, p: []int{1, 5, 3, 9}[i]})
	}
	(*pq)[pq.Len()-1].p = 7
	heap.Fix(pq, pq.Len()-1)
	for pq.Len() > 0 {
		it := heap.Pop(pq).(*Item)
		fmt.Print(it.s, it.p, " ")
	}
	fmt.Println()
	e := &BinOp{'+', Numb(1), &BinOp{'*', Var("x"), Numb(2.5)}}
	fmt.Println(e.Eval(map[string]float64{"x": 2}))
	_, err := e.Eval(nil)
	fmt.Println(err)
	_, err = (&BinOp{'+', &BinOp{'/', Numb(1), Numb(0)}, Numb(1)}).Eval(nil)
	fmt.Println(err, errors.Is(err, ErrDiv), err == ErrDiv)
	fmt.Printf("%v %+v\n", *e.R.(*BinOp), *e.R.(*BinOp))
	s := NewServer("h", WithPort(8080), WithTags("a", "b"), WithTags())
	s.log("%s:%d %v", s.host, s.port, s.tags)
	h := chain(func(s string) string { return "(" + s + ")" }, func(n Handler) Handler { return func(s string) string { return "1" + n(s) + "1" } }, func(n Handler) Handler { return func(s string) string { return "2" + n(s) + "2" } })
	fmt.Println(h("x"))
	st := Idle
	for _, ev := range []string{"start", "pause", "start", "stop", "start"} {
		if n, ok := trans[st][ev]; ok {
			st = n
		} else {
			fmt.Print("bad:", ev)
		}
		fmt.Print(st, " ")
	}
	fmt.Println()
	m := Matrix{{1, 1, 0}, {1, 0, 0}, {0, 0, 1}}
	r := m
	for range 10 {
		r = r.Mul(m)
	}
	fmt.Println(r, m, r == m)
	sc := bufio.NewScanner(strings.NewReader("one two\r\nthree\n\nfour"))
	for sc.Scan() {
		fmt.Printf("%q ", sc.Text())
	}
	sc = bufio.NewScanner(strings.NewReader(" a bb  ccc"))
	sc.Split(bufio.ScanWords)
	for sc.Scan() {
		fmt.Print(len(sc.Bytes()))
	}
	fmt.Println(sc.Err())
	br := bufio.NewReader(upper{strings.NewReader("héllo\nworld")})
	l, err := br.ReadString('\n')
	rr, sz, _ := br.ReadRune()
	br.UnreadRune()
	rest, err2 := br.ReadString('\n')
	fmt.Printf("%q %v %c %d %q %v\n", l, err, rr, sz, rest, err2)
	var x Person
	err = xml.Unmarshal([]byte(`<person name="Bob"><contact><email>a@b</email><email>c</email></contact><age>5</age></person>`), &x)
	fmt.Println(x.Name, x.Emails, x.Age, err)
	xb, err := xml.MarshalIndent(Person{Name: "A<", Emails: []string{"e&"}}, "", " ")
	fmt.Println(string(xb), err)
	cr := csv.NewReader(strings.NewReader("a,\"b \"\"q\"\"\",c\n1,,3\n"))
	recs, err := cr.ReadAll()
	fmt.Printf("%q %v\n", recs, err)
	cw := csv.NewWriter(os.Stdout)
	cw.Write([]string{"x y", "a,b", "q\"", ""})
	cw.Flush()
	fmt.Println(base64.StdEncoding.EncodeToString([]byte("hello?>")), base64.RawURLEncoding.EncodeToString([]byte{0xfb, 0xff}), hex.EncodeToString([]byte("hi")))
	fmt.Print(hex.Dump([]byte("0123456789abcdefXYZ")))
	bb := binary.BigEndian.AppendUint32(nil, 0xdeadbeef)
	bb = binary.LittleEndian.AppendUint16(bb, 0x1234)
	bb = binary.AppendVarint(bb, -300)
	vv, n := binary.Varint(bb[6:])
	fmt.Println(bb, binary.LittleEndian.Uint32(bb), vv, n)
	var hdr struct {
		A uint8
		B int16
		C [2]uint32
		D float32
	}
	err = binary.Read(bytes.NewReader([]byte{1, 0xff, 0xfe, 0, 0, 0, 1, 0, 0, 0, 2, 0x3f, 0x80, 0, 0}), binary.BigEndian, &hdr)
	fmt.Println(hdr, err, binary.Size(hdr))
	fmt.Printf("%08x %x %x %x\n", crc32.ChecksumIEEE([]byte("abc")), md5.Sum([]byte("abc")), sha256.Sum256(nil), func() uint64 { h := fnv.New64a(); h.Write([]byte("abc")); return h.Sum64() }())
	a, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	b := big.NewInt(987654321)
	fmt.Println(new(big.Int).Mul(a, b), new(big.Int).Mod(a, b), new(big.Int).Exp(b, big.NewInt(5), nil), a.Cmp(b), new(big.Int).Neg(a), big.NewRat(6, -4), new(big.Int).Lsh(b, 70))
	fmt.Println(new(big.Float).SetPrec(100).Quo(big.NewFloat(1), big.NewFloat(3)), new(big.Int).Div(big.NewInt(-7), big.NewInt(2)), new(big.Int).Quo(big.NewInt(-7), big.NewInt(2)))
	rng := rand.New(rand.NewSource(42))
	fmt.Println(rng.Intn(100), rng.Intn(100), rng.Float64(), rng.Perm(5), rng.Int63(), rng.NormFloat64(), rng.Uint32())
	u, err := url.Parse("https://us%20er:p@ex.com:80/a%2Fb/c?q=1&q=2&z=%C3%A9#frag")
	fmt.Println(u.Host, u.Port(), u.Path, u.RawPath, u.Query()["q"], u.Query().Get("z"), u.Fragment, u.User, u, err)
	fmt.Println(url.QueryEscape("a b&c=é/"), url.PathEscape("a b/c"), url.Values{"b": {"2"}, "a": {"1", "x y"}}.Encode())
	fmt.Println(path.Join("a", "../b", "/c"), path.Clean("/../a//b/."), path.Base("/a/b/"), path.Ext("x.tar.gz"), filepath.Join("a", "..", ".."), path.Dir("a"))
	re := regexp.MustCompile(`(?P<y>\d{4})-(\d\d)?`)
	fmt.Printf("%q %v %q %v %q\n", re.FindAllStringSubmatch("2024-05 1999-", -1), re.FindStringSubmatchIndex("x2024-"), re.ReplaceAllString("2024-05", "${2}/$y"), re.SubexpNames(), re.Split("a2024-05b1999-c", -1))
	var ts scanner.Scanner
	ts.Init(strings.NewReader("x := 3.14 // c\n \"s\" 'c'"))
	for t := ts.Scan(); t != scanner.EOF; t = ts.Scan() {
		fmt.Print(ts.Position, scanner.TokenString(t), ts.TokenText(), " ")
	}
	fmt.Println()
	ri := ring.New(3)
	for i := range 3 {
		ri.Value = i
		ri = ri.Next()
	}
	ri.Do(func(v any) { fmt.Print(v) })
	fmt.Println(unicode.IsUpper('É'), unicode.IsLetter('世'), unicode.IsSpace('\u00a0'), unicode.In('α', unicode.Greek), unicode.SimpleFold('k'))
	words := strings.FieldsFunc("The cat the dog The end", func(r rune) bool { return !unicode.IsLetter(r) })
	freq := map[string]int{}
	for _, w := range words {
		freq[strings.ToLower(w)]++
	}
	type kv struct {
		k string
		v int
	}
	var kvs []kv
	for k, v := range freq {
		kvs = append(kvs, kv{k, v})
	}
	slices.SortFunc(kvs, func(a, b kv) int {
		if a.v != b.v {
			return b.v - a.v
		}
		return strings.Compare(a.k, b.k)
	})
	fmt.Printf("%v %+v\n", kvs, kvs)
	rt := reflect.TypeOf(Person{})
	for i := range rt.NumField() {
		fd := rt.Field(i)
		fmt.Print(fd.Name, " ", fd.Type, " ", fd.Tag.Get("xml"), ";")
	}
	fmt.Println(reflect.DeepEqual(map[string][]int{"a": {1}}, map[string][]int{"a": {1}}), reflect.DeepEqual([]int{}, []int(nil)), reflect.ValueOf(&f).Elem().Kind(), reflect.TypeOf(h), rt.NumMethod(), reflect.TypeOf(pq).NumMethod())
	pr, pw := io.Pipe()
	go func() { fmt.Fprint(pw, "piped data"); pw.CloseWithError(errors.New("pipe done")) }()
	data, err := io.ReadAll(io.TeeReader(io.LimitReader(pr, 100), io.Discard))
	fmt.Println(string(data), err)
	mr := io.MultiReader(strings.NewReader("ab"), strings.NewReader("cd"))
	buf := make([]byte, 3)
	n, err = io.ReadFull(mr, buf)
	n2, err2 := io.ReadFull(mr, buf)
	fmt.Println(n, err, n2, err2, string(buf))
	w := bufio.NewWriterSize(os.Stdout, 16)
	fmt.Fprintf(w, "%s\n", strings.Repeat("=", 40))
	w.Flush()
	rp := strings.NewReplacer("<", "&lt;", "a", "b", "b", "a")
	fmt.Println(rp.Replace("<ab>"), strings.Count("cheese", "e"), strings.Count("abc", ""), strings.LastIndex("go gopher", "go"), strings.TrimLeft("xxabc", "x"), strings.TrimPrefix("abc", "ab"), strings.TrimFunc("12a3", unicode.IsDigit), strings.ContainsAny("abc", "xc"), strings.IndexByte("abc", 'c'))
	before, after, found := strings.Cut("k=v=w", "=")
	fmt.Println(before, after, found)
}
