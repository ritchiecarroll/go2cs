package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime/debug"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func printed(s string) {
	for _, l := range strings.Split(string(debug.Stack()), "\n") {
		if strings.HasPrefix(l, "panic") || strings.HasPrefix(l, "main.") || strings.Contains(l, "chi") && !strings.HasPrefix(l, "\t") {
			s += " " + l[strings.LastIndex(l, "/")+1:]
		}
	}
	fmt.Println(s)
}

func own(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				printed("own")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func again(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				printed("again")
				panic(v)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	fail := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("x") })
	req := httptest.NewRequest("GET", "/x", nil)
	fmt.Println("1")
	own(fail).ServeHTTP(httptest.NewRecorder(), req)
	fmt.Println("2")
	own(again(fail)).ServeHTTP(httptest.NewRecorder(), req)
	fmt.Println("3")
	m := chi.NewRouter()
	m.Get("/x", fail)
	own(m).ServeHTTP(httptest.NewRecorder(), req)
	fmt.Println("4")
	m = chi.NewRouter()
	m.Use(again)
	m.Get("/x", fail)
	own(m).ServeHTTP(httptest.NewRecorder(), req)
	fmt.Println("5")
	os.Stderr = os.Stdout
	middleware.Recoverer(fail).ServeHTTP(httptest.NewRecorder(), req)
	fmt.Println("6")
	middleware.Recoverer(again(fail)).ServeHTTP(httptest.NewRecorder(), req)
}
