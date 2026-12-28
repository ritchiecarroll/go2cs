// The sample program for github.com/rs/cors v1.11.1: a preflight that passes, one that does not, and a plain request.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/rs/cors"
)

func main() {
	c := cors.New(cors.Options{AllowedOrigins: []string{"https://*.example.com"}, AllowedMethods: []string{"GET", "PUT"}, AllowCredentials: true})
	h := c.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "served") }))
	for _, q := range [][3]string{{"OPTIONS", "https://a.example.com", "PUT"}, {"OPTIONS", "https://other.org", "PUT"}, {"GET", "https://a.example.com", ""}} {
		r := httptest.NewRequest(q[0], "/", nil)
		r.Header.Set("Origin", q[1])
		if q[2] != "" {
			r.Header.Set("Access-Control-Request-Method", q[2])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		g := w.Header()
		fmt.Printf("%d %q %q %q %q\n", w.Code, g.Get("Access-Control-Allow-Origin"), g.Get("Access-Control-Allow-Methods"), g.Get("Access-Control-Allow-Credentials"), w.Body.String())
	}
}
