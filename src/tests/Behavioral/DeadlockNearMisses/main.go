package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"iter"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Guards the other side of Go's deadlock report: a program whose goroutines are all blocked
// for a while, but which something will wake, is NOT deadlocked, and must not be reported.
// The children run with golib's grace window cut to 300 ms (GO2CS_DEADLOCK_GRACE_MS; Go ignores
// it), and each shape blocks every goroutine for five times that, so a report the proof should
// have refused would land well inside the shape. Each is woken by what Go's checkdead waits
// out: a timer (a Ticker, AfterFunc, time.Sleep), a goroutine that is running, a goroutine in
// a network wait, a child process wait or a read of stdin, a coroutine (iter.Pull) whose body
// is running, a finalizer. The last shape is woken by nothing: after signal.Notify a receive
// waits for a signal, and Go neither reports nor ends it, so the child is killed when its 4 s
// are up, on both sides. The children run in golib's default mode even in an M:N run.
//
// golib's monitor also counts the wakes it cannot account for (a thread that is no goroutine
// and no timer readying a goroutine), and one turns detection off for the process. With
// GO2CS_DEADLOCK_CENSUS=1 a converted child prints that count at exit; this program prints a
// line only if it is not 0, so Go's output and a clean census read the same.

const wait = 1500 * time.Millisecond

// payload is 16 bytes, past Go's tiny allocator (see SetFinalizerBridge).
type payload struct{ n, pad int }

func child(shape string) {
	switch shape {
	case "ticker":
		ticker := time.NewTicker(wait / 3)
		go func() {
			for i := 1; ; i++ {
				<-ticker.C
				if i == 3 {
					fmt.Println("ticker: 3 ticks")
					os.Exit(0)
				}
			}
		}()
		select {}
	case "afterfunc":
		c := make(chan int)
		time.AfterFunc(wait, func() { c <- 1 })
		fmt.Println("afterfunc: received", <-c)
	case "sleep":
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			time.Sleep(wait)
			wg.Done()
		}()
		wg.Wait()
		fmt.Println("sleep: done")
	case "busy":
		done := make(chan int)
		go func() {
			spin(wait)
			done <- 1
		}()
		<-done
		fmt.Println("busy: done")
	case "accept":
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Println("accept:", err)
			return
		}
		done := make(chan bool)
		go func() {
			conn, err := l.Accept()
			if err == nil {
				conn.Close()
			}
			done <- err == nil
		}()
		dialer := exec.Command(os.Args[0])
		dialer.Env = append(os.Environ(), "DEADLOCK_NEAR_CHILD=dial", "DEADLOCK_NEAR_ADDR="+l.Addr().String())
		if err := dialer.Start(); err != nil {
			fmt.Println("accept:", err)
			return
		}
		fmt.Println("accept: accepted", <-done)
		dialer.Wait()
	case "dial":
		time.Sleep(wait)
		if conn, err := net.Dial("tcp", os.Getenv("DEADLOCK_NEAR_ADDR")); err == nil {
			conn.Close()
		}
	case "exec":
		done := make(chan error)
		go func() {
			pause := exec.Command(os.Args[0])
			pause.Env = append(os.Environ(), "DEADLOCK_NEAR_CHILD=pause")
			done <- pause.Run()
		}()
		fmt.Println("exec: error", <-done)
	case "pause":
		time.Sleep(wait)
	case "finalizer":
		c := make(chan int)
		func() {
			// Dropped inside a call of its own, as SetFinalizerBridge does: the C# caller's frame
			// would keep a local of its own alive.
			x := &payload{n: 1}
			runtime.SetFinalizer(x, func(*payload) { close(c) })
			_ = x.n
		}()
		runtime.GC()
		<-c
		fmt.Println("finalizer: ran")
	case "finalizer-slow":
		// A finalizer queued by a collection the allocator starts, not by runtime.GC, and whose body runs past
		// the grace: a queued or running finalizer is work that will wake main.
		c := make(chan int)
		var started atomic.Bool
		func() {
			x := &payload{n: 1}
			runtime.SetFinalizer(x, func(*payload) {
				started.Store(true)
				spin(wait)
				close(c)
			})
			_ = x.n
		}()
		go func() {
			deadline := time.Now().Add(10 * time.Second)
			for !started.Load() && time.Now().Before(deadline) {
				sink = make([]byte, 64<<10)
			}
		}()
		<-c
		fmt.Println("finalizer-slow: ran")
	case "stdin":
		// The parent writes the line only after the wait.
		c := make(chan string)
		go func() {
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			c <- strings.TrimSpace(line)
		}()
		fmt.Println("stdin: read", <-c)
	case "iterpull":
		next, stop := iter.Pull(func(yield func(int) bool) {
			spin(wait)
			yield(1)
		})
		defer stop()
		v, ok := next()
		fmt.Println("iterpull:", v, ok)
	case "notify":
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt)
		<-c
	}
}

var sink []byte

// spin runs for d without blocking: a goroutine that is running.
func spin(d time.Duration) {
	start := time.Now()
	for time.Since(start) < d {
	}
}

func main() {
	if shape := os.Getenv("DEADLOCK_NEAR_CHILD"); shape != "" {
		child(shape)
		return
	}

	// The children run at once, and their reports print in order: the row takes as long as its slowest shape.
	shapes := []string{"ticker", "afterfunc", "sleep", "busy", "accept", "exec", "stdin", "iterpull", "finalizer", "finalizer-slow", "notify"}
	reports := make([]string, len(shapes))
	var wg sync.WaitGroup
	for i, shape := range shapes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports[i] = report(shape)
		}()
	}
	wg.Wait()
	for _, r := range reports {
		fmt.Print(r)
	}
}

func report(shape string) string {
	var out strings.Builder
	// notify never finishes; 4 s is past the grace and the two proofs a report needs.
	limit := 20 * time.Second
	if shape == "notify" {
		limit = 4 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "DEADLOCK_NEAR_CHILD="+shape, "GO2CS_DEADLOCK_CENSUS=1",
		"GO2CS_DEADLOCK_GRACE_MS=300", "GO2CS_MN=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	var err error
	if shape == "stdin" {
		// The child's stdin stays silent for the wait, then gets one line.
		in, pipeErr := cmd.StdinPipe()
		if pipeErr != nil {
			return fmt.Sprintln("== stdin:", pipeErr)
		}
		if err = cmd.Start(); err == nil {
			time.Sleep(wait)
			io.WriteString(in, "hello\n")
			in.Close()
			err = cmd.Wait()
		}
	} else {
		err = cmd.Run()
	}

	if ctx.Err() != nil {
		fmt.Fprintf(&out, "== %s: did not finish in time\n", shape)
		return out.String()
	}

	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}
	fmt.Fprintf(&out, "== %s: exit code %d\n", shape, code)
	out.WriteString(stdout.String())

	scanner := bufio.NewScanner(&stderr)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "fatal error: "):
			fmt.Fprintln(&out, line)
		case strings.HasPrefix(line, "go2cs deadlock census: unknown wakers ") && !strings.HasSuffix(line, " 0"):
			fmt.Fprintln(&out, line)
		}
	}
	return out.String()
}
