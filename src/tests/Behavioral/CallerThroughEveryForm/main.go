// Each way to reach a method that asks for its caller with a constant depth, through a small function that goes on after the
// call: by reference, by box and by value, through interfaces made here and in the package, promoted, generic, a func type, a method
// expression, deferred, and log and slog. Once, and 400 times, when .NET has optimized the program. Go names one line for each.
package main

import (
	"fmt"
	"log"
	"log/slog"
	"sort"
	"strings"

	"go2cs/CallerThroughEveryForm/lib"
)

func sink(s lib.Sink) int         { n := s.Info("a"); return n + 1 }
func tail(s lib.Sink) int         { return s.Info("a") }
func multi(s lib.Multi) int       { n := s.Infof("a", 1); return n + 1 }
func deep(s lib.Deep) int         { n := s.Outer("a"); return n + 1 }
func ref(r *lib.Ref) int          { n := r.Info("a"); return n + 1 }
func refv(r lib.Ref) int          { n := r.Info("a"); return n + 1 }
func refd(r *lib.Ref) int         { n := r.Outer("a"); return n + 1 }
func box(b *lib.Box) int          { n := b.Info("a"); return n + 1 }
func boxd(b *lib.Box) int         { n := b.Outer("a"); return n + 1 }
func val(v lib.Val) int           { n := v.Info("a"); return n + 1 }
func valp(v *lib.Val) int         { n := v.Info("a"); return n + 1 }
func vald(v *lib.Val) int         { n := v.Outer("a"); return n + 1 }
func gen(g *lib.Gen[string]) int  { n := g.Info("a"); return n + 1 }
func emb(e *lib.Emb) int          { n := e.Info("a"); return n + 1 }
func embp(e lib.EmbP) int         { n := e.Info("a"); return n + 1 }
func embi(e lib.EmbI) int         { n := e.Info("a"); return n + 1 }
func fn(f lib.Fn) int             { n := f.Info("a"); return n + 1 }
func str(s lib.Str) int           { n := s.Info("a"); return n + 1 }
func assertS(v any) int           { n := v.(lib.Sink).Info("a"); return n + 1 }
func anon(v any) int              { n := v.(interface{ Info(string) int }).Info("a"); return n + 1 }
func expr(r *lib.Ref) int         { n := (*lib.Ref).Info(r, "a"); return n + 1 }
func deferred(r *lib.Ref) (n int) { defer r.Info("a"); return 1 }

func stdlog(l *log.Logger) int   { l.Println("x"); return 1 }
func stdslog(l *slog.Logger) int { l.Info("x"); return 1 }

func run(name string, k int, f func() int) {
	lib.Shape = name
	for i := 0; i < k; i++ {
		f()
	}
}

func lines(b *strings.Builder, cut func(string) string) string {
	m := map[string]int{}
	for _, l := range strings.Split(strings.TrimSpace(b.String()), "\n") {
		m[cut(l)]++
	}
	return fmt.Sprint(m)
}

func all(k int) {
	r, b, v, g, e := &lib.Ref{}, &lib.Box{}, lib.Val{}, &lib.Gen[string]{}, &lib.Emb{}
	eb, ei := lib.EmbP{&lib.Box{}}, lib.EmbI{&lib.Ref{}}
	f, s := lib.Fn(func(s string) int { return 1 }), lib.Str("y")
	run("ref", k, func() int { return ref(r) })
	run("refv", k, func() int { return refv(*r) })
	run("ref deep", k, func() int { return refd(r) })
	run("box", k, func() int { return box(b) })
	run("box deep", k, func() int { return boxd(b) })
	run("val", k, func() int { return val(v) })
	run("valp", k, func() int { return valp(&v) })
	run("val deep", k, func() int { return vald(&v) })
	run("gen", k, func() int { return gen(g) })
	run("emb", k, func() int { return emb(e) })
	run("embp", k, func() int { return embp(eb) })
	run("embi", k, func() int { return embi(ei) })
	run("fn", k, func() int { return fn(f) })
	run("str", k, func() int { return str(s) })
	run("expr", k, func() int { return expr(r) })
	run("deferred", k, func() int { return deferred(r) })
	for i, x := range append(lib.Hidden(), r, b, v, &v, f, s, g, e, eb, ei, &ei) {
		run(fmt.Sprintf("sink %02d %T", i, x), k, func() int { return sink(x) })
		run(fmt.Sprintf("tail %02d %T", i, x), k, func() int { return tail(x) })
		run(fmt.Sprintf("assert %02d %T", i, x), k, func() int { return assertS(x) })
		run(fmt.Sprintf("anon %02d %T", i, x), k, func() int { return anon(x) })
		run(fmt.Sprintf("own sink %02d %T", i, x), k, func() int { return lib.OwnSink(x) })
	}
	for i, x := range append(lib.HiddenMulti(), r, b, v, &v) {
		run(fmt.Sprintf("multi %02d %T", i, x), k, func() int { return multi(x) })
		run(fmt.Sprintf("own multi %02d %T", i, x), k, func() int { return lib.OwnMulti(x) })
	}
	for i, x := range append(lib.HiddenDeep(), r, b, v, &v) {
		run(fmt.Sprintf("deep %02d %T", i, x), k, func() int { return deep(x) })
		run(fmt.Sprintf("own deep %02d %T", i, x), k, func() int { return lib.OwnDeep(x) })
	}
	run("own ref", k, func() int { return lib.OwnRef(r) })
	run("own box", k, func() int { return lib.OwnBox(b) })
	run("own val", k, func() int { return lib.OwnVal(v) })
	run("own valp", k, func() int { return lib.OwnValP(&v) })
	run("own gen", k, func() int { return lib.OwnGen(&lib.Gen[int]{}) })
}

func main() {
	all(1)
	var names []string
	for n := range lib.Seen {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Println("once", n, lib.Seen[n])
	}
	clear(lib.Seen)
	all(400)
	for _, n := range names {
		fmt.Println("many", n, lib.Seen[n])
	}
	var lb, sb strings.Builder
	l, sl := log.New(&lb, "", log.Lshortfile), slog.New(slog.NewTextHandler(&sb, &slog.HandlerOptions{AddSource: true}))
	for i := 0; i < 400; i++ {
		stdlog(l)
		stdslog(sl)
	}
	fmt.Println("log", lines(&lb, func(s string) string { return s }))
	fmt.Println("slog", lines(&sb, func(s string) string { i := strings.Index(s, "main.go"); return s[i:] }))
}
