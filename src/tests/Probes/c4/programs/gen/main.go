// gen SEED TYPES DIR NAME: a module of packages whose structs embed each other at random; every promoted field and method is used.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type method struct{ name, sig, args, body string } // body: %N the number, %I the id

var pool = []method{
	{"Area", "() int", "", "return %N"},
	{"Name", "() string", "", "return \"%I\""},
	{"Close", "() error", "", "return nil"},
	{"Get", "(k string) (int, bool)", `"ab"`, "return %N + len(k), true"},
	{"Each", "(f func(int))", "func(i int) { fmt.Print(\"each \", i, \" \") }", "f(%N)"},
	{"String", "() string", "", "return \"str %I\""},
	{"Error", "() string", "", "return \"err %I\""},
	{"Join", "(p ...string) string", `"x", "y"`, "return \"%I\" + fmt.Sprint(len(p))"},
	{"Self", "() any", "", "return %N"},
	{"secret", "() int", "", "return %N + 100"},
	{"Read", "(p []byte) (int, error)", "make([]byte, 2)", "return len(p) + %N, nil"},
	{"Write", "(p []byte) (n int, err error)", "make([]byte, 3)", "return len(p) + %N, nil"},
	{"Storage", "() string", "", "return \"storage %I\""},
	{"Handlers", "() int", "", "return %N + 1000"},
	{"Len", "() int", "", "return %N % 7"},
	{"Pair", "(a, b int) (x, y int)", "1, 2", "return b + %N, a"},
	{"Err", "() error", "", "return nil"},
}

var names = []string{"registry", "Registry", "storage", "Storage", "context", "Context", "app", "App", "handlers", "Handlers", "driver", "Driver", "store", "Store",
	"cache", "Cache", "base", "Base", "node", "Node", "core", "Core", "io", "types", "Types", "Option", "option", "server", "Server", "config", "Config", "example", "Reader", "Writer", "Closer", "Stringer", "Handler", "Conn", "Locker", "FileInfo", "Buffer", "ResponseWriter", "Interface"}
var segs = []string{"registry", "storage", "context", "handlers", "driver", "cache", "app", "store", "types", "base", "node", "server", "config", "template", "http", "errors", "fs", "url", "sort", "time", "bytes", "io"}

type std struct{ expr, imp, val string }

var stds = []std{
	{"context.Context", "context", `context.WithValue(context.Background(), 1, "v")`}, {"error", "errors", `errors.New("e")`}, {"fmt.Stringer", "time", "time.Duration(5)"},
	{"io.Reader", "strings", `strings.NewReader("abc")`}, {"io.Closer", "io", `io.NopCloser(nil)`}, {"io.ReadWriter", "bytes", `bytes.NewBufferString("buf")`},
	{"sync.Locker", "sync", "&sync.Mutex{}"}, {"sync.Mutex", "sync", "sync.Mutex{}"}, {"*bytes.Buffer", "bytes", `bytes.NewBufferString("ptr")`},
	{"bytes.Buffer", "bytes", "bytes.Buffer{}"}, {"time.Duration", "time", "time.Duration(1500)"}, {"*strings.Reader", "strings", `strings.NewReader("sr")`},
	{"sort.Interface", "sort", "sort.IntSlice{2, 1}"}, {"*sync.RWMutex", "sync", "&sync.RWMutex{}"}, {"http.ResponseWriter", "net/http/httptest", "httptest.NewRecorder()"},
	{"http.Handler", "net/http", "http.NotFoundHandler()"}, {"int", "", "7"}, {"string", "", `"s7"`}, {"error", "errors", `errors.New("e2")`}, {"io.Writer", "bytes", `bytes.NewBufferString("w")`}, {"*url.URL", "net/url", `&url.URL{Host: "h"}`}, {"fs.FileInfo", "io/fs", "fs.FileInfo(nil)"}, {"net.Conn", "net", "net.Conn(nil)"}, {"error", "io", "io.EOF"},
}

type typ struct {
	name       string
	iface      bool
	make       string // the exported function that makes one
	generic    bool
	comparable bool
}
type pkg struct {
	path, name, dir string
	decls           []string
	types           []*typ
	imports         map[string]string // path -> local name
	checked         *types.Package
}

var (
	rnd  *rand.Rand
	pkgs []*pkg
	fset = token.NewFileSet()
	stdi = importer.ForCompiler(fset, "source", nil)
	num  = 10
)

func (p *pkg) Import(path string) (*types.Package, error) {
	for _, q := range pkgs {
		if q.path == path {
			return q.checked, nil
		}
	}
	return stdi.Import(path)
}

var stdPaths = []string{"context", "errors", "fmt", "io", "time", "strings", "bytes", "sync", "sort", "net", "net/http", "net/http/httptest", "net/url", "io/fs"}

func (p *pkg) source(extra ...string) string {
	body := strings.Join(append(slices.Clone(p.decls), extra...), "\n\n")
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport (\n", p.name)
	for _, s := range stdPaths {
		base := s[strings.LastIndex(s, "/")+1:]
		if uses(body, base) {
			if a := p.imports[s]; a != "" { // renamed
				continue
			}
			fmt.Fprintf(&b, "\t%q\n", s)
		}
	}
	for path, local := range p.imports {
		if uses(body, local) {
			fmt.Fprintf(&b, "\t%s %q\n", local, path)
		}
	}
	b.WriteString(")\n\n" + body + "\n")
	return b.String()
}
func uses(body, name string) bool {
	for i := 0; ; {
		j := strings.Index(body[i:], name+".")
		if j < 0 {
			return false
		}
		i += j
		if i == 0 || !(unicode.IsLetter(rune(body[i-1])) || unicode.IsDigit(rune(body[i-1])) || body[i-1] == '_' || body[i-1] == '.' || body[i-1] == '"') {
			return true
		}
		i += len(name)
	}
}
func (p *pkg) check(extra ...string) (*types.Package, error) {
	src := p.source(extra...)
	f, err := parser.ParseFile(fset, "x.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, src)
	}
	conf := types.Config{Importer: p}
	return conf.Check(p.path, fset, []*ast.File{f}, nil)
}
func (p *pkg) add(decl string, ts ...*typ) bool {
	t, err := p.check(decl)
	if err != nil {
		if os.Getenv("V") != "" {
			fmt.Fprintln(os.Stderr, p.path, err)
		}
		return false
	}
	p.decls = append(p.decls, decl)
	p.types = append(p.types, ts...)
	p.checked = t
	return true
}
func pick[T any](s []T) T { return s[rnd.Intn(len(s))] }
func (p *pkg) has(name string) bool {
	for _, t := range p.types {
		if t.name == name {
			return true
		}
	}
	for _, l := range p.imports {
		if l == name {
			return true
		}
	}
	for _, s := range stdPaths {
		if s[strings.LastIndex(s, "/")+1:] == name {
			return true
		}
	}
	return name == p.name && p.name == "main"
}
func mk(name string) string {
	if unicode.IsUpper(rune(name[0])) {
		return "MakeU" + name
	}
	return "MakeL" + name
}
func (p *pkg) fresh() string {
	for range 40 {
		if n := pick(names); !p.has(n) {
			return n
		}
	}
	num++
	return fmt.Sprintf("%s%d", pick(names), num)
}
func some(k int) []method {
	m := slices.Clone(pool)
	rnd.Shuffle(len(m), func(i, j int) { m[i], m[j] = m[j], m[i] })
	return m[:k]
}
func impl(recv string, m method, n, id string) string {
	b := strings.ReplaceAll(strings.ReplaceAll(m.body, "%N", n), "%I", id)
	return fmt.Sprintf("func (%s) %s%s { %s }", recv, m.name, m.sig, b)
}

type embed struct{ expr, val string } // expr: the field's type; val: a value of it

func (p *pkg) embed() embed {
	r := rnd.Float64()
	if r < .22 {
		s := pick(stds)
		if s.val == "net.Conn(nil)" || strings.HasPrefix(s.val, "fs.") && os.Getenv("USES") != "none" {
			return p.embed()
		}
		return embed{s.expr, s.val}
	}
	q := p
	if r > .62 && len(pkgs) > 1 {
		q = pkgs[rnd.Intn(len(pkgs)-1)]
	}
	if len(q.types) == 0 {
		return p.embed()
	}
	t := pick(q.types)
	pre := ""
	if q != p {
		if !unicode.IsUpper(rune(t.name[0])) {
			return p.embed()
		}
		pre = p.imports[q.path] + "."
	}
	name, val := pre+t.name, pre+t.make+"()"
	if t.generic {
		a := pick([]string{"int", "string", "[]byte", "*int"})
		name, val = name+"["+a+"]", pre+t.make+"["+a+"]()"
	}
	if !t.iface && rnd.Intn(2) == 0 {
		return embed{"*" + name, "ptr(" + val + ")"}
	}
	return embed{name, val}
}
func fieldName(e string) string {
	e = strings.TrimPrefix(e, "*")
	e, _, _ = strings.Cut(e, "[")
	return e[strings.LastIndex(e, ".")+1:]
}
func (p *pkg) newType() {
	num++
	n := p.fresh()
	id := p.name + "." + n
	N := strconv.Itoa(num)
	t := &typ{name: n, make: mk(n)}
	r := rnd.Float64()
	if r >= .37 && r < .44 && os.Getenv("NOGEN") != "" {
		r = .9
	}
	switch {
	case r < .20: // an interface and a type of its own that implements it
		t.iface = true
		var b, c strings.Builder
		fmt.Fprintf(&b, "type %s interface {\n", n)
		in := "impl" + n
		fmt.Fprintf(&c, "type %s struct{ n int }\n", in)
		for _, m := range some(1 + rnd.Intn(4)) {
			fmt.Fprintf(&b, "\t%s%s\n", m.name, m.sig)
			fmt.Fprintln(&c, impl("i "+in, m, "i.n", in))
		}
		b.WriteString("}\n")
		if rnd.Intn(3) == 0 { // one that embeds others
			var fs, vs []string
			for range 1 + rnd.Intn(2) {
				if e := p.embed(); !strings.HasPrefix(e.expr, "*") {
					fs, vs = append(fs, e.expr), append(vs, e.val)
				}
			}
			if len(fs) > 0 {
				decl := fmt.Sprintf("type %s interface {\n\t%s\n}\n\ntype %s struct {\n\t%s\n}\n\nfunc %s() %s { return %s{%s} }", n, strings.Join(fs, "\n\t"), in, strings.Join(fs, "\n\t"), t.make, n, in, strings.Join(vs, ", "))
				p.add(decl, t)
				return
			}
		}
		p.add(fmt.Sprintf("%s\n%s\nfunc %s() %s { return %s{%s} }", b.String(), c.String(), t.make, n, in, N), t)
	case r < .32: // a leaf struct with methods of its own
		var b strings.Builder
		fld := pick([]string{"n", "N", "Registry", "size", "app"})
		fmt.Fprintf(&b, "type %s struct{ %s int }\n", n, fld)
		for _, m := range some(1 + rnd.Intn(4)) {
			fmt.Fprintln(&b, impl("x "+pick([]string{"", "*"})+n, m, "x."+fld, id))
		}
		p.add(fmt.Sprintf("%s\nfunc %s() %s { return %s{%s} }", b.String(), t.make, n, n, N), t)
	case r < .37: // a defined number, func, slice or map with methods
		k := pick([][2]string{{"int", "(" + N + ")"}, {"string", `("s")`}, {"[]int", "{1, 2}"}, {"map[string]int", `{"a": 1}`}, {"func() int", "(func() int { return 3 })"}})
		var b strings.Builder
		for _, m := range some(1 + rnd.Intn(3)) {
			fmt.Fprintln(&b, impl("x "+n, m, N, id))
		}
		p.add(fmt.Sprintf("type %s %s\n\n%s\nfunc %s() %s { return %s%s }", n, k[0], b.String(), t.make, n, n, k[1]), t)
	case r < .44: // a generic struct, a leaf or with embeds
		t.generic = true
		var fs, vs []string
		for range rnd.Intn(3) {
			e := p.embed()
			fs, vs = append(fs, e.expr), append(vs, fieldName(e.expr)+": "+e.val)
		}
		m := some(1)[0]
		p.add(fmt.Sprintf("type %s[T any] struct {\n\t%s\n\tV T\n\tk int\n}\n\nfunc (g *%s[T]) Put(v T) { g.V = v }\nfunc (g %s[T]) Val() T { return g.V }\n%s\nfunc %s[T any]() %s[T] { return %s[T]{%s} }", n, strings.Join(fs, "\n\t"),
			n, n, impl("g "+pick([]string{"", "*"})+n+"[T]", m, "g.k", id), t.make, n, n, strings.Join(append(vs, "k: "+N), ", ")), t)
	case r < .52: // an alias
		e := p.embed()
		if strings.HasPrefix(e.expr, "*") {
			return
		}
		tv, err := p.check(fmt.Sprintf("type %s = %s", n, e.expr))
		if err != nil {
			return
		}
		t.iface = types.IsInterface(tv.Scope().Lookup(n).Type())
		p.add(fmt.Sprintf("type %s = %s\n\nfunc %s() %s { return %s }", n, e.expr, t.make, n, e.val), t)
	case r < .56: // a type defined over another
		e := p.embed()
		if strings.HasPrefix(e.expr, "*") {
			return
		}
		tv, err := p.check(fmt.Sprintf("type %s %s", n, e.expr))
		if err != nil {
			return
		}
		t.iface = types.IsInterface(tv.Scope().Lookup(n).Type())
		p.add(fmt.Sprintf("type %s %s\n\nfunc %s() %s { return %s(%s) }", n, e.expr, t.make, n, n, e.val), t)
	default: // a struct that embeds one to four
		var fs, vs []string
		same := rnd.Intn(3) == 0
		for range 1 + rnd.Intn(4) {
			e := p.embed()
			if u := fieldName(e.expr); same && strings.Contains(e.expr, ".") && unicode.IsUpper(rune(u[0])) && !p.has(u) {
				n, same = u, false
				t.name, t.make, id = n, mk(n), p.name+"."+n
			}
			tag := ""
			if rnd.Intn(8) == 0 {
				tag = " `json:\"" + strings.ToLower(fieldName(e.expr)) + "\"`"
			}
			fs, vs = append(fs, e.expr+tag), append(vs, fieldName(e.expr)+": "+e.val)
		}
		if rnd.Intn(2) == 0 {
			f := pick([]string{"n", "N", "k", "Size", "name", pick(names), pick(names), pick(pool).name, "Stringer", "Closer"})
			fs, vs = append(fs, f+" int"), append(vs, f+": "+N)
		}
		rnd.Shuffle(len(fs), func(i, j int) { fs[i], fs[j] = fs[j], fs[i] })
		var b strings.Builder
		if rnd.Intn(2) == 0 {
			for _, m := range some(1 + rnd.Intn(2)) {
				fmt.Fprintln(&b, impl("x "+pick([]string{"", "*"})+n, m, N, id))
			}
		}
		p.add(fmt.Sprintf("type %s struct {\n\t%s\n}\n\n%s\nfunc %s() %s { return %s{%s} }", n, strings.Join(fs, "\n\t"), b.String(), t.make, n, n, strings.Join(vs, ", ")), t)
	}
}

func printable(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer && u.Kind() != types.Uintptr
	case *types.Interface:
		return t.String() == "error"
	}
	return false
}

// uses writes a function that uses every field and method that sel has in the package at.
func (p *pkg) use(t types.Type, expr, label string, at *types.Package, ifaces [][2]string, fn string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func %s() {\n\tx := %s\n", fn, expr)
	seen := map[types.Type]bool{}
	fields, methods := map[string]bool{}, map[string]bool{}
	var walk func(types.Type)
	walk = func(t types.Type) {
		if pt, ok := t.Underlying().(*types.Pointer); ok {
			t = pt.Elem()
		}
		if seen[t] {
			return
		}
		seen[t] = true
		if s, ok := t.Underlying().(*types.Struct); ok {
			for f := range s.Fields() {
				fields[f.Name()] = true
				if f.Embedded() {
					walk(f.Type())
				}
			}
		}
		for _, r := range []types.Type{t, types.NewPointer(t)} {
			ms := types.NewMethodSet(r)
			for m := range ms.Methods() {
				methods[m.Obj().Name()] = true
			}
		}
	}
	walk(t)
	sorted := func(m map[string]bool) (l []string) {
		for k := range m {
			l = append(l, k)
		}
		slices.Sort(l)
		return
	}
	mode := os.Getenv("USES")
	if mode == "none" {
		b.WriteString("\t_ = x\n\tfmt.Println(\""+label+"\")\n}")
		return b.String()
	}
	for _, f := range sorted(fields) {
		o, _, _ := types.LookupFieldOrMethod(t, true, at, f)
		v, ok := o.(*types.Var)
		if !ok || !(v.Exported() || v.Pkg() == at) {
			continue
		}
		if bt, ok := v.Type().(*types.Basic); ok && bt.Info()&types.IsInteger != 0 && v.Pkg().Path() != "bytes" && v.Pkg().Path() != "strings" && v.Pkg().Path() != "sync" {
			fmt.Fprintf(&b, "\tx.%s += 2\n\tfmt.Println(%q, x.%s)\n", f, label+"."+f, f)
			if rnd.Intn(4) == 0 {
				fmt.Fprintf(&b, "\tfunc(p *%s) { *p++ }(&x.%s)\n\tfmt.Println(x.%s)\n", bt.Name(), f, f)
			}
		} else if v.Embedded() {
			fmt.Fprintf(&b, "\t_ = x.%s\n", f)
		}
	}
	skip := map[string]bool{"Cap": true, "Available": true, "GoString": true, "Zone": true, "Reset": true, "ReadByte": true, "ReadRune": true, "Done": true}
	for _, m := range sorted(methods) {
		if skip[m] {
			continue
		}
		o, _, ind := types.LookupFieldOrMethod(t, true, at, m)
		f, ok := o.(*types.Func)
		if !ok || !(f.Exported() || f.Pkg() == at) || ind && types.IsInterface(t) {
			continue
		}
		sig := f.Type().(*types.Signature)
		args, known := "", false
		for _, q := range pool {
			if q.name == m && fmt.Sprint(sig.Params().Len()) == fmt.Sprint(strings.Count(q.sig[:strings.Index(q.sig, ")")], ",")+min(1, len(strings.Trim(q.sig[:strings.Index(q.sig, ")")], "(")))) {
				args, known = q.args, true
				if m == "Write" && f.Pkg() != nil && strings.HasPrefix(f.Pkg().Path(), "net") {
					known = false
				}
			}
		}
		if !known && sig.Params().Len() > 0 {
			continue
		}
		good := true
		for r := range sig.Results().Variables() {
			good = good && (printable(r.Type()) || r.Type().String() == "any")
		}
		if !good {
			continue
		}
		call := func(c string) {
			if sig.Results().Len() == 0 {
				fmt.Fprintf(&b, "\t%s\n\tfmt.Println(%q)\n", c, label+"."+m)
			} else {
				fmt.Fprintf(&b, "\tfmt.Print(%q, \" \")\n\tfmt.Println(%s)\n", label+"."+m, c)
			}
		}
		if m == "Lock" || m == "RLock" {
			fmt.Fprintf(&b, "\tx.%s()\n\tx.%s()\n", m, strings.Replace(m, "Lock", "Unlock", 1))
			continue
		}
		if m == "Unlock" || m == "RUnlock" {
			continue
		}
		call("x." + m + "(" + args + ")")
		if rnd.Intn(4) == 0 && os.Getenv("MV") != "" {
			fmt.Fprintf(&b, "\tf%s := x.%s\n", m, m)
			call("f" + m + "(" + args + ")")
		}
	}
	if mode == "call" {
		b.WriteString("}")
		return b.String()
	}
	for i, in := range ifaces {
		fmt.Fprintf(&b, "\t_, ok%d := any(x).(%s)\n\t_, op%d := any(&x).(%s)\n\tfmt.Println(%q, ok%d, op%d)\n", i, in[0], i, in[0], label+" is "+in[0], i, i)
		tv, err := types.Eval(fset, at, token.NoPos, fmt.Sprintf("probe%d", i))
		if err != nil {
			continue
		}
		it, ok := tv.Type.Underlying().(*types.Interface)
		if !ok {
			continue
		}
		src := ""
		if types.Implements(t, it) {
			src = "x"
		} else if types.Implements(types.NewPointer(t), it) && !types.IsInterface(t) {
			src = "&x"
		}
		if src == "" {
			continue
		}
		fmt.Fprintf(&b, "\tvar i%d %s = %s\n\t_ = i%d\n", i, in[0], src, i)
		for m := range it.Methods() {
			for _, q := range pool {
				if q.name == m.Name() && (m.Exported() || m.Pkg() == at) && !(q.name == "Write" || q.name == "Read") {
					if strings.HasSuffix(q.sig, ")") && q.name == "Each" {
						fmt.Fprintf(&b, "\ti%d.%s(%s)\n\tfmt.Println()\n", i, q.name, q.args)
					} else {
						fmt.Fprintf(&b, "\tfmt.Println(i%d.%s(%s))\n", i, q.name, q.args)
					}
				}
			}
		}
	}
	b.WriteString("}")
	return b.String()
}

func main() {
	seed, _ := strconv.ParseInt(os.Args[1], 10, 64)
	n, _ := strconv.Atoi(os.Args[2])
	dir, mod := os.Args[3], os.Args[4]
	rnd = rand.New(rand.NewSource(seed))
	path := "example.com/" + pick(segs) + "/" + mod
	np, _ := strconv.Atoi(os.Getenv("NP"))
	np = max(np, 2)
	os.RemoveAll(dir)
	taken := map[string]bool{}
	for i := range np {
		sub := pick(segs)
		if i > 0 && rnd.Intn(3) > 0 {
			sub = pkgs[rnd.Intn(len(pkgs))].dir + "/" + sub
		}
		if strings.Count(sub, "/") > 2 || taken[sub] {
			sub = pick(segs) + "/" + fmt.Sprintf("p%d", i)
		}
		taken[sub] = true
		name := sub[strings.LastIndex(sub, "/")+1:]
		p := &pkg{path: path + "/" + sub, name: name, dir: sub, imports: map[string]string{}}
		for j, q := range pkgs {
			local := q.name
			for l := range p.imports {
				if p.imports[l] == local {
					local = ""
				}
			}
			if local == "" || rnd.Intn(3) == 0 || (slices.Contains([]string{"context", "error", "io", "template", "errors", "http", "httptest", "fs", "url", "sort", "time", "bytes", "net", "sync", "strings", "fmt"}, local)) || local == p.name {
				local = fmt.Sprintf("%s%d", q.name, j)
			}
			p.imports[q.path] = local
		}
		pkgs = append(pkgs, p)
		p.decls = []string{"func ptr[T any](v T) *T { return &v }"}
		for k := 0; k < n*3 && len(p.types) < n; k++ {
			p.newType()
		}
		// uses, inside the package
		var fns, calls []string
		for ti, t := range p.types {
			var ifs [][2]string
			for range 4 {
				q := pkgs[rnd.Intn(len(pkgs))]
				if len(q.types) == 0 {
					continue
				}
				if u := pick(q.types); u.iface && (q == p || unicode.IsUpper(rune(u.name[0]))) {
					pre := ""
					if q != p {
						pre = p.imports[q.path] + "."
					}
					ifs = append(ifs, [2]string{pre + u.name})
				}
			}
			for _, s := range []string{"error", "fmt.Stringer", "io.Reader", "io.Closer", "context.Context"} {
				if rnd.Intn(5) == 0 {
					ifs = append(ifs, [2]string{s})
				}
			}
			fn := fmt.Sprintf("use%d", ti)
			expr := t.make + "()"
			if t.generic {
				expr = t.make + "[int]()"
			}
			// a file-scope name such as fmt.Stringer needs a scope with the imports: evaluate through a variable
			var probe strings.Builder
			for i, in := range ifs {
				fmt.Fprintf(&probe, "var probe%d %s\n", i, in[0])
			}
			fmt.Fprintf(&probe, "var probeT = %s\n", expr)
			tv, err := p.check(probe.String())
			if err != nil {
				fmt.Fprintln(os.Stderr, "probe", err)
				continue
			}
			tt := tv.Scope().Lookup("probeT").Type()
			ifv := make([][2]string, 0)
			for _, in := range ifs {
				ifv = append(ifv, in)
			}
			f := p.useWith(tt, expr, p.name+"."+t.name, tv, ifv, fn)
			if _, err := p.check(append(slices.Clone(fns), f)...); err != nil {
				fmt.Fprintln(os.Stderr, "use", t.name, err)
				continue
			}
			fns, calls = append(fns, f), append(calls, "\t"+fn+"()")
		}
		fns = append(fns, "// Check uses each type of the package.\nfunc Check() {\n"+strings.Join(calls, "\n")+"\n}")
		p.decls = append(p.decls, fns...)
		var err error
		if p.checked, err = p.check(); err != nil {
			panic(err)
		}
		os.MkdirAll(filepath.Join(dir, sub), 0o755)
		os.WriteFile(filepath.Join(dir, sub, name+".go"), []byte(p.source()), 0o644)
	}
	m := &pkg{path: path, name: "main", imports: map[string]string{}}
	var calls strings.Builder
	for i, q := range pkgs {
		m.imports[q.path] = fmt.Sprintf("q%d", i)
		fmt.Fprintf(&calls, "\tq%d.Check()\n", i)
	}
	pkgs = append(pkgs, m)
	m.checked = types.NewPackage(path, "main")
	var fns []string
	for i, q := range pkgs[:np] {
		for ti, t := range q.types {
			if t.generic || rnd.Intn(2) == 0 {
				continue
			}
			expr := fmt.Sprintf("q%d.%s()", i, t.make)
			tv, err := m.check("var probeT = " + expr)
			if err != nil {
				panic(err)
			}
			fn := fmt.Sprintf("use%d_%d", i, ti)
			f := m.useWith(tv.Scope().Lookup("probeT").Type(), expr, "main:"+q.name+"."+t.name, tv, nil, fn)
			if _, err := m.check(append(slices.Clone(fns), f)...); err != nil {
								continue
			}
			fns = append(fns, f)
			fmt.Fprintf(&calls, "\t%s()\n", fn)
		}
	}
	// structs in main that embed the packages' types
	m.decls = append(fns, "func main() {\n"+calls.String()+"}")
	if _, err := m.check(); err != nil {
		panic(err)
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(m.source()), 0o644)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+path+"\n\ngo 1.26\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".path"), []byte(path), 0o644)
}

func (p *pkg) useWith(t types.Type, expr, label string, at *types.Package, ifs [][2]string, fn string) string {
	return p.use(t, expr, label, at, ifs, fn)
}
