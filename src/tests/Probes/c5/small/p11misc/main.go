package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

type Visitor interface {
	VisitFile(*File) bool
	VisitDir(*Dir) bool
}
type FSNode interface {
	Accept(Visitor)
	Size() int64
	Path() string
}
type File struct {
	name   string
	size   int64
	parent *Dir
}
type Dir struct {
	name     string
	parent   *Dir
	children []FSNode
	index    map[string]FSNode
}

func (f *File) Accept(v Visitor) { v.VisitFile(f) }
func (d *Dir) Accept(v Visitor) {
	if v.VisitDir(d) {
		for _, c := range d.children {
			c.Accept(v)
		}
	}
}
func (f File) Size() int64 { return f.size }
func (d *Dir) Size() (n int64) {
	for _, c := range d.children {
		n += c.Size()
	}
	return
}
func (f *File) Path() string { return f.parent.Path() + "/" + f.name }
func (d *Dir) Path() string {
	if d.parent == nil {
		return d.name
	}
	return d.parent.Path() + "/" + d.name
}
func (d *Dir) Mk(name string) *Dir {
	c := &Dir{name: name, parent: d, index: map[string]FSNode{}}
	d.children, d.index[name] = append(d.children, c), c
	return c
}
func (d *Dir) Touch(name string, size int64) *Dir {
	f := &File{name, size, d}
	d.children = append(d.children, f)
	d.index[name] = f
	return d
}

type counter struct {
	files, dirs int
	skip        string
	depth       map[string]int
}

func (c *counter) VisitFile(f *File) bool { c.files++; c.depth[f.Path()] = strings.Count(f.Path(), "/"); return true }
func (c *counter) VisitDir(d *Dir) bool   { c.dirs++; return d.name != c.skip }

type State func(*machine) State
type machine struct {
	in  string
	pos int
	out []string
}

func start(m *machine) State {
	if m.pos >= len(m.in) {
		return nil
	}
	if c := m.in[m.pos]; c >= '0' && c <= '9' {
		return number
	} else if c == ' ' {
		m.pos++
		return start
	}
	return word
}
func number(m *machine) State {
	n := 0
	for ; m.pos < len(m.in) && m.in[m.pos]-'0' < 10; m.pos++ {
		n = n*10 + int(m.in[m.pos]-'0')
	}
	m.out = append(m.out, "#"+strconv.Itoa(n))
	return start
}
func word(m *machine) State {
	i := m.pos
	for m.pos < len(m.in) && m.in[m.pos] != ' ' {
		m.pos++
	}
	m.out = append(m.out, strconv.Quote(m.in[i:m.pos]))
	return start
}

type User struct {
	Name  string `json:"name" validate:"required"`
	Email string `validate:"email"`
	Age   int    `validate:"min=18"`
	note  string
}

func validate(v any) (errs []string) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		tag, ok := f.Tag.Lookup("validate")
		if !ok {
			continue
		}
		fv := rv.Field(i)
		switch {
		case tag == "required" && fv.IsZero():
			errs = append(errs, f.Name+" required")
		case tag == "email" && !strings.Contains(fv.String(), "@"):
			errs = append(errs, f.Name+" not email: "+fv.String())
		case strings.HasPrefix(tag, "min="):
			if n, _ := strconv.ParseInt(tag[4:], 10, 64); fv.Int() < n {
				errs = append(errs, fmt.Sprintf("%s %d<%d", f.Name, fv.Int(), n))
			}
		}
	}
	return
}

type Bitset []uint64

func (b *Bitset) Set(i int) {
	for len(*b) <= i/64 {
		*b = append(*b, 0)
	}
	(*b)[i/64] |= 1 << (i % 64)
}
func (b Bitset) Has(i int) bool { return i/64 < len(b) && b[i/64]&(1<<(i%64)) != 0 }
func (b Bitset) Each(f func(int)) {
	for w, x := range b {
		for x != 0 {
			t := x & -x
			n := 0
			for t>>n != 1 {
				n++
			}
			f(w*64 + n)
			x ^= t
		}
	}
}

type Ring struct {
	buf        [4]string
	head, size int
}

func (r *Ring) Push(s string) {
	r.buf[(r.head+r.size)%len(r.buf)] = s
	if r.size < len(r.buf) {
		r.size++
	} else {
		r.head = (r.head + 1) % len(r.buf)
	}
}
func (r Ring) All() []string {
	out := make([]string, r.size)
	for i := range out {
		out[i] = r.buf[(r.head+i)%cap(r.buf)]
	}
	return out
}

var requests atomic.Int32
var version, build = "1.0", func() int { return 7 }()

func toRoman(n int) string {
	var sb strings.Builder
	for _, r := range []struct {
		v int
		s string
	}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
		for n >= r.v {
			sb.WriteString(r.s)
			n -= r.v
		}
	}
	return sb.String()
}
func collatz(n uint) (steps int) {
	for ; n != 1; steps++ {
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
	}
	return
}

func main() {
	root := &Dir{name: "", index: map[string]FSNode{}}
	root.Mk("etc").Touch("hosts", 10).Touch("pw", 20)
	root.Mk("tmp").Mk("deep").Touch("x", 5)
	root.Touch("r", 1)
	c := &counter{skip: "tmp", depth: map[string]int{}}
	root.Accept(c)
	fmt.Println(root.Size(), c.files, c.dirs, c.depth, root.index["etc"].Size(), root.index["tmp"].(*Dir).children[0].Path())
	m := &machine{in: "abc 123 d4 55"}
	for s := State(start); s != nil; {
		s = s(m)
	}
	fmt.Println(m.out, len(m.out))
	fmt.Println(validate(User{Email: "x", Age: 3}), validate(&User{"a", "a@b", 20, ""}) == nil)
	var b Bitset
	for _, i := range []int{3, 64, 130} {
		b.Set(i)
	}
	b.Each(func(i int) { fmt.Print(i, " ") })
	fmt.Println(b.Has(64), b.Has(65), b.Has(999), len(b))
	var r Ring
	for _, s := range strings.Split("a,b,c,d,e,f", ",") {
		r.Push(s)
	}
	fmt.Println(r.All(), r, r.buf[len(r.buf)-1])
	requests.Add(5)
	fmt.Println(requests.Load(), requests.CompareAndSwap(5, 6), version, build)
	fmt.Println(toRoman(1994), collatz(27))
	s := "日本語 text"
	fmt.Println(len(s), utf8.RuneCountInString(s), s[3:6], []byte(s)[:3], strings.ToTitle(s), strings.IndexRune(s, '語'))
	for i, w := 0, 0; i < len(s); i += w {
		r, n := utf8.DecodeRuneInString(s[i:])
		w = n
		if n > 1 {
			fmt.Printf("%d:%c:%U ", i, r, r)
		}
	}
	fmt.Println(utf8.ValidString("a\xffb"), []rune("a\xffb"), "a\xffb"[1])
	fmt.Printf("%s|%10s|%-10s|%.2s|%q|%x|% x|%+q\n", s[:3], "日本", "日本", "日本語", 'x', "hi", "hi", "日")
	fmt.Printf("%t|%v|%p|%v|%08.3f|%+.2e|%g|%6d|%-6d|%06d|%x|%#v\n", true, nil, nil, [3]byte{1, 2}, 3.14159, 12345.678, 1e-7, 42, 42, -42, -255, []any{1, "a", nil, 2.0})
	fmt.Printf("%v %v %+v %#v\n", struct{}{}, &struct{ A int }{1}, struct {
		A *int
		B []string
	}{}, map[string][]int{"a": {1}})
	fmt.Printf("%[2]d %[1]d %d|%v|%s\n", 1, 2, time.Duration(0), []string{"a b", "c"})
	fmt.Printf("%3c|%-3c|%03d|%+d|%x|%X|%o|%b\n", 'a', 'b', 7, 7, 3.5, "hi", 64, -5)
	fmt.Println(fmt.Sprint("a", 1, 2, "b", "c", 3.0, nil, 'x'), fmt.Sprintln("a", 1), fmt.Sprintf("%d%%", 50), fmt.Sprintf("%v", []error{nil}))
	if len(os.Args) > 5 {
		return
	}
	goto end
end:
	fmt.Println("end")
}
