// sandbox.go - Gbtc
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
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

// The sandbox for a stranger's program, made of what Linux offers an ordinary user:
//
//   - its own user, network, process, mount, IPC and host-name namespaces: a network with nothing on it but
//     the program itself (127.0.0.1), and no sight of another process;
//   - a file system of its own, read-only, that holds the program, .NET, the packages and the system's libraries,
//     with a small /tmp in memory;
//   - an environment written here, so nothing of the server's is in it;
//   - a control group that limits memory, threads and processor time and is killed as a whole;
//   - a limit of real time, and one of output.
//
// These are the rules of Go's own playground (https://go.dev/blog/playground), but for one: Go's runtime there has
// a clock that jumps ahead when every goroutine sleeps, so a program that sleeps for a minute ends at once. The
// converted runtime has no such clock. Here both programs sleep in real time, and the time limit bounds them.
//
// On Cloud Run the sandbox's place is taken by Google's own for untrusted code. The rules stay the same.
const (
	sandboxArg = "sandbox-child"
	probeArg   = "sandbox-probe"
	runTime    = 10 * time.Second // each program; Go's playground has 5 seconds, of its faster clock
	maxOutput  = 192 << 10        // each program
	maxGo      = 256 << 20        // memory; Go's playground has 100 MB
	maxCSharp  = 512 << 20        // .NET alone takes 30 MB, and a goroutine is a thread with a stack of its own
	maxTasks   = 8192             // the memory limit is what stops a program that makes too many goroutines
	maxTmp     = "16m"
)

var dotnetSettings = []string{"DOTNET_TieredPGO=0", "DOTNET_EnableDiagnostics=0"}

type sandbox struct {
	program string // the file to run: a Go executable, or play.dll
	image   string // for C#: the folder with dotnet and app
	args    []string
	env     []string
	bare    bool // the program as it is, for our own examples only
}

type ending struct {
	code int
	note string // which limit ended it
	peak int64
}

// sandboxed runs a program and passes on what it writes, as it writes it.
func sandboxed(ctx context.Context, box sandbox, limit time.Duration, write func(kind, text string)) ending {
	refuse := func(err error) ending { return ending{code: -1, note: "The sandbox did not start: " + err.Error()} }
	memory := int64(maxGo)
	if box.image != "" || box.bare {
		memory = maxCSharp
	}
	g, err := newGroup(memory, maxTasks)
	if err != nil {
		return refuse(err)
	}
	defer g.remove()

	// The child sets up the file system and then becomes the program.
	self, _ := os.Executable()
	plan, _ := json.Marshal([]string{box.program, box.image, strings.Join(box.args, "\x00"), strings.Join(box.env, "\x00")})
	cmd := exec.Command(self, sandboxArg, string(plan))
	cmd.Env = []string{}
	out := &output{room: maxOutput, write: write, full: g.kill}
	cmd.Stdout, cmd.Stderr = &pipe{out: out, kind: "stdout"}, &pipe{out: out, kind: "stderr"}
	cmd.WaitDelay = time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNET |
			syscall.CLONE_NEWIPC | syscall.CLONE_NEWUTS,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}},
		Pdeathsig:   syscall.SIGKILL,
	}
	if box.bare {
		cmd = exec.Command(box.args[0], box.args[1:]...)
		cmd.Stdout, cmd.Stderr, cmd.WaitDelay = &pipe{out: out, kind: "stdout"}, &pipe{out: out, kind: "stderr"}, time.Second
		cmd.Env = append([]string{"HOME=/tmp", "LANG=C.UTF-8"}, box.env...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	}
	env, started, err := g.enter(cmd.Env, cmd.SysProcAttr)
	if err != nil {
		return refuse(err)
	}
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return refuse(err)
	}
	started(cmd.Process.Pid, !box.bare)
	timed, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	stop := context.AfterFunc(timed, g.kill)
	cmd.Wait()
	stop()
	end := ending{code: cmd.ProcessState.ExitCode(), peak: g.peakMemory()}
	over := g.overLimit()
	switch {
	case out.over():
		end.note = fmt.Sprintf("Stopped: more than %d KB of output.", maxOutput>>10)
	case ctx.Err() != nil:
		end.note = "Stopped."
	case timed.Err() != nil:
		end.note = fmt.Sprintf("Stopped after %d seconds.", int(limit.Seconds()))
	case over != "":
		end.note = "Stopped: " + over + "."
	}
	return end
}

// output is the room both pipes of a program share.
type output struct {
	mu    sync.Mutex
	room  int
	write func(kind, text string)
	full  func()
	hit   bool
}

func (o *output) over() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.hit
}

type pipe struct {
	out  *output
	kind string
	rest []byte // the first bytes of a character whose others are still to come
}

func (p *pipe) Write(data []byte) (int, error) {
	o := p.out
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.hit {
		return len(data), nil
	}
	taken := data
	if len(taken) > o.room {
		taken, o.hit = taken[:o.room], true
	}
	o.room -= len(taken)
	text := append(p.rest, taken...)
	whole := len(text)
	for back := 1; back < utf8.UTFMax && back <= len(text); back++ {
		if last := text[len(text)-back:]; utf8.RuneStart(last[0]) {
			if !utf8.FullRune(last) {
				whole -= back
			}
			break
		}
	}
	p.rest = append([]byte(nil), text[whole:]...)
	if whole > 0 {
		o.write(p.kind, string(text[:whole]))
	}
	if o.hit {
		o.full()
	}
	return len(data), nil
}

// limited keeps the beginning of what a build step writes.
type limited struct {
	mu   sync.Mutex
	text bytes.Buffer
	room int
}

func (l *limited) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.text.Write(p[:min(len(p), l.room-l.text.Len())])
	return len(p), nil
}

func (l *limited) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.String()
}

// loopbackUp starts the network's only interface. A new network namespace has it, switched off.
func loopbackUp() error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	var request [40]byte // struct ifreq: the name, then the flags
	copy(request[:], "lo")
	binary.NativeEndian.PutUint16(request[16:], syscall.IFF_UP|syscall.IFF_RUNNING)
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.SIOCSIFFLAGS, uintptr(unsafe.Pointer(&request))); e != 0 {
		return e
	}
	return nil
}

// sandboxMain runs as the first process of the new namespaces.
func sandboxMain() {
	var plan []string
	if json.Unmarshal([]byte(os.Args[2]), &plan) != nil || len(plan) != 4 {
		os.Exit(125)
	}
	program, image, args := plan[0], plan[1], strings.Split(plan[2], "\x00")
	must := func(what string, err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, "sandbox:", what, err)
			os.Exit(125)
		}
	}
	const root = "/tmp"
	// A build that waits for the processors keeps a visitor waiting, so running programs give way to it. The value
	// belongs to this thread, and the program that takes its place keeps it.
	runtime.LockOSThread()
	must("priority", syscall.Setpriority(syscall.PRIO_PROCESS, 0, 10))
	must("loopback", loopbackUp())
	must("private", syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, ""))
	bind := func(from, to string) {
		info, err := os.Stat(from)
		if err != nil {
			return // a system without this folder, such as one with no /lib64
		}
		to = filepath.Join(root, to)
		if info.IsDir() {
			must("folder", os.MkdirAll(to, 0o755))
		} else {
			must("folder", os.MkdirAll(filepath.Dir(to), 0o755))
			must("file", os.WriteFile(to, nil, 0o644))
		}
		must("bind "+to, syscall.Mount(from, to, "", syscall.MS_BIND|syscall.MS_REC, ""))
		// Repeats the flags the source has: in a container some of them are locked, and the kernel refuses a
		// change that leaves one out. Statfs and mount use the same numbers for these.
		var source syscall.Statfs_t
		must("flags "+to, syscall.Statfs(to, &source))
		flags := uintptr(syscall.MS_BIND | syscall.MS_REMOUNT | syscall.MS_RDONLY | syscall.MS_NOSUID)
		flags |= uintptr(source.Flags) & (syscall.MS_NODEV | syscall.MS_NOEXEC | syscall.MS_NOATIME | syscall.MS_NODIRATIME)
		if !strings.HasPrefix(from, "/dev/") {
			flags |= syscall.MS_NODEV
		}
		must("read-only "+to, syscall.Mount("", to, "", flags, ""))
	}
	// The program and image may lie below /tmp, so hold them open before /tmp is covered.
	hold := func(path string) string {
		fd, err := syscall.Open(path, 0x200000 /* O_PATH */, 0)
		must("open", err)
		return fmt.Sprintf("/proc/self/fd/%d", fd)
	}
	program = hold(program)
	if image != "" {
		image = hold(image)
	}
	must("root", syscall.Mount("none", root, "tmpfs", syscall.MS_NOSUID|syscall.MS_NODEV, "size=1m,mode=755"))
	for _, dir := range []string{"/usr/lib", "/usr/lib64", "/lib", "/lib64", "/usr/share/zoneinfo", "/usr/share/icu", "/etc/ld.so.cache",
		"/etc/ssl/openssl.cnf", "/dev/null", "/dev/zero", "/dev/urandom", "/dev/random"} {
		bind(dir, dir)
	}
	must("hosts", errors.Join(os.MkdirAll(root+"/etc", 0o755), os.WriteFile(root+"/etc/hosts", []byte("127.0.0.1 localhost\n::1 localhost\n"), 0o644)))
	env := append([]string{"HOME=/tmp", "LANG=C.UTF-8", "PATH=/nowhere"}, strings.Split(plan[3], "\x00")...)
	if image == "" {
		bind(program, "/play/program")
	} else {
		bind(image+"/dotnet", "/dotnet")
		bind(image+"/app", "/app")
		must("play.dll", syscall.Mount(program, root+"/app/play.dll", "", syscall.MS_BIND, ""))
		env = append(append(env, "DOTNET_ROOT=/dotnet"), dotnetSettings...)
	}
	for _, dir := range []string{"/proc", "/tmp", "/old"} {
		must("folder", os.MkdirAll(root+dir, 0o755))
	}
	if syscall.Mount("proc", root+"/proc", "proc", syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, "") != nil {
		// A container that hides parts of /proc may not make a new one. The program then sees the container's: which
		// processes there are, but none of their memory, files or environments, which belong to another user namespace.
		must("proc", syscall.Mount("/proc", root+"/proc", "", syscall.MS_BIND|syscall.MS_REC, ""))
	}
	must("tmp", syscall.Mount("none", root+"/tmp", "tmpfs", syscall.MS_NOSUID|syscall.MS_NODEV, "size="+maxTmp))
	must("pivot", syscall.PivotRoot(root, root+"/old"))
	must("chdir", os.Chdir("/tmp"))
	must("leave", syscall.Unmount("/old", syscall.MNT_DETACH))
	os.Remove("/old")
	must("read-only root", syscall.Mount("", "/", "", syscall.MS_BIND|syscall.MS_REMOUNT|syscall.MS_RDONLY|syscall.MS_NOSUID|syscall.MS_NODEV, ""))
	must("core", syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{}))
	// No new privileges, and none left: the program is "root" of nothing.
	for capability := uintptr(0); capability <= 63; capability++ {
		syscall.RawSyscall(syscall.SYS_PRCTL, 24 /* PR_CAPBSET_DROP */, capability, 0)
	}
	if _, _, e := syscall.RawSyscall6(syscall.SYS_PRCTL, 38 /* PR_SET_NO_NEW_PRIVS */, 1, 0, 0, 0, 0); e != 0 {
		must("no new privileges", e)
	}
	must("run", syscall.Exec(args[0], args, env))
}

// checkSandbox shows that the sandbox holds, on this system, before the server lets anybody in. It runs this same
// file as a stranger's program that tries what one must not be able to do.
func (s *server) checkSandbox() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	try := func(what string) (string, ending) {
		var said strings.Builder
		end := sandboxed(context.Background(), sandbox{program: self, args: []string{"/play/program", probeArg, what, s.image, s.work}},
			5*time.Second, func(_, text string) { said.WriteString(text) })
		return said.String(), end
	}
	if said, end := try("reach"); said != "contained\n" || end.code != 0 {
		return fmt.Errorf("the sandbox does not hold: %s %+v", said, end)
	}
	if said, end := try("memory"); !strings.Contains(end.note, "of memory") {
		return fmt.Errorf("the sandbox does not hold a program that takes memory: %s %+v", said, end)
	}
	return nil
}

// probe is that program.
func probe(what, image, work string) {
	if what == "memory" {
		for taken := [][]byte{}; len(taken) < 4*maxGo>>20; {
			block := make([]byte, 1<<20)
			for i := range block {
				block[i] = 1
			}
			taken = append(taken, block)
		}
		fmt.Println("took four times the memory it may have")
		return
	}
	contained := true
	wrong := func(what string) {
		contained = false
		fmt.Println(what)
	}
	for _, address := range []string{"169.254.169.254:80", "1.1.1.1:443", "8.8.8.8:53"} {
		if c, err := net.DialTimeout("tcp", address, 300*time.Millisecond); err == nil {
			c.Close()
			wrong("reached " + address)
		}
	}
	if l, err := net.Listen("tcp", "127.0.0.1:0"); err != nil {
		wrong("has no loopback: " + err.Error())
	} else {
		l.Close()
	}
	for _, path := range []string{image, work, "/home", "/root", "/etc/passwd", "/bin", "/usr/bin"} {
		if _, err := os.Stat(path); err == nil {
			wrong("sees " + path)
		}
	}
	for _, path := range []string{"/x", "/play/x", "/play/program", "/etc/hosts"} {
		if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
			f.Close()
			wrong("writes " + path)
		}
	}
	if err := os.WriteFile("/tmp/x", nil, 0o600); err != nil {
		wrong("has no /tmp: " + err.Error())
	}
	if len(os.Environ()) > 5 {
		wrong(fmt.Sprint("has the environment ", os.Environ()))
	}
	entries, _ := os.ReadDir("/proc")
	me, _ := os.Readlink("/proc/self")
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil || entry.Name() == me {
			continue
		}
		if environment, err := os.ReadFile("/proc/" + entry.Name() + "/environ"); err == nil && len(environment) > 0 {
			wrong("reads the environment of process " + entry.Name())
		}
	}
	if contained {
		fmt.Println("contained")
	}
}
