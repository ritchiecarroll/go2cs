package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Note struct {
	ID   int       `json:"id"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
	Tags []string  `json:"tags,omitempty"`
}
type API struct {
	mu    sync.RWMutex
	notes map[int]Note
	next  int
	now   func() time.Time
	*log.Logger
}
type apiError struct {
	Code int    `json:"-"`
	Msg  string `json:"error"`
}

func (e apiError) Error() string { return strconv.Itoa(e.Code) + " " + e.Msg }

type handler func(w http.ResponseWriter, r *http.Request) error

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}
	var ae apiError
	if !errors.As(err, &ae) {
		ae = apiError{500, err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(ae.Code)
	json.NewEncoder(w).Encode(ae)
}
func (a *API) list(w http.ResponseWriter, r *http.Request) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	q := r.URL.Query().Get("q")
	out := []Note{}
	for i := 1; i <= a.next; i++ {
		if n, ok := a.notes[i]; ok && strings.Contains(n.Text, q) {
			out = append(out, n)
		}
	}
	return json.NewEncoder(w).Encode(map[string]any{"notes": out, "count": len(out)})
}
func (a *API) create(w http.ResponseWriter, r *http.Request) error {
	var n Note
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&n); err != nil {
		return apiError{http.StatusBadRequest, "bad json: " + err.Error()}
	}
	if n.Text == "" {
		return apiError{Code: 422, Msg: "text required"}
	}
	a.mu.Lock()
	a.next++
	n.ID, n.At = a.next, a.now()
	a.notes[n.ID] = n
	a.mu.Unlock()
	a.Printf("created %d", n.ID)
	w.Header().Set("Location", fmt.Sprintf("/notes/%d", n.ID))
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(n)
}
func (a *API) get(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return fmt.Errorf("id: %w", err)
	}
	a.mu.RLock()
	n, ok := a.notes[id]
	a.mu.RUnlock()
	if !ok {
		return apiError{404, http.StatusText(404)}
	}
	return json.NewEncoder(w).Encode(n)
}

type ctxKey struct{}

func middleware(l *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if e := recover(); e != nil {
				l.Println("panic:", e)
				http.Error(w, "oops", 500)
			}
		}()
		ctx := context.WithValue(r.Context(), ctxKey{}, r.Header.Get("X-User"))
		l.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func main() {
	var sb strings.Builder
	l := log.New(&sb, "[api] ", log.Lmsgprefix)
	api := &API{notes: map[int]Note{}, now: func() time.Time { return time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC) }, Logger: l}
	mux := http.NewServeMux()
	mux.Handle("GET /notes", handler(api.list))
	mux.Handle("POST /notes", handler(api.create))
	mux.Handle("GET /notes/{id}", handler(api.get))
	mux.HandleFunc("/panic", func(http.ResponseWriter, *http.Request) { var m map[string]int; m["a"]++ })
	mux.HandleFunc("/who", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "hi %v", r.Context().Value(ctxKey{})) })
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	})
	srv := httptest.NewServer(middleware(l, mux))
	defer srv.Close()
	do := func(method, path, body string) {
		req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if err != nil {
			fmt.Println(err)
			return
		}
		req.Header.Set("X-User", "ann")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println("err", err)
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		fmt.Println(method, path, resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Location"), strings.TrimSpace(string(b)))
	}
	do("POST", "/notes", `{"text":"milk <b>","tags":["a"]}`)
	do("POST", "/notes", `{"text":"eggs"}`)
	do("POST", "/notes", `{"text":""}`)
	do("POST", "/notes", `{"text":5}`)
	do("GET", "/notes", "")
	do("GET", "/notes?"+url.Values{"q": {"egg"}}.Encode(), "")
	do("GET", "/notes/2", "")
	do("GET", "/notes/9", "")
	do("GET", "/notes/x", "")
	do("DELETE", "/notes", "")
	do("GET", "/nope", "")
	do("GET", "/who", "")
	do("GET", "/panic", "")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/slow", nil)
	_, err := http.DefaultClient.Do(req)
	var ue *url.Error
	fmt.Println(errors.Is(err, context.DeadlineExceeded), errors.As(err, &ue) && ue.Timeout(), ue.Op)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/notes/1", nil))
	fmt.Println(rec.Code, rec.Body.String())
	fmt.Fprint(os.Stdout, sb.String())
	u, err := url.Parse("https://user:pw@example.com:8080/a%20b/c?x=1&y=2&x=3#frag")
	fmt.Println(u.Host, u.Port(), u.Path, u.Query()["x"], u.Fragment, u.User.Username(), err, url.QueryEscape("a b&c=d/é"))
}
