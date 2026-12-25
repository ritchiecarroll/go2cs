// play <result file> <parallel> [file with test names]: lazygit's integration tests on the simulated screen, with the program PLAY_EXE
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func main() {
	root := utils.MustFindLazygitRootDirectory()
	out, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	par, _ := strconv.Atoi(os.Args[2])
	only := map[string]bool{}
	if len(os.Args) > 3 {
		b, err := os.ReadFile(os.Args[3])
		if err != nil {
			panic(err)
		}
		for _, n := range strings.Fields(string(b)) {
			only[n] = true
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, par)
	skipped := map[string]bool{}
	err = components.RunTests(components.RunTestArgs{
		Tests: tests.GetTests(root),
		Logf: func(f string, a ...any) {
			mu.Lock()
			defer mu.Unlock()
			s := fmt.Sprintf(f, a...)
			if rest, ok := strings.CutPrefix(s, "Skipping test "); ok {
				skipped[strings.Fields(rest)[0]] = true
			}
		},
		RunCmd: run,
		TestWrapper: func(t *components.IntegrationTest, f func() error) {
			if len(only) > 0 && !only[t.Name()] {
				return
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				s := time.Now()
				err := f()
				mu.Lock()
				defer mu.Unlock()
				v, msg := "PASS", ""
				if skipped[t.Name()] {
					v = "SKIP"
				} else if err != nil {
					v, msg = "FAIL", err.Error()
				}
				if len(msg) > 6000 {
					msg = msg[:6000]
				}
				fmt.Fprintf(out, "%s\t%s\t%.1f\t%q\n", v, t.Name(), time.Since(s).Seconds(), msg)
			}()
		},
		MaxAttempts: 1,
	})
	wg.Wait()
	out.Close()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(cmd *exec.Cmd) (int, error) {
	cmd.Env = append(cmd.Env, "LAZYGIT_HEADLESS=true", "TERM=xterm")
	for _, k := range []string{"SystemRoot", "TEMP", "TMP", "PATHEXT", "ComSpec", "ProgramFiles", "ProgramFiles(x86)", "ProgramData", "SystemDrive", "DOTNET_ROOT"} {
		if v := os.Getenv(k); v != "" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	stderr := new(bytes.Buffer)
	cmd.Stderr = stderr
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		return -1, err
	}
	limit := 300 * time.Second
	late := time.AfterFunc(limit, func() { _ = cmd.Process.Kill() })
	err := cmd.Wait()
	if !late.Stop() {
		return cmd.Process.Pid, errors.New("no end after 300 s; " + stderr.String())
	}
	if err != nil && stderr.Len() > 0 {
		return cmd.Process.Pid, errors.New(stderr.String())
	}
	return cmd.Process.Pid, err
}
