// group.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// group is a set of processes with a limit on their memory and number, that end together. There are two kinds:
//
//   - a control group, where the server may make one: the kernel holds the limits exactly;
//   - a watched group, anywhere else, such as in a container that may not write to /sys: a goroutine looks at the
//     group's processes every few milliseconds and ends them when they are over a limit. A program can go over it
//     by what it takes in one look, some tens of MB.
//
// The processes of a watched group are the ones below its first process, if that is the first of a PID namespace
// (a sandboxed program: nothing in there can get away from under it), and otherwise the ones that carry the
// group's name in their environment (the compilers, which are not strangers' programs).
type group struct {
	memory int64
	tasks  int

	folder string // the control group; empty for a watched group
	before int64  // out-of-memory kills in it that an earlier program had

	tag   string
	first atomic.Int64 // the first process of a PID namespace
	mu    sync.Mutex
	over  string
	peak  int64
	looks int // how many looks in a row found it over its memory
	stop  chan struct{}
}

const (
	groupVariable = "GO2CS_PLAYGROUND_GROUP"
	lookEvery     = 15 * time.Millisecond
	looksOver     = 8 // as many looks in a row must find the compilers over their memory
)

var (
	groups     string // the control group this server may divide, or empty
	groupCount atomic.Int64
)

// prepareGroups finds out which kind this system allows. For control groups the server moves into a leaf of its
// own group, so that others can stand beside it.
func prepareGroups(watch bool) {
	// Orphans of the watched groups come to this process, so that it can wait for them.
	syscall.RawSyscall(syscall.SYS_PRCTL, 36 /* PR_SET_CHILD_SUBREAPER */, 1, 0)
	if watch {
		return
	}
	self, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return
	}
	own := filepath.Join("/sys/fs/cgroup", strings.TrimPrefix(strings.TrimSpace(string(self)), "0::"))
	leaf := filepath.Join(own, "server")
	if os.MkdirAll(leaf, 0o755) != nil {
		return
	}
	pids, err := os.ReadFile(filepath.Join(own, "cgroup.procs"))
	if err != nil {
		return
	}
	for _, pid := range strings.Fields(string(pids)) {
		if os.WriteFile(filepath.Join(leaf, "cgroup.procs"), []byte(pid), 0) != nil {
			return
		}
	}
	if os.WriteFile(filepath.Join(own, "cgroup.subtree_control"), []byte("+memory +pids"), 0) == nil {
		groups = own
	}
}

func groupKind() string {
	if groups != "" {
		return "control groups"
	}
	return "watched processes"
}

func newGroup(memory int64, tasks int) (*group, error) {
	g := &group{memory: memory, tasks: tasks}
	if groups == "" {
		g.tag = strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(groupCount.Add(1), 10)
		g.stop = make(chan struct{})
		go g.watch()
		return g, nil
	}
	folder, err := os.MkdirTemp(groups, "go2cs-")
	if err != nil {
		return nil, err
	}
	g.folder = folder
	set := func(name, value string) error { return os.WriteFile(filepath.Join(folder, name), []byte(value), 0) }
	return g, errors.Join(set("memory.max", strconv.FormatInt(memory, 10)), set("memory.swap.max", "0"), set("pids.max", strconv.Itoa(tasks)))
}

// enter makes a process that is about to start one of the group. The caller calls started afterwards.
func (g *group) enter(env []string, attributes *syscall.SysProcAttr) (withTag []string, started func(pid int, namespace bool), err error) {
	if g.folder == "" {
		return append(env[:len(env):len(env)], groupVariable+"="+g.tag), func(pid int, namespace bool) {
			if namespace {
				g.first.Store(int64(pid))
			}
		}, nil
	}
	folder, err := os.Open(g.folder)
	if err != nil {
		return nil, nil, err
	}
	attributes.UseCgroupFD, attributes.CgroupFD = true, int(folder.Fd())
	g.before = field(filepath.Join(g.folder, "memory.events"), "oom_kill")
	return env, func(int, bool) { folder.Close() }, nil
}

func (g *group) kill() {
	if g.folder != "" {
		os.WriteFile(filepath.Join(g.folder, "cgroup.kill"), []byte("1"), 0)
		return
	}
	// The end of a namespace's first process ends all the others. Tagged ones may start another meanwhile.
	if first := int(g.first.Load()); first != 0 {
		syscall.Kill(first, syscall.SIGKILL)
		return
	}
	for range 50 {
		members := g.members()
		if len(members) == 0 {
			return
		}
		for _, pid := range members {
			syscall.Kill(pid, syscall.SIGKILL)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// remove ends what is left of the group. Nothing of it is being waited for any more.
func (g *group) remove() {
	members := []int{}
	if g.folder == "" && g.first.Load() == 0 {
		members = g.members()
	}
	g.kill()
	if g.folder == "" {
		for _, pid := range members {
			syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.stop != nil {
			close(g.stop)
			g.stop = nil
		}
		return
	}
	for range 200 { // it can be removed once its last process is gone
		if os.Remove(g.folder) == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// overLimit says over which limit the program that entered last was ended, if it was.
func (g *group) overLimit() string {
	if g.folder != "" {
		if field(filepath.Join(g.folder, "memory.events"), "oom_kill") > g.before {
			return fmt.Sprintf("more than %d MB of memory", g.memory>>20)
		}
		return ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	over := g.over
	g.over = ""
	return over
}

func (g *group) peakMemory() int64 {
	if g.folder != "" {
		return number(filepath.Join(g.folder, "memory.peak"))
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.peak
}

func (g *group) watch() {
	stop := g.stop
	look := time.NewTicker(lookEvery)
	defer look.Stop()
	for {
		select {
		case <-stop:
			return
		case <-look.C:
		}
		var memory int64
		threads := 0
		for _, pid := range g.members() {
			status := fmt.Sprintf("/proc/%d/status", pid)
			memory += (field(status, "RssAnon:") + field(status, "RssShmem:")) << 10
			threads += int(field(status, "Threads:"))
		}
		if g.judge(memory, threads, g.first.Load() != 0) {
			g.kill()
		}
	}
}

// judge takes what one look found and says whether the group must end.
//
// A process that starts another shares its memory with it until the other one's program begins, and /proc shows
// that memory for both: for a moment go2cs with 400 MB looks like 800. So the compilers, which start others, end
// only if they stay over their memory. A visitor's program (alone) ends at once: it has nothing to start.
func (g *group) judge(memory int64, threads int, alone bool) (end bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.peak = max(g.peak, memory)
	over := ""
	if memory > g.memory {
		if g.looks++; alone || g.looks >= looksOver {
			over = fmt.Sprintf("more than %d MB of memory", g.memory>>20)
		}
	} else {
		g.looks = 0
	}
	if over == "" && threads > g.tasks {
		over = fmt.Sprintf("more than %d threads", g.tasks)
	}
	if g.over == "" {
		g.over = over
	}
	return over != ""
}

func (g *group) members() (members []int) {
	entries, _ := os.ReadDir("/proc")
	first := int(g.first.Load())
	parents := map[int]int{}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		if first != 0 {
			parents[pid] = int(field(fmt.Sprintf("/proc/%d/status", pid), "PPid:"))
		} else if environment, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid)); err == nil &&
			bytes.Contains(append([]byte{0}, environment...), []byte("\x00"+groupVariable+"="+g.tag+"\x00")) {
			members = append(members, pid)
		}
	}
	for pid := range parents {
		for up, steps := pid, 0; up > 1 && steps < 10000; up, steps = parents[up], steps+1 {
			if up == first {
				members = append(members, pid)
				break
			}
		}
	}
	return members
}

func number(path string) int64 {
	data, _ := os.ReadFile(path)
	n, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return n
}

// field reads "name value" lines, as in memory.events and /proc/<pid>/status.
func field(path, name string) int64 {
	data, _ := os.ReadFile(path)
	for line := range strings.Lines(string(data)) {
		if words := strings.Fields(line); len(words) > 1 && words[0] == name {
			n, _ := strconv.ParseInt(words[1], 10, 64)
			return n
		}
	}
	return 0
}
