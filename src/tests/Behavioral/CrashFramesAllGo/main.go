package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Guards the stack trace of a panic that ends a program made of Go alone: every frame the
// report names is a Go function, the ones Go names and in Go's order, whatever GOTRACEBACK
// says. A C# program that calls converted Go gets its own C# methods in that report beside
// the Go functions; a program that has no C# of its own must get no line more than it had.
//
// A program cannot read its own crash report, so the program re-runs itself as a child that
// crashes, once for each shape and each of GOTRACEBACK=single, none and all, and prints from
// the child's stderr what is the same on every host: the panic lines, and under `single` the
// crashing goroutine's frames by name, with the line for a frame of this file. Under `none`
// and `all` it prints whether the panic lines are the same and how many frames of the
// crashing goroutine `single` did not name. Go prints no frame under `none`, so a report that
// prints them there counts none it did not print under `single`. Every function is
// //go:noinline, so both sides name the functions as declared, and a frame that repeats is
// printed once with the number of times.
//
// The children run four at a time and their reports are printed afterwards in the order of the
// shapes: one after another, twenty-one of them took the row to the limit a runner gives one
// program.

//go:noinline
func inner(xs []int, i int) int { return xs[i] }

//go:noinline
func middle(xs []int, i int) int { return inner(xs, i) + 1 }

//go:noinline
func outer() int { return middle(make([]int, 1), 3) + 1 }

//go:noinline
func again() {
	defer func() {
		r := recover()
		panic(fmt.Sprint("second after ", r))
	}()
	panic("first")
}

//go:noinline
func inDefer() {
	defer func() {
		panic("in the defer")
	}()
	panic("before the defer")
}

//go:noinline
func wrapped() {
	panic(fmt.Errorf("outer: %w", errors.New("inner")))
}

//go:noinline
func callback() {
	xs := []int{3, 1, 2}
	sort.Slice(xs, func(i, j int) bool { return xs[i+10] < xs[j] })
}

// The goroutine's panic is an index: its frame has Go's line on every processor. An integer
// division by zero does not, in an optimized build on Arm64, where .NET reports an earlier
// line of the function for it (Known issues, "In optimized code, runtime.Caller can report
// an earlier line of the calling function").
//
//go:noinline
func worker(ch chan int) {
	xs := []int{1, 2, 3}
	v := <-ch
	fmt.Println(xs[v])
}

//go:noinline
func spawn() {
	ch := make(chan int, 1)
	ch <- 5
	go worker(ch)
	time.Sleep(time.Minute)
}

//go:noinline
func down(n int) int {
	if n == 0 {
		var m map[string]int
		m["a"] = 1
		return 0
	}
	return down(n-1) + 1
}

//go:noinline
func index() { fmt.Println(outer()) }

//go:noinline
func deep() { fmt.Println(down(120)) }

var shapes = []struct {
	name string
	run  func()
}{
	{"index", index},
	{"again", again},
	{"in a defer", inDefer},
	{"wrapped", wrapped},
	{"callback", callback},
	{"goroutine", spawn},
	{"deep", deep},
}

func main() {
	if shape := os.Getenv("CRASH_FRAMES_CHILD"); shape != "" {
		for _, s := range shapes {
			if s.name == shape {
				s.run()
			}
		}
		return
	}

	results := make([][]result, len(shapes))
	limit := make(chan struct{}, 4)
	var children sync.WaitGroup
	for i, s := range shapes {
		results[i] = make([]result, len(tracebacks))
		for j, traceback := range tracebacks {
			children.Add(1)
			go func(r *result, shape, traceback string) {
				defer children.Done()
				limit <- struct{}{}
				defer func() { <-limit }()
				r.code, r.panics, r.frames = crash(shape, traceback)
			}(&results[i][j], s.name, traceback)
		}
	}
	children.Wait()

	for i, s := range shapes {
		fmt.Println("==", s.name)
		single := results[i][0]
		panics, frames := single.panics, single.frames
		fmt.Println("single: exit code", single.code)
		for _, line := range panics {
			fmt.Println(" ", line)
		}
		for i := 0; i < len(frames); i++ {
			times := 1
			for ; i+1 < len(frames) && frames[i+1] == frames[i]; i++ {
				times++
			}
			if times > 1 {
				fmt.Println("   ", frames[i], "x", times)
			} else {
				fmt.Println("   ", frames[i])
			}
		}

		named := make(map[string]bool)
		for _, frame := range frames {
			named[frame] = true
		}

		for j, traceback := range tracebacks[1:] {
			other := results[i][j+1]
			extra := 0
			for _, frame := range other.frames {
				if !named[frame] {
					extra++
				}
			}
			fmt.Printf("%s: exit code %d, the panic lines are the same: %v, frames single did not name: %d\n",
				traceback, other.code, strings.Join(other.panics, "\n") == strings.Join(panics, "\n"), extra)
		}
	}
}

// What one child printed: crash's three results.
type result struct {
	code   int
	panics []string
	frames []string
}

// GOTRACEBACK for a shape's three children; the first is the one whose frames are printed.
var tracebacks = []string{"single", "none", "all"}

var (
	header = regexp.MustCompile(`^goroutine \d+ \[`)
	offset = regexp.MustCompile(` \+0x[0-9a-f]+$`)
	inGo   = regexp.MustCompile(` in goroutine \d+$`)
)

// crash runs the child and returns its exit code, the lines up to the first empty one (the
// panic lines) and the frames of the first goroutine the report prints, the crashing one.
func crash(shape, traceback string) (code int, panics, frames []string) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CRASH_FRAMES_CHILD="+shape, "GOTRACEBACK="+traceback)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()

	code = -1
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}

	var lines []string
	scanner := bufio.NewScanner(&stderr)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	i := 0
	for ; i < len(lines) && lines[i] != ""; i++ {
		if !strings.HasPrefix(lines[i], "[signal ") {
			panics = append(panics, lines[i])
		}
	}
	for ; i < len(lines) && !header.MatchString(lines[i]); i++ {
	}
	for i++; i < len(lines) && lines[i] != ""; i++ {
		frame := lines[i]
		if open := strings.IndexByte(frame, '('); open >= 0 && strings.HasSuffix(frame, ")") {
			frame = frame[:open]
		}
		frame = inGo.ReplaceAllString(frame, " in goroutine N")
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "\t") {
			i++
			position := filepath.Base(offset.ReplaceAllString(strings.TrimSpace(lines[i]), ""))
			if strings.HasPrefix(position, "main.go:") {
				frame += " " + position
			}
		}
		frames = append(frames, frame)
	}
	return code, panics, frames
}
