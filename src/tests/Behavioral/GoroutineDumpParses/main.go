// A dump of all goroutines is read by programs, as go.uber.org/goleak reads it to find the goroutines a test left running. go2cs
// cannot walk another goroutine's stack, and wrote one sentence in brackets there, on which that parser stopped. The dump has
// Go's form: under each header a function over its position, the function that the goroutine started in among them.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type worker struct{ stop chan struct{} }

func (w *worker) loop()     { <-w.stop }
func (w worker) byValue()   { <-w.stop }
func plain(c chan struct{}) { <-c }

func (w *worker) count(n int)             { <-w.stop }
func two(c chan struct{}, n int)          { <-c }
func generic[T any](c chan struct{}, v T) { <-c }

type valuer interface{ byValue() }
type embeds struct{ *worker }

type block struct {
	state string
	funcs []string
	by    string
}

// parse takes a dump apart as goleak v1.3.0 does (internal/stack, parseStack).
func parse(dump string) (blocks []block, err error) {
	lines := strings.Split(dump, "\n")
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "goroutine ") {
			continue
		}
		parts := strings.SplitN(strings.TrimSuffix(lines[i], ":"), " ", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("header %q", lines[i])
		}
		b := block{state: strings.Trim(parts[2], "[]")}
		for i++; i < len(lines); i++ {
			line := lines[i]
			if strings.HasPrefix(line, "goroutine ") {
				i--
				break
			}
			if line == "" {
				continue
			}
			after, creator := strings.CutPrefix(line, "created by ")
			if creator {
				b.by, _, _ = strings.Cut(after, " in goroutine")
			} else if at := strings.LastIndexByte(line, '('); at >= 0 {
				b.funcs = append(b.funcs, line[:at])
			} else {
				return nil, fmt.Errorf("no function found: %q", line)
			}
			if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "\t") {
				i++
			}
			if creator {
				break
			}
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

// read takes a dump apart line by line as ginkgo v2.32.1 does (internal, extractRunningGoroutines): each line that is no header is a
// function, and its position is the line below.
func read(dump string) (goroutines int, err error) {
	r := bufio.NewReader(strings.NewReader(dump))
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			return goroutines, nil
		}
		if line = strings.TrimSuffix(line, "\n"); line == "" {
			continue
		}
		if strings.HasPrefix(line, "goroutine") {
			goroutines++
			continue
		}
		position, err := r.ReadString('\n')
		if err == io.EOF {
			return goroutines, fmt.Errorf("no file name and line number: %q", line)
		}
		at := strings.LastIndexByte(position, ':')
		if at < 0 {
			return goroutines, fmt.Errorf("position %q", position)
		}
		number, _, _ := strings.Cut(strings.TrimSpace(position[at+1:]), " ")
		if _, err := strconv.Atoi(number); err != nil {
			return goroutines, err
		}
	}
}

func dump() string {
	buf := make([]byte, 1<<20)
	return string(buf[:runtime.Stack(buf, true)])
}

func report(name string, blocks []block) {
	for _, b := range blocks {
		for _, f := range b.funcs {
			if f == name {
				fmt.Printf("%s [%s] created by %s\n", f, b.state, b.by)
			}
		}
	}
}

func main() {
	w := &worker{make(chan struct{})}
	go w.loop()
	go w.byValue()
	go plain(w.stop)
	go func() { <-w.stop }()
	f := func() { <-w.stop }
	go f()

	// Statements for which go2cs starts a method of its own: the arguments bound, a method through an interface or an
	// embedded field, a method expression.
	var v valuer = w
	go v.byValue()
	go w.count(1)
	go two(w.stop, 2)
	go generic(w.stop, "x")
	go embeds{w}.count(3)
	go func(n int) { <-w.stop }(4)
	go worker.byValue(*w)
	for range 200 {
		if strings.Count(dump(), "[chan receive]:") == 12 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	blocks, err := parse(dump())
	fmt.Println(len(blocks), err)
	fmt.Println(read(dump()))
	for _, name := range []string{"main.(*worker).loop", "main.worker.byValue", "main.plain", "main.(*worker).count", "main.two",
		"main.generic[...]", "main.main.func1", "main.main.func2", "main.main.func3"} {
		report(name, blocks)
	}

	// The main goroutine from another one: its block has no "created by", and it is the last.
	done := make(chan bool)
	go func() {
		d := dump()
		others, err := parse(d)
		fmt.Println(len(others), err, strings.Count(d, "goroutine 1 ["), others[0].funcs[len(others[0].funcs)-1])
		for _, b := range others {
			if b.by == "" {
				fmt.Println("main:", b.state != "", len(b.funcs) > 0, bytes.HasPrefix([]byte(b.funcs[0]), []byte("main.main")))
			}
		}
		done <- true
	}()
	<-done
	close(w.stop)
}
