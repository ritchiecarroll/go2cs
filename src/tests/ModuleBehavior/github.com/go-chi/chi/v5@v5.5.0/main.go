package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type key struct{}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.StripSlashes)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			next.ServeHTTP(w, q.WithContext(context.WithValue(q.Context(), key{}, "ctx")))
		})
	})
	r.Get("/", func(w http.ResponseWriter, q *http.Request) { fmt.Fprint(w, "root ", q.Context().Value(key{})) })
	r.Route("/books", func(r chi.Router) {
		r.With(middleware.SetHeader("X-Kind", "book")).Get("/{id:[0-9]+}", func(w http.ResponseWriter, q *http.Request) {
			fmt.Fprint(w, chi.URLParam(q, "id"), " ", chi.RouteContext(q.Context()).RoutePattern())
		})
		r.Delete("/{id}", func(w http.ResponseWriter, q *http.Request) { w.WriteHeader(http.StatusNoContent) })
		r.Mount("/sub", http.StripPrefix("/books/sub", http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) { fmt.Fprint(w, "sub ", q.URL.Path) })))
	})
	r.Get("/files/*", func(w http.ResponseWriter, q *http.Request) { fmt.Fprint(w, chi.URLParam(q, "*")) })
	r.NotFound(func(w http.ResponseWriter, q *http.Request) { http.Error(w, "nothing here", 404) })
	for _, s := range []string{"GET /", "GET /books/12", "GET /books/12/", "GET /books/ab", "DELETE /books/3", "POST /books/3", "GET /books/sub/x", "GET /files/a/b.txt", "GET /none"} {
		m, p, _ := strings.Cut(s, " ")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(m, p, nil))
		fmt.Println(s, w.Code, strings.TrimSpace(w.Body.String()), w.Header().Get("X-Kind"), w.Header().Get("Allow"))
	}
	var routes []string
	chi.Walk(r, func(method, route string, h http.Handler, mw ...func(http.Handler) http.Handler) error {
		routes = append(routes, fmt.Sprint(method, " ", route, " ", len(mw)))
		return nil
	})
	sort.Strings(routes)
	fmt.Println(strings.Join(routes, "\n"))
	fmt.Println(r.Match(chi.NewRouteContext(), "GET", "/books/7"))
}
