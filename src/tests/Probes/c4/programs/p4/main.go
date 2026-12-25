package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/template"

	"example.com/p4/a"
)

type T struct{ n int }

func (t T) String() string { out = append(out, a.All(0)...); out = append(out, string(debug.Stack())); return "T" }

type byN []T

func (b byN) Len() int           { return len(b) }
func (b byN) Less(i, j int) bool { out = append(out, a.All(0)...); return b[i].n < b[j].n }
func (b byN) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type S interface{ String() string }
type E struct{ T }

var out []string

func main() {
	fmt.Println(a.File, a.Line)
	for _, l := range a.Files {
		fmt.Println(l)
	}
	fmt.Println(T{1})
	sort.Sort(byN{{2}, {1}})
	slices.SortFunc([]int{2, 1}, func(x, y int) int { out = append(out, a.All(0)...); return x - y })
	var s S = &E{}
	f := s.String
	f()
	g := (*E).String
	g(&E{})
	var once sync.Once
	once.Do(func() { out = append(out, a.All(0)...); out = append(out, string(debug.Stack())) })
	template.Must(template.New("x").Parse("{{.}}")).Execute(os.Stdout, T{3})
	fmt.Println()
	log.SetFlags(log.Llongfile)
	log.SetOutput(os.Stdout)
	log.Println("x")
	func() {
		defer func() { recover(); out = append(out, string(debug.Stack())) }()
		var p *T
		p.n++
	}()
	pc, file, _, _ := runtime.Caller(0)
	ff, _ := runtime.FuncForPC(pc).FileLine(pc)
	out = append(out, file, ff)
	seen := map[string]bool{}
	for _, l := range strings.Split(strings.Join(out, "\n"), "\n") {
		if strings.Contains(l, "/") && !seen[l] {
			seen[l] = true
			if strings.Contains(l, "/ho"+"me/") || strings.Contains(l, "/t"+"mp/") || strings.Contains(l, ".cs") {
				fmt.Println("PATH", l)
			}
		}
	}
}
