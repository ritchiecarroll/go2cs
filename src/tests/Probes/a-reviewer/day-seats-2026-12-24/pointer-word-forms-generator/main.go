// wgen writes one Go program per kind of one-word variable: the variable in a local, a field, a slice element and a
// global, read and written as a word through (*unsafe.Pointer)(unsafe.Pointer(&x)) by five routes and eight operations.
// usage: wgen <outdir>   (writes <outdir>/pw-<kind>/main.go and go.mod)
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type kind struct{ name, typ, pre, id, word, back, isnil string }

var kinds = []kind{
	{"up", "unsafe.Pointer", "a1, a2 := int64(11), int64(22)\n\tv1, v2 := unsafe.Pointer(&a1), unsafe.Pointer(&a2)", "*(*int64)(%s)", "%s", "*(*int64)(%s)", "%s == nil"},
	{"pi", "*int64", "a1, a2 := int64(11), int64(22)\n\tv1, v2 := &a1, &a2", "*%s", "unsafe.Pointer(%s)", "*(*int64)(%s)", "%s == nil"},
	{"ps", "*node", "v1, v2 := &node{n: 11, s: \"a\"}, &node{n: 22, s: \"b\"}", "%s.n", "unsafe.Pointer(%s)", "(*node)(%s).n", "%s == nil"},
	{"mp", "map[string]int64", "v1, v2 := map[string]int64{\"k\": 11}, map[string]int64{\"k\": 22}", "%s[\"k\"]", "*(*unsafe.Pointer)(unsafe.Pointer(&%s))", "(*(*map[string]int64)(unsafe.Pointer(&%s)))[\"k\"]", "%s == nil"},
	{"ch", "chan int64", "v1, v2 := make(chan int64, 11), make(chan int64, 22)", "int64(cap(%s))", "*(*unsafe.Pointer)(unsafe.Pointer(&%s))", "int64(cap(*(*chan int64)(unsafe.Pointer(&%s))))", "%s == nil"},
	{"fn", "func() int64", "v1, v2 := func() int64 { return 11 }, func() int64 { return 22 }", "%s()", "*(*unsafe.Pointer)(unsafe.Pointer(&%s))", "(*(*func() int64)(unsafe.Pointer(&%s)))()", "%s == nil"},
	{"ui", "uintptr", "v1, v2 := uintptr(11), uintptr(22)", "int64(%s)", "unsafe.Pointer(%s)", "int64(uintptr(%s))", "%s == 0"},
}

var places = []struct{ name, decl, ref, nb string }{
	{"local", "x := v1", "x", "\"-\""},
	{"field", "h := &hold{pad: 7, tail: \"t\"}\n\th.x = v1", "h.x", "h.pad, h.tail"},
	{"elem", "xs := []T{v2, v1, v2}", "xs[1]", "len(xs)"},
	{"global", "gx = v1", "gx", "\"-\""},
}

var routes = []string{"inline", "variable", "parameter", "funcvalue", "kept"}

var ops = []string{"load", "deref", "store", "assign", "swap", "casok", "casno", "nil"}

func main() {
	out := os.Args[1]
	one := os.Getenv("WGEN_ONE") != ""
	num := os.Getenv("WGEN_NUM") != "" || one
	if num {
		// WGEN_NUM=1: the pointer goes through a number first, as uintptr in one expression and through noescape; kept in
		// a variable or written in the operation; and two more operations read and write the variable under its own type.
		routes = []string{"number", "noescape", "number-inline", "noescape-inline"}
		ops = append(ops, "tload", "tstore")
	}
	if one {
		// WGEN_ONE=1: as WGEN_NUM, and each unit forces three collections with garbage between after its operation and before
		// it reads the answer; WU=<n> in the environment of the program runs unit n alone, so that a unit that destroys the
		// heap is the one that dies. Two more operations store a plain number, unsafe.Pointer(uintptr(1234)).
		ops = append(ops, "snum", "anum")
	}
	for _, k := range kinds {
		var b strings.Builder
		f := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
		f("// One-word variables of type %s read and written as a word. Written by wgen.\npackage main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"runtime\"\n\t\"strconv\"\n\t\"sync/atomic\"\n\t\"unsafe\"\n)\n\n", k.typ)
		f("type node struct {\n\tn int64\n\ts string\n}\n\ntype T = %s\n\ntype hold struct {\n\tpad  int64\n\tx    T\n\ttail string\n}\n\nvar gx T\n\n", k.typ)
		f("//go:nosplit\nfunc noescape(p unsafe.Pointer) unsafe.Pointer {\n\tx := uintptr(p)\n\treturn unsafe.Pointer(x ^ 0)\n}\n\nfunc pLoad(q *unsafe.Pointer) unsafe.Pointer { return atomic.LoadPointer(q) }\nfunc pDeref(q *unsafe.Pointer) unsafe.Pointer { return *q }\nfunc pStore(q *unsafe.Pointer, w unsafe.Pointer) { atomic.StorePointer(q, w) }\nfunc pAssign(q *unsafe.Pointer, w unsafe.Pointer) { *q = w }\nfunc pSwap(q *unsafe.Pointer, w unsafe.Pointer) unsafe.Pointer { return atomic.SwapPointer(q, w) }\nfunc pCas(q *unsafe.Pointer, o, w unsafe.Pointer) bool { return atomic.CompareAndSwapPointer(q, o, w) }\n\n")
		f("func show(n int, label string, f func() string) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tfmt.Printf(\"%%04d %%s: PANIC %%v\\n\", n, label, r)\n\t\t}\n\t}()\n\tfmt.Printf(\"%%04d %%s: %%s\\n\", n, label, f())\n}\n\n")
		f("var only, _ = strconv.Atoi(os.Getenv(\"WU\"))\n\nfunc churn() {\n\tfor i := 0; i < 3; i++ {\n\t\tjunk := make([][]byte, 0, 3000)\n\t\tfor j := 0; j < 3000; j++ {\n\t\t\tjunk = append(junk, make([]byte, 64+j%%512))\n\t\t}\n\t\truntime.GC()\n\t\truntime.KeepAlive(junk)\n\t}\n}\n\n")
		n := 0
		var calls []string
		for _, p := range places {
			for _, r := range routes {
				for _, op := range ops {
					n++
					// WGEN_DROP="route:op,route:op" leaves those units out (a tool that cannot compile them), into WGEN_PREFIX.
					if strings.Contains(","+os.Getenv("WGEN_DROP")+",", ","+r+":"+op+",") {
						continue
					}
					// WGEN_SKIP=1 leaves out the atomic writes written in one expression, which the converter refuses by name
					// (GO2CS2027) for a map, a channel, a func and a uintptr, so that the other units of those kinds can run.
					if one && strings.HasSuffix(r, "inline") && (k.name == "mp" || k.name == "ch" || k.name == "fn" || k.name == "ui") && (op == "store" || op == "swap" || op == "casok" || op == "casno" || op == "nil" || op == "snum") {
						continue
					}
					if os.Getenv("WGEN_SKIP") != "" && r == "inline" && (op == "store" || op == "swap" || op == "casok" || op == "casno" || op == "nil") {
						continue
					}
					P := "unsafe.Pointer(&" + p.ref + ")"
					if strings.HasPrefix(r, "number") {
						P = "unsafe.Pointer(uintptr(unsafe.Pointer(&" + p.ref + ")))"
					} else if strings.HasPrefix(r, "noescape") {
						P = "noescape(unsafe.Pointer(&" + p.ref + "))"
					}
					conv := "(*unsafe.Pointer)(" + P + ")"
					q, prefix := conv, ""
					switch r {
					case "number", "noescape":
						prefix, q = "q := "+conv+"\n\t", "q"
					case "variable":
						prefix, q = "q := "+conv+"\n\t", "q"
					case "kept":
						prefix, q = "p := unsafe.Pointer(&"+p.ref+")\n\tq := (*unsafe.Pointer)(p)\n\t", "q"
					}
					L, D, St, As, Sw, Cs := "atomic.LoadPointer(%s)", "*%s", "atomic.StorePointer(%s, %s)", "*%s = %s", "atomic.SwapPointer(%s, %s)", "atomic.CompareAndSwapPointer(%s, %s, %s)"
					switch r {
					case "parameter":
						L, D, St, As, Sw, Cs = "pLoad(%s)", "pDeref(%s)", "pStore(%s, %s)", "pAssign(%s, %s)", "pSwap(%s, %s)", "pCas(%s, %s, %s)"
					case "funcvalue":
						prefix += "fl, fd, fs, fa, fw, fc := atomic.LoadPointer, func(q *unsafe.Pointer) unsafe.Pointer { return *q }, atomic.StorePointer, func(q *unsafe.Pointer, w unsafe.Pointer) { *q = w }, atomic.SwapPointer, atomic.CompareAndSwapPointer\n\t_, _, _, _, _, _ = fl, fd, fs, fa, fw, fc\n\t"
						L, D, St, As, Sw, Cs = "fl(%s)", "fd(%s)", "fs(%s, %s)", "fa(%s, %s)", "fw(%s, %s)", "fc(%s, %s, %s)"
					}
					w1, w2 := fmt.Sprintf(k.word, "v1"), fmt.Sprintf(k.word, "v2")
					id := fmt.Sprintf(k.id, p.ref)
					body := ""
					switch op {
					case "load":
						body = "w := " + fmt.Sprintf(L, q) + "\n\treturn fmt.Sprint(" + fmt.Sprintf(k.back, "w") + ")"
					case "deref":
						body = "w := " + fmt.Sprintf(D, q) + "\n\treturn fmt.Sprint(" + fmt.Sprintf(k.back, "w") + ")"
					case "store":
						body = fmt.Sprintf(St, q, w2) + "\n\treturn fmt.Sprint(" + id + ")"
					case "assign":
						body = fmt.Sprintf(As, q, w2) + "\n\treturn fmt.Sprint(" + id + ")"
					case "swap":
						body = "w := " + fmt.Sprintf(Sw, q, w2) + "\n\treturn fmt.Sprint(" + id + ", \" \", " + fmt.Sprintf(k.back, "w") + ")"
					case "casok":
						body = "ok := " + fmt.Sprintf(Cs, q, w1, w2) + "\n\treturn fmt.Sprint(ok, \" \", " + id + ")"
					case "casno":
						body = "ok := " + fmt.Sprintf(Cs, q, w2, w2) + "\n\treturn fmt.Sprint(ok, \" \", " + id + ")"
					case "nil":
						body = fmt.Sprintf(St, q, "nil") + "\n\treturn fmt.Sprint(" + fmt.Sprintf(k.isnil, p.ref) + ")"
					case "snum":
						body = fmt.Sprintf(St, q, "unsafe.Pointer(uintptr(1234))") + "\n\treturn fmt.Sprint(\"stored \", " + p.nb + ")"
					case "anum":
						body = fmt.Sprintf(As, q, "unsafe.Pointer(uintptr(1234))") + "\n\treturn fmt.Sprint(\"stored \", " + p.nb + ")"
					case "tload":
						if r == "number" || r == "noescape" {
							prefix, P = "p := "+P+"\n\t", "p"
						}
						body = "w := *(*T)(" + P + ")\n\treturn fmt.Sprint(" + fmt.Sprintf(k.id, "w") + ")"
					case "tstore":
						if r == "number" || r == "noescape" {
							prefix, P = "p := "+P+"\n\t", "p"
						}
						body = "*(*T)(" + P + ") = v2\n\treturn fmt.Sprint(" + id + ")"
					}
					if one {
						if op == "nil" {
							body = body[:len(body)-1] + ", \" \", " + p.nb + ")"
						}
						body = strings.Replace(body, "\n\treturn", "\n\tchurn()\n\treturn", 1)
					}
					f("func u%04d() string {\n\t%s\n\t_, _ = v1, v2\n\t%s\n\t%s%s\n}\n\n", n, k.pre, p.decl, prefix, body)
					calls = append(calls, fmt.Sprintf("\tif only == 0 || only == %d {\n\t\tshow(%d, \"%s %s %s %s\", u%04d)\n\t}\n", n, n, k.name, p.name, r, op, n))
				}
			}
		}
		f("func main() {\n%s\tif only != 0 {\n\t\tchurn()\n\t\tfmt.Printf(\"%%04d alive\\n\", only)\n\t}\n}\n", strings.Join(calls, ""))
		prefix := "pw-"
		if os.Getenv("WGEN_SKIP") != "" {
			prefix = "pv-"
		}
		if num {
			prefix = "pn-"
		}
		if one {
			prefix = "pu-"
		}
		if p := os.Getenv("WGEN_PREFIX"); p != "" {
			prefix = p
		}
		dir := filepath.Join(out, prefix+k.name)
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "main.go"), []byte(b.String()), 0o644)
		os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module pw"+k.name+"\n\ngo 1.26\n"), 0o644)
	}
}
