package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Guards Go's deadlock report for the ordinary waits (runtime/proc.go checkdead): when every
// goroutine is blocked on a channel, a select, a WaitGroup, a sync.Cond or an RWMutex and
// nothing else can run, Go prints `fatal error: all goroutines are asleep - deadlock!` and one
// block per goroutine, and exits 2. golib used to report only the waits nothing can ever end (a
// nil channel, `select {}`); every other deadlock hung the process.
//
// A program cannot read its own fatal report, so it re-runs itself as a child for each shape
// and prints the child's exit code, its stdout, the fatal line and each goroutine header. The
// frames under a header are not printed: golib cannot read another goroutine's frames, and
// only a wait nothing can ever end captures its own (DeadlockGoroutineBlocks guards those).
// Goroutine ids other than main's vary, so each is printed as the order it first appears in.
// Go's `, locked to thread` header decoration (main is locked during init) is removed: golib's
// headers omit it by design (runtime managed_impl.cs, goroutineheader).
//
// The last shape is not a deadlock: a goroutine parked on a sync.Mutex that main unlocks. It
// must finish, as Go's does. A child that neither finishes nor reports in 20 s is killed.

func init() {
	if os.Getenv("DEADLOCK_ASLEEP_CHILD") == "init" {
		<-make(chan int)
	}
}

func child(shape string) {
	switch shape {
	case "send":
		c := make(chan int)
		c <- 1
	case "receive":
		<-make(chan int)
	case "select":
		a, b := make(chan int), make(chan int)
		select {
		case <-a:
		case b <- 1:
		}
	case "goroutines":
		a, b := make(chan int), make(chan int)
		go func() { <-a }()
		<-b
	case "waitgroup":
		var wg sync.WaitGroup
		wg.Add(1)
		wg.Wait()
	case "cond":
		var mu sync.Mutex
		cond := sync.NewCond(&mu)
		mu.Lock()
		cond.Wait()
	case "rlock":
		var rw sync.RWMutex
		rw.Lock()
		rw.RLock()
	case "lock":
		var rw sync.RWMutex
		rw.RLock()
		rw.Lock()
	case "selectnone":
		select {}
	case "goexit":
		// Main ends by runtime.Goexit and the goroutine left blocks: Go counts the exited main as blocked.
		go func() { <-make(chan int) }()
		runtime.Goexit()
	case "mutex":
		var mu sync.Mutex
		done := make(chan int)
		mu.Lock()
		go func() {
			mu.Lock()
			done <- 1
		}()
		time.Sleep(50 * time.Millisecond)
		mu.Unlock()
		<-done
		fmt.Println("mutex: finished")
	}
}

var goroutineID = regexp.MustCompile(`goroutine (\d+)`)

func main() {
	if shape := os.Getenv("DEADLOCK_ASLEEP_CHILD"); shape != "" {
		child(shape)
		return
	}

	// The children run at once, and their reports print in order: the row takes as long as its slowest shape.
	shapes := []string{"send", "receive", "select", "goroutines", "waitgroup", "cond", "rlock", "lock", "init", "selectnone", "goexit", "mutex"}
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
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0])
	// The children run in golib's default mode even in an M:N run (BehavioralRunner --mn sets GO2CS_MN=1, which
	// turns deadlock detection off for .5): what this row checks is the default mode's report. Go ignores it.
	cmd.Env = append(os.Environ(), "DEADLOCK_ASLEEP_CHILD="+shape, "GO2CS_MN=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	if ctx.Err() != nil {
		fmt.Fprintf(&out, "== %s: did not finish or report in time\n", shape)
		return out.String()
	}

	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}
	fmt.Fprintf(&out, "== %s: exit code %d\n", shape, code)
	out.WriteString(stdout.String())

	ids := map[string]int{}
	scanner := bufio.NewScanner(&stderr)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "fatal error: ") && !strings.HasPrefix(line, "goroutine ") {
			continue
		}
		line = strings.Replace(line, ", locked to thread", "", 1)
		line = goroutineID.ReplaceAllStringFunc(line, func(m string) string {
			id := goroutineID.FindStringSubmatch(m)[1]
			if _, seen := ids[id]; !seen {
				ids[id] = len(ids) + 1
			}
			return fmt.Sprintf("goroutine #%d", ids[id])
		})
		fmt.Fprintln(&out, line)
	}
	return out.String()
}
