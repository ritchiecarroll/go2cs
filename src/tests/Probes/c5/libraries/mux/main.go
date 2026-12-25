package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "home") })
	r.HandleFunc("/products/{key}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "key ", mux.Vars(r)["key"]) }).Name("product")
	r.HandleFunc("/articles/{category}/{id:[0-9]+}", func(w http.ResponseWriter, r *http.Request) {
		v := mux.Vars(r)
		fmt.Fprintf(w, "Category: %v %v %s", v["category"], v["id"], mux.CurrentRoute(r).GetName())
	}).Methods("GET", "HEAD").Name("article")
	s := r.PathPrefix("/api").Subrouter()
	s.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Api", "1")
			next.ServeHTTP(w, r)
		})
	})
	s.HandleFunc("/q", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "filter ", mux.Vars(r)["f"]) }).Queries("filter", "{f}")
	s.HandleFunc("/h", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "header") }).Headers("X-Requested-With", "XMLHttpRequest")
	s.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "matched") }).MatcherFunc(func(r *http.Request, rm *mux.RouteMatch) bool { return r.ContentLength == 3 })
	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404); fmt.Fprint(w, "nothing here") })
	server := httptest.NewServer(r)
	defer server.Close()
	for _, c := range []string{"GET /", "GET /products/abc", "GET /articles/tech/42", "POST /articles/tech/42", "GET /articles/tech/x", "GET /api/q?filter=ab", "GET /api/q", "GET /api/h", "POST /api/m", "GET /products/a%2Fb"} {
		method, path, _ := strings.Cut(c, " ")
		body := ""
		if path == "/api/m" {
			body = "abc"
		}
		req, _ := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if path == "/api/h" {
			req.Header.Set("X-Requested-With", "XMLHttpRequest")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(err)
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("%s -> %d %q %q\n", c, resp.StatusCode, b, resp.Header.Get("X-Api"))
	}
	u, err := r.Get("article").URL("category", "tech", "id", "42")
	fmt.Println(u, err)
	_, err = r.Get("article").URL("category", "tech", "id", "x")
	fmt.Println(err)
	err = r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		t, _ := route.GetPathTemplate()
		re, _ := route.GetPathRegexp()
		m, merr := route.GetMethods()
		q, _ := route.GetQueriesTemplates()
		fmt.Println(t, re, m, merr, q, len(ancestors))
		return nil
	})
	fmt.Println(err)
}
