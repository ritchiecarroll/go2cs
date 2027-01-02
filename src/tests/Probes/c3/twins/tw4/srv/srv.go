package srv

import (
	"log"
	"runtime"
	"sync"
	"time"
)

type Handler interface{ Serve(n int) int }

// plain only waits.
type plain struct{ d time.Duration }

func (h *plain) Serve(n int) int { time.Sleep(h.d); return n }

// logs writes a log line, which finds its caller, and waits.
type logs struct {
	d time.Duration
	l *log.Logger
}

func (h *logs) Serve(n int) int {
	if n%1000 == 0 {
		h.l.Println("serve", n)
	}
	time.Sleep(h.d)
	return n
}

// value is the same with a value receiver.
type value struct {
	d time.Duration
	l *log.Logger
}

func (h value) Serve(n int) int {
	if n%1000 == 0 {
		h.l.Println("serve", n)
	}
	time.Sleep(h.d)
	return n
}

// wrap calls another handler.
type wrap struct{ h Handler }

func (w *wrap) Serve(n int) int {
	_, file, _, _ := runtime.Caller(0)
	if file == "" {
		return 0
	}
	return w.h.Serve(n) + 1
}

// where is a program's own log helper: it names its caller.
func where(skip int) string {
	pc, _, _, _ := runtime.Caller(skip)
	return runtime.FuncForPC(pc).Name()
}

// traced and tracedValue log with it, and wait.
type traced struct{ d time.Duration }

func (h *traced) Serve(n int) int {
	s := where(1)
	time.Sleep(h.d)
	return n + len(s)
}

type tracedValue struct{ d time.Duration }

func (h tracedValue) Serve(n int) int {
	s := where(1)
	time.Sleep(h.d)
	return n + len(s)
}

// up asks for the caller of its caller.
type up struct {
	d  time.Duration
	mu sync.Mutex
	n  int
}

func (h *up) Serve(n int) int {
	s := where(2)
	h.mu.Lock()
	h.n++
	h.mu.Unlock()
	time.Sleep(h.d)
	return n + len(s)
}

// literal starts a goroutine and waits for it, as http.TimeoutHandler does.
type literal struct {
	d time.Duration
	h Handler
}

func (h *literal) Serve(n int) int {
	c := make(chan int, 1)
	p := make(chan any, 1)
	go func() {
		defer func() {
			if e := recover(); e != nil {
				p <- e
			}
		}()
		c <- h.h.Serve(n)
	}()
	select {
	case e := <-p:
		panic(e)
	case v := <-c:
		return v
	}
}

func All(d time.Duration, l *log.Logger) map[string]Handler {
	return map[string]Handler{"plain": &plain{d}, "logs": &logs{d, l}, "value": value{d, l}, "wrap": &wrap{&plain{d}},
		"traced": &traced{d}, "tracedValue": tracedValue{d}, "up": &up{d: d}, "literal": &literal{d, &plain{d}}, "Traced": &Traced{d}, "pvalue": &value{d, l}, "ptracedValue": &tracedValue{d}, "embed": &embed{&Traced{d}}, "embedval": embedval{tracedValue{d}}}
}

// Traced is exported.
type Traced struct{ D time.Duration }

func (h *Traced) Serve(n int) int {
	s := where(1)
	time.Sleep(h.D)
	return n + len(s)
}

type embed struct{ *Traced }
type embedval struct{ tracedValue }
