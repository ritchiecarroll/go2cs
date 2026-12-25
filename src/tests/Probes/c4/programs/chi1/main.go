package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type store struct{ m map[string]int }

func (s *store) put(k string) { s.m[k] = 1 }

func main() {
	if len(os.Args) == 1 {
		// chi writes its stack to standard error: this program runs itself and prints the lines that hold no path.
		c := exec.Command(os.Args[0], "child")
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		fmt.Println(c.Run())
		fmt.Print(out.String())
		ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
		for _, l := range strings.Split(ansi.ReplaceAllString(errs.String(), ""), "\n") {
			if strings.Contains(l, "panic") || strings.Contains(l, "main.") {
				if i := strings.LastIndex(l, "("); i >= 0 && !strings.Contains(l, "panic:") {
					l = l[:i]
				}
				fmt.Println("  chi", strings.Join(strings.Fields(l), " "))
			}
		}
		return
	}
	middleware.IsTTY = false
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					pcs := make([]uintptr, 32)
					fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
					for {
						f, more := fr.Next()
						if strings.HasPrefix(f.Function, "main.") {
							fmt.Printf("  first own frame %s:%d\n", f.Function, f.Line)
							break
						}
						if !more {
							break
						}
					}
					_, file, line, _ := runtime.Caller(3)
					fmt.Println("  caller 3", file[strings.LastIndex(file, "/")+1:], line)
					for _, l := range strings.Split(string(debug.Stack()), "\n") {
						if strings.HasPrefix(l, "panic(") || strings.HasPrefix(l, "main.") {
							fmt.Println("  stack", l[:strings.LastIndex(l, "(")])
						}
					}
					fmt.Println("  value", v)
					panic(v)
				}
			}()
			next.ServeHTTP(w, q)
		})
	})
	r.Get("/index", func(w http.ResponseWriter, q *http.Request) { a := []int{1}; fmt.Fprint(w, a[len(q.URL.Path)]) })
	r.Get("/map", func(w http.ResponseWriter, q *http.Request) { (&store{}).put("a") })
	r.Get("/nil", func(w http.ResponseWriter, q *http.Request) { var s *store; s.put("a") })
	r.Get("/assert", func(w http.ResponseWriter, q *http.Request) { var x any = q; _ = x.(string) })
	r.Get("/panic", func(w http.ResponseWriter, q *http.Request) { panic("own") })
	h := middleware.Recoverer(r)
	for _, p := range []string{"/index", "/map", "/nil", "/assert", "/panic"} {
		w := httptest.NewRecorder()
		fmt.Println(p)
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		fmt.Println("  code", w.Code)
	}
}
