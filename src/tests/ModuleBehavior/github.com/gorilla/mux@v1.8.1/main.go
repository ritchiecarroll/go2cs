// The sample program for github.com/gorilla/mux v1.8.1: a route with a pattern, a method that does not fit, and a URL built back.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/books/{id:[0-9]+}", func(w http.ResponseWriter, q *http.Request) {
		fmt.Fprintf(w, "book %s %s", mux.Vars(q)["id"], q.URL.Query().Get("p"))
	}).Methods("GET").Name("book")
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/ping", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "pong") })
	for _, c := range [][2]string{{"GET", "/books/42?p=3"}, {"POST", "/books/42"}, {"GET", "/books/x"}, {"GET", "/api/ping"}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(c[0], c[1], nil))
		fmt.Printf("%s %s %d %q\n", c[0], c[1], w.Code, w.Body.String())
	}
	fmt.Println(r.Get("book").URL("id", "7"))
}
