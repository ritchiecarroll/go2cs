package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"tw4/srv"
)

var (
	wg  sync.WaitGroup
	sum atomic.Int64
)

func serve(h srv.Handler, n int) {
	defer wg.Done()
	sum.Add(int64(h.Serve(n)))
}
func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	_, t, _ := strings.Cut(string(b), "Threads:\t")
	t, _, _ = strings.Cut(t, "\n")
	return t
}
func storm(name string, h srv.Handler) {
	sum.Store(0)
	for i := range 2000 {
		wg.Add(1)
		go serve(h, i)
	}
	time.Sleep(200 * time.Millisecond)
	t := threads()
	wg.Wait()
	fmt.Println(name, sum.Load())
	fmt.Fprintln(os.Stderr, name, t)
}
func main() {
	d := 600 * time.Millisecond
	l := log.New(io.Discard, "", log.Lshortfile)
	all := srv.All(d, l)
	for _, name := range []string{"plain", "logs", "value", "wrap", "traced", "tracedValue", "up", "literal", "Traced", "pvalue", "ptracedValue", "embed", "embedval"} {
		storm(name, all[name])
	}
	storm("direct", &srv.Traced{D: d})
}
