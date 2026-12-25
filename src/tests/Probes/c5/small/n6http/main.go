package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"
)

type Todo struct {
	ID   int       `json:"id"`
	Text string    `json:"text"`
	Done bool      `json:"done"`
	At   time.Time `json:"at,omitzero"`
}

type Store interface {
	List() []Todo
	Add(Todo) (Todo, error)
	Get(id int) (Todo, bool)
	Update(id int, f func(*Todo)) error
}

type mem struct {
	sync.RWMutex
	next int
	todo map[int]Todo
}

func (m *mem) List() (out []Todo) {
	m.RLock()
	defer m.RUnlock()
	for _, t := range m.todo {
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b Todo) int { return a.ID - b.ID })
	return out
}

var errEmpty = errors.New("empty text")

func (m *mem) Add(t Todo) (Todo, error) {
	if t.Text == "" {
		return Todo{}, errEmpty
	}
	m.Lock()
	defer m.Unlock()
	m.next++
	t.ID = m.next
	m.todo[t.ID] = t
	return t, nil
}

func (m *mem) Get(id int) (Todo, bool) {
	m.RLock()
	defer m.RUnlock()
	t, ok := m.todo[id]
	return t, ok
}

func (m *mem) Update(id int, f func(*Todo)) error {
	m.Lock()
	defer m.Unlock()
	t, ok := m.todo[id]
	if !ok {
		return fmt.Errorf("todo %d: %w", id, os.ErrNotExist)
	}
	f(&t)
	m.todo[id] = t
	return nil
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

type handler func(http.ResponseWriter, *http.Request) error

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		code := http.StatusInternalServerError
		switch {
		case errors.Is(err, errEmpty), errors.As(err, new(*json.SyntaxError)):
			code = http.StatusBadRequest
		case errors.Is(err, os.ErrNotExist):
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
	}
}

func logged(l *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{w, 200}
		defer func() { l.Info("req", "method", r.Method, slog.Group("url", "path", r.URL.Path), "code", sw.code) }()
		next.ServeHTTP(sw, r)
	})
}

func routes(s Store) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /todos", handler(func(w http.ResponseWriter, r *http.Request) error {
		return json.NewEncoder(w).Encode(s.List())
	}))
	mux.Handle("POST /todos", handler(func(w http.ResponseWriter, r *http.Request) error {
		var t Todo
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			return err
		}
		t, err := s.Add(t)
		if err != nil {
			return err
		}
		w.Header().Set("Location", "/todos/"+strconv.Itoa(t.ID))
		w.WriteHeader(http.StatusCreated)
		return json.NewEncoder(w).Encode(t)
	}))
	mux.Handle("PUT /todos/{id}/done", handler(func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			return err
		}
		return s.Update(id, func(t *Todo) { t.Done, t.At = true, time.Unix(0, 0).UTC() })
	}))
	return mux
}

func main() {
	l := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if len(g) == 0 && a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}))
	srv := httptest.NewServer(logged(l, routes(&mem{todo: map[int]Todo{}})))
	defer srv.Close()
	do := func(method, path, body string) {
		req, err := http.NewRequest(method, srv.URL+path, bytes.NewBufferString(body))
		if err != nil {
			panic(err)
		}
		res, err := srv.Client().Do(req)
		if err != nil {
			panic(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		fmt.Printf("%d %q %q %s", res.StatusCode, res.Header.Get("Location"), res.Header.Get("Content-Type"), b)
		if len(b) == 0 {
			fmt.Println()
		}
	}
	do("POST", "/todos", `{"text":"write"}`)
	do("POST", "/todos", `{"text":""}`)
	do("POST", "/todos", `{"text":`)
	do("POST", "/todos", `{text}`)
	do("PUT", "/todos/1/done", "")
	do("PUT", "/todos/9/done", "")
	do("PUT", "/todos/x/done", "")
	do("DELETE", "/todos", "")
	do("GET", "/todos", "")
}
