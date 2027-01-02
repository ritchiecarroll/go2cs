package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type slow struct{ d time.Duration }

func (s slow) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(s.d):
		io.WriteString(w, "done "+r.URL.Path)
	case <-r.Context().Done():
	}
}

var (
	wg     sync.WaitGroup
	codes  [600]atomic.Int64
	length atomic.Int64
)

func ask(h http.Handler, i int) {
	defer wg.Done()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", fmt.Sprintf("/p%d", i), nil))
	codes[rec.Code].Add(1)
	length.Add(int64(rec.Body.Len()))
}
func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	_, t, _ := strings.Cut(string(b), "Threads:\t")
	t, _, _ = strings.Cut(t, "\n")
	return t
}
func storm(name string, h http.Handler) {
	length.Store(0)
	for i := range codes {
		codes[i].Store(0)
	}
	for i := range 2000 {
		wg.Add(1)
		go ask(h, i)
	}
	time.Sleep(700 * time.Millisecond)
	t := threads()
	wg.Wait()
	fmt.Println(name, "200:", codes[200].Load(), "503:", codes[503].Load(), "bytes", length.Load())
	fmt.Fprintln(os.Stderr, name, t)
}
func main() {
	mux := http.NewServeMux()
	mux.Handle("/", slow{2 * time.Second})
	storm("plain", slow{2 * time.Second})
	storm("mux", mux)
	storm("timeout", http.TimeoutHandler(slow{2 * time.Second}, 30*time.Second, "late"))
	storm("late", http.TimeoutHandler(slow{20 * time.Second}, 2*time.Second, "late"))
	storm("strip", http.StripPrefix("/p", slow{2 * time.Second}))
	storm("maxbytes", http.MaxBytesHandler(http.AllowQuerySemicolons(slow{2 * time.Second}), 100))
}
