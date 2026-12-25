package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Article struct{ ID, Title string }

var articles = map[string]*Article{"1": {"1", "Hi"}, "2": {"2", "sup"}}

type ctxKey string

func ArticleCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		article, ok := articles[chi.URLParam(r, "articleID")]
		if !ok {
			http.Error(w, http.StatusText(404), 404)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey("article"), article)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getArticle(w http.ResponseWriter, r *http.Request) {
	article, ok := r.Context().Value(ctxKey("article")).(*Article)
	if !ok {
		http.Error(w, http.StatusText(422), 422)
		return
	}
	w.Write([]byte(fmt.Sprintf("title:%s", article.Title)))
}

func adminRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Admin") == "" {
				http.Error(w, http.StatusText(403), 403)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("admin")) })
	r.Get("/accounts/{id:[0-9]+}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "account ", chi.URLParam(r, "id")) })
	return r
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.Compress(5))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) })
	r.Get("/panic", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler.Error() + "!") })
	r.Route("/articles", func(r chi.Router) {
		r.Get("/{month}-{day}-{year}", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, chi.URLParam(r, "year"), "/", chi.URLParam(r, "month"), "/", chi.URLParam(r, "day"))
		})
		r.Route("/{articleID}", func(r chi.Router) {
			r.Use(ArticleCtx)
			r.Get("/", getArticle)
			r.With(middleware.AllowContentType("application/json")).Put("/", getArticle)
		})
	})
	r.Mount("/admin", adminRouter())
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404); w.Write([]byte("route does not exist")) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(405); w.Write([]byte("method is not valid")) })

	server := httptest.NewServer(r)
	defer server.Close()
	for _, c := range []string{"GET /", "GET /articles/01-16-2017", "GET /articles/1", "GET /articles/9", "PUT /articles/2", "POST /", "GET /nope", "GET /admin", "GET /admin/accounts/12", "GET /admin/accounts/x", "GET /panic"} {
		method, path, _ := strings.Cut(c, " ")
		req, _ := http.NewRequest(method, server.URL+path, strings.NewReader("{}"))
		if strings.Contains(path, "accounts") {
			req.Header.Set("X-Admin", "1")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(c, err)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("%s -> %d %q\n", c, resp.StatusCode, body)
	}
	var routes []string
	chi.Walk(r, func(method, route string, h http.Handler, m ...func(http.Handler) http.Handler) error {
		routes = append(routes, fmt.Sprint(method, " ", route, " ", len(m)))
		return nil
	})
	slices.Sort(routes)
	fmt.Println(strings.Join(routes, "\n"))
}
