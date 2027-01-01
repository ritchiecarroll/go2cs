//go:build linux

// ChildProcessAttributes -- a command may ask for more than its files, its session and its folder: a terminal, another
// user, capabilities, a root folder, namespaces with ID maps, a signal at the end of its parent. posix_spawn(3) can
// express none of them, and until these were carried the command was refused by name. Each setting below is read back
// from inside the child, and each one that must fail (no such folder, not a terminal, no permission) fails with Go's
// own error. As an ordinary user some of them are refused by the kernel, in Go alike.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func run(name string, attr *syscall.SysProcAttr, script string, change ...func(*exec.Cmd)) {
	cmd := exec.Command("/bin/sh", "-c", script)
	cmd.SysProcAttr = attr
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	for _, f := range change {
		f(cmd)
	}
	err := cmd.Run()
	fmt.Printf("%s: %v %v\n", name, err, errors.Is(err, errors.ErrUnsupported))
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		fmt.Println("  ", l)
	}
}

func ioctl(fd, req uintptr, p unsafe.Pointer) {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(p)); e != 0 {
		panic(e)
	}
}

func pty() (*os.File, *os.File) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		panic(err)
	}
	var n, zero int32
	ioctl(m.Fd(), syscall.TIOCSPTLCK, unsafe.Pointer(&zero))
	ioctl(m.Fd(), syscall.TIOCGPTN, unsafe.Pointer(&n))
	s, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		panic(err)
	}
	return m, s
}

// A read of a terminal brings what is there by then, so a line is read to its end.
func readTo(f *os.File, end string) string {
	var text []byte
	b := make([]byte, 100)
	for !strings.HasSuffix(string(text), end) {
		n, err := f.Read(b)
		text = append(text, b[:n]...)
		if err != nil {
			return fmt.Sprint(string(text), err)
		}
	}
	return string(text)
}

// The first thread never ends, so it is kept for main.
func init() { runtime.LockOSThread() }

const ids = "id -u; id -g; id -G"
const caps = "grep -E 'Cap(Prm|Amb)' /proc/self/status"

func main() {
	// A signal this program catches is back at its default in a child, so Ctrl-C below reaches the shell also where this
	// program itself was started with the interrupt ignored.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)

	m, s := pty()
	tty := func(c *exec.Cmd) { c.Stdin = s }
	who := `test "$(cut -d' ' -f6 /proc/$$/stat)" = $$ && echo leader; if (: < /dev/tty) 2>/dev/null; then echo has terminal; else echo no terminal; fi`
	run("setsid", &syscall.SysProcAttr{Setsid: true}, who, tty)
	run("setctty", &syscall.SysProcAttr{Setsid: true, Setctty: true}, who, tty)
	run("setctty of a pipe", &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 1}, who, tty)
	run("setctty without setsid", &syscall.SysProcAttr{Setctty: true}, who, tty)
	run("noctty", &syscall.SysProcAttr{Noctty: true}, who)

	c := exec.Command("/bin/sh", "-c", "trap 'echo interrupted; exit 7' INT; echo ready; while :; do sleep 0.05; done")
	c.Stdin, c.Stdout, c.Stderr = s, s, s
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	fmt.Println("start", c.Start())
	fmt.Printf("%q\n", readTo(m, "ready\r\n"))
	m.Write([]byte{3})
	fmt.Println("wait", c.Wait())
	fmt.Printf("%q\n", readTo(m, "interrupted\r\n"))

	run("credential", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}, ids+"; "+caps)
	run("groups", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534, Groups: []uint32{7, 65534, 9}}}, ids)
	run("no setgroups", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 1, Gid: 1, NoSetGroups: true}}, "id -u; id -g")
	run("ambient", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}, AmbientCaps: []uintptr{10, 38}}, caps)
	run("bad capability", &syscall.SysProcAttr{AmbientCaps: []uintptr{63}}, caps)
	run("chroot", &syscall.SysProcAttr{Chroot: "/usr"}, "echo", func(c *exec.Cmd) { c.Path = "/bin/ls"; c.Args = []string{"ls", "-d", "/sbin", "/lib", "/usr"} })
	run("chroot nowhere", &syscall.SysProcAttr{Chroot: "/nowhere"}, "pwd")
	run("dir", &syscall.SysProcAttr{Setsid: true, Pdeathsig: syscall.SIGTERM}, "pwd; pwd -P", func(c *exec.Cmd) { c.Dir = "/usr/bin" })
	run("no such dir", &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}, "pwd", func(c *exec.Cmd) { c.Dir = "/nowhere" })
	run("no such program", &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}, "", func(c *exec.Cmd) { c.Path = "/nowhere" })
	run("exit code", &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}, "exit 9")
	run("death signal", &syscall.SysProcAttr{Pdeathsig: syscall.SIGUSR1}, "exec setpriv -d")
	run("signals", &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}, "grep -E 'Sig(Blk|Cgt)' /proc/self/status")
	run("uts", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUTS}, "hostname inside; hostname")
	run("unshare", &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS}, "hostname inside; hostname; grep -c shared: /proc/self/mountinfo")
	run("pid", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWPID}, "echo $$")
	run("pid and death signal", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWPID, Pdeathsig: syscall.SIGTERM}, "echo $$")
	maps := []syscall.SysProcIDMap{{ContainerID: 5, HostID: os.Getuid(), Size: 1}}
	gmaps := []syscall.SysProcIDMap{{ContainerID: 6, HostID: os.Getgid(), Size: 1}}
	run("user", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps}, "id -u; id -g; cat /proc/self/uid_map /proc/self/gid_map /proc/self/setgroups")
	run("user, setgroups", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps, GidMappingsEnableSetgroups: true}, "id -u; id -g; cat /proc/self/setgroups")
	run("unshare user", &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps}, "id -u; id -g; cat /proc/self/uid_map /proc/self/gid_map /proc/self/setgroups")
	run("user, two IDs", &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER, UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: 0, Size: 2}, {ContainerID: 1, HostID: 5, Size: 2}}}, "id -u")
	run("foreground", &syscall.SysProcAttr{Foreground: true, Ctty: int(s.Fd()), Pdeathsig: syscall.SIGTERM}, "echo")
	var pidfd int
	run("pidfd", &syscall.SysProcAttr{PidFD: &pidfd, Pdeathsig: syscall.SIGTERM}, "echo")
	fmt.Println(pidfd > 2)

	// More files than the three, in an order that crosses. The shell lists its own: a pipe to another program would add its ends.
	r, w, _ := os.Pipe()
	b := make([]byte, 100)
	for _, sig := range []syscall.Signal{0, syscall.SIGTERM} {
		p, err := os.StartProcess("/bin/sh", []string{"sh", "-c", "exec >&4; for f in 0 1 2 3 4 5 6 7 8 9; do [ -e /proc/$$/fd/$f ] && printf \"$f \"; done; echo; echo in: $(cat <&0 2>&1 | head -c 9 | wc -c)"}, &os.ProcAttr{
			Files: []*os.File{nil, nil, os.Stderr, r, w, s},
			Sys:   &syscall.SysProcAttr{Pdeathsig: sig}})
		if err != nil {
			fmt.Println(err)
			continue
		}
		st, err := p.Wait()
		n, _ := r.Read(b)
		fmt.Printf("files %v %v %q\n", st, err, b[:n])
	}

	// The death signal is the end of the parent's THREAD: a goroutine that ends locked to its thread ends both.
	started := make(chan *exec.Cmd)
	go func() {
		runtime.LockOSThread()
		c := exec.Command("/bin/sleep", "20")
		c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
		if err := c.Start(); err != nil {
			fmt.Println(err)
		}
		started <- c
	}()
	fmt.Println("thread ended:", (<-started).Wait())
}
