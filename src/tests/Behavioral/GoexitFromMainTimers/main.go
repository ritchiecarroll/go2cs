package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// runtime.Goexit called from the main goroutine while timers are pending. Go does not run its dead-program check
// while a timer heap holds a timer, so a pending time.AfterFunc keeps the program running after main's Goexit even
// when no goroutine is left: the function runs, and may end the program with os.Exit, start a goroutine or set the
// next timer. Only when the heaps are empty and no goroutine is left does the program die with "no goroutines (main
// called runtime.Goexit) - deadlock!", exit status 2. A channel timer (time.NewTimer, time.NewTicker, time.After) is
// in a heap only while a goroutine waits on its channel, so one that nobody reads does not keep the program running.
//
// Each arm ends the process, so the program re-runs itself once per arm and prints, for each, the child's stdout,
// the first line of its stderr and its exit status. A child that is still running after twenty seconds is killed
// and named: every arm ends within a second in Go.

var arms = []struct {
	name string
	run  func()
}{
	{"a: a pending time.AfterFunc runs after main's Goexit and calls os.Exit(0)", armA},
	{"b: the only goroutine ends before the timer is due", armB},
	{"c: each timer sets the next one, three times", armC},
	{"d: the timer starts a goroutine that finishes the work", armD},
	{"e: a context's deadline runs a context.AfterFunc", armE},
	{"f: main's deferred call runs first, then the timer", armF},
	{"g: a timer reset from an hour to fifty milliseconds", armG},
	{"h: the timer only prints, and then no goroutine is left", armH},
	{"i: a time.NewTimer that nobody reads does not keep the program running", armI},
	{"j: a ticker and a time.After that nobody reads do not keep it running either", armJ},
	{"k: a goroutine waits on a channel that a timer closes", armK},
	{"l: the goroutine a timer starts blocks forever in select{}", armL},
	{"m: a goroutine reads a time.After channel after main's Goexit", armM},
}

func main() {
	if arm := os.Getenv("GOEXIT_MAIN_TIMER_ARM"); arm != "" {
		for _, a := range arms {
			if a.name[:1] == arm {
				a.run()
			}
		}
		fmt.Println("unreachable: main returned")
		return
	}

	for _, a := range arms {
		parent(a.name)
	}
}

func armA() {
	time.AfterFunc(100*time.Millisecond, func() {
		fmt.Println("the timer ran")
		os.Exit(0)
	})

	runtime.Goexit()
	fmt.Println("unreachable: after Goexit")
}

func armB() {
	done := make(chan struct{})

	go func() {
		fmt.Println("the goroutine ends")
		close(done)
	}()

	<-done

	time.AfterFunc(100*time.Millisecond, func() {
		fmt.Println("the timer ran")
		os.Exit(0)
	})

	runtime.Goexit()
}

func armC() {
	n := 0

	var next func()
	next = func() {
		n++
		fmt.Println("timer", n)

		if n == 3 {
			os.Exit(0)
		}

		time.AfterFunc(20*time.Millisecond, next)
	}

	time.AfterFunc(20*time.Millisecond, next)
	runtime.Goexit()
}

func armD() {
	time.AfterFunc(50*time.Millisecond, func() {
		go func() {
			time.Sleep(50 * time.Millisecond)
			fmt.Println("the goroutine finished the work")
			os.Exit(0)
		}()
	})

	runtime.Goexit()
}

func armE() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	_ = cancel

	context.AfterFunc(ctx, func() {
		fmt.Println("the context ended:", ctx.Err())
		os.Exit(0)
	})

	runtime.Goexit()
}

func armF() {
	defer fmt.Println("main's deferred call ran")

	time.AfterFunc(100*time.Millisecond, func() {
		fmt.Println("the timer ran")
		os.Exit(0)
	})

	runtime.Goexit()
}

func armG() {
	t := time.AfterFunc(time.Hour, func() {
		fmt.Println("the reset timer ran")
		os.Exit(0)
	})

	t.Reset(50 * time.Millisecond)
	runtime.Goexit()
}

func armH() {
	time.AfterFunc(100*time.Millisecond, func() {
		fmt.Println("the timer ran")
	})

	runtime.Goexit()
}

var (
	keptTimer  *time.Timer
	keptTicker *time.Ticker
	keptAfter  <-chan time.Time
)

func armI() {
	keptTimer = time.NewTimer(time.Hour)
	runtime.Goexit()
}

func armJ() {
	keptTicker = time.NewTicker(time.Millisecond)
	keptAfter = time.After(time.Hour)
	runtime.Goexit()
}

func armK() {
	wake := make(chan struct{})

	go func() {
		<-wake
		fmt.Println("the goroutine was woken by the timer")
		os.Exit(0)
	}()

	time.AfterFunc(100*time.Millisecond, func() { close(wake) })
	runtime.Goexit()
}

func armL() {
	time.AfterFunc(50*time.Millisecond, func() {
		fmt.Println("the goroutine blocks forever")
		select {}
	})

	runtime.Goexit()
}

func armM() {
	started := make(chan struct{})

	go func() {
		after := time.After(100 * time.Millisecond)
		close(started)
		<-after
		fmt.Println("the goroutine read the timer's channel")
		os.Exit(0)
	}()

	<-started
	runtime.Goexit()
}

func parent(name string) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "GOEXIT_MAIN_TIMER_ARM="+name[:1])
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	fmt.Println("== arm", name)

	if err := cmd.Start(); err != nil {
		fmt.Println("  not started:", err)
		return
	}

	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()

	var err error
	killed := false

	select {
	case err = <-waited:
	case <-time.After(20 * time.Second):
		killed = true
		cmd.Process.Kill()
		err = <-waited
	}

	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		code = -1
	}

	for _, line := range strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n") {
		if line != "" {
			fmt.Println("  stdout:", line)
		}
	}

	if killed {
		fmt.Println("  still running after twenty seconds: killed")
		return
	}

	first := ""
	if scanner := bufio.NewScanner(&stderr); scanner.Scan() {
		first = scanner.Text()
	}
	fmt.Println("  stderr first line:", first)
	fmt.Println("  exit status:", code)
}
