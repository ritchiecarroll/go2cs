//go:build linux || darwin

// What a command may ask for on Linux and macOS alike that posix_spawn(3) has no form of: a terminal, another user, another
// root folder, a tracer. Each setting is read back from inside the child, and each one that fails, fails with Go's own error.
// As an ordinary user some of them are refused by the system, in Go alike. ChildProcessAttributes has what only Linux has.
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
	fmt.Printf("%s: %v %v %q\n", name, err, errors.Is(err, errors.ErrUnsupported), out.String())
}

// onTerminal is run with a terminal of the child's own as its input. On macOS the end of a session leader shuts its terminal
// for every process that has it open, so the next child needs another one.
func onTerminal(name string, attr *syscall.SysProcAttr, script string) {
	m, s := pty()
	run(name, attr, script, func(c *exec.Cmd) { c.Stdin = s })
	s.Close()
	m.Close()
}

func ioctl(fd, req uintptr, p unsafe.Pointer) {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(p)); e != 0 {
		panic(e)
	}
}

// pty answers a new terminal, both ends. The numbers are the system's: a constant of one is not declared on the other.
func pty() (*os.File, *os.File) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		panic(err)
	}
	var name string
	if runtime.GOOS == "linux" {
		var n, zero int32
		ioctl(m.Fd(), 0x40045431, unsafe.Pointer(&zero)) // TIOCSPTLCK
		ioctl(m.Fd(), 0x80045430, unsafe.Pointer(&n))    // TIOCGPTN
		name = fmt.Sprintf("/dev/pts/%d", n)
	} else {
		var b [128]byte
		ioctl(m.Fd(), 0x20007454, nil)                   // TIOCPTYGRANT
		ioctl(m.Fd(), 0x20007452, nil)                   // TIOCPTYUNLK
		ioctl(m.Fd(), 0x40807453, unsafe.Pointer(&b[0])) // TIOCPTYGNAME
		name = string(b[:bytes.IndexByte(b[:], 0)])
	}
	s, err := os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		panic(err)
	}
	return m, s
}

func main() {
	// A signal this program catches is back at its default in a child, so Ctrl-C below reaches the shell also where this
	// program itself was started with the interrupt ignored.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)

	who := `test $(ps -o pgid= -p $$) = $$ && echo leader; if (: < /dev/tty) 2>/dev/null; then echo has terminal; else echo no terminal; fi`
	onTerminal("setsid", &syscall.SysProcAttr{Setsid: true}, who)
	onTerminal("setctty", &syscall.SysProcAttr{Setsid: true, Setctty: true}, who)
	onTerminal("setctty of a pipe", &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 1}, who)
	onTerminal("setctty without setsid", &syscall.SysProcAttr{Setctty: true}, who)
	onTerminal("setctty and foreground", &syscall.SysProcAttr{Setctty: true, Foreground: true}, who)
	onTerminal("setctty of no file", &syscall.SysProcAttr{Setctty: true, Ctty: 9}, who)
	run("noctty", &syscall.SysProcAttr{Noctty: true}, who)

	// Its text is read before Wait: on macOS a session leader does not end until its terminal's text is read.
	m, s := pty()
	b := make([]byte, 100)
	readTo := func(end string) string {
		var text []byte
		for !strings.Contains(string(text), end) {
			n, err := m.Read(b)
			text = append(text, b[:n]...)
			if err != nil {
				return fmt.Sprintf("%s (%v)", text, err)
			}
		}
		return string(text)
	}
	c := exec.Command("/bin/sh", "-c", "trap 'echo interrupted; exit 7' INT; echo ready; while :; do sleep 0.05; done")
	c.Stdin, c.Stdout, c.Stderr = s, s, s
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	fmt.Println("start", c.Start())
	fmt.Printf("%q\n", readTo("ready\r\n"))
	m.Write([]byte{3})
	fmt.Printf("%q\n", readTo("interrupted\r\n"))
	fmt.Println("wait", c.Wait())

	me := &syscall.Credential{Uid: uint32(os.Getuid()), Gid: uint32(os.Getgid()), NoSetGroups: true}
	same := fmt.Sprintf("test $(id -u) = %d && test $(id -g) = %d && echo same", me.Uid, me.Gid)
	run("the same user", &syscall.SysProcAttr{Credential: me}, same)
	run("another user", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 1, Gid: 1, NoSetGroups: true}}, "id -u; id -g")
	run("groups", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 1, Gid: 1, Groups: []uint32{7, 1, 9}}}, "id -u; id -g")
	run("chroot", &syscall.SysProcAttr{Chroot: "/usr"}, "", func(c *exec.Cmd) { c.Path = "/bin/pwd"; c.Args = []string{"pwd"}; c.Dir = "/bin" })
	run("chroot nowhere", &syscall.SysProcAttr{Chroot: "/nowhere"}, "pwd")
	run("chroot with a NUL", &syscall.SysProcAttr{Chroot: "/\x00x"}, "pwd")
	run("dir", &syscall.SysProcAttr{Credential: me}, "pwd; "+same, func(c *exec.Cmd) { c.Dir = "/usr/bin" })
	run("no such dir", &syscall.SysProcAttr{Credential: me}, "pwd", func(c *exec.Cmd) { c.Dir = "/nowhere" })
	run("no such program", &syscall.SysProcAttr{Credential: me}, "", func(c *exec.Cmd) { c.Path = "/nowhere" })
	run("exit code", &syscall.SysProcAttr{Credential: me}, "exit 9")
	run("process group", &syscall.SysProcAttr{Credential: me, Setpgid: true}, "test $(ps -o pgid= -p $$) = $$ && echo leader")
	run("foreground of a pipe", &syscall.SysProcAttr{Credential: me, Foreground: true, Ctty: 1}, who)

	// More files than the three, in an order that crosses.
	r, w, _ := os.Pipe()
	null, _ := os.Open(os.DevNull)
	p, err := os.StartProcess("/bin/sh", []string{"sh", "-c", "exec >&4; echo x >&2 || echo no error output; cat || echo no input; echo done"}, &os.ProcAttr{
		Files: []*os.File{nil, w, nil, r, w, null},
		Sys:   &syscall.SysProcAttr{Credential: me}})
	if err != nil {
		fmt.Println(err)
	} else {
		st, err := p.Wait()
		w.Close()
		out := make([]byte, 0, 100)
		for err == nil {
			var n int
			n, err = r.Read(b)
			out = append(out, b[:n]...)
		}
		fmt.Printf("files %v %q\n", st, out)
	}

	// A traced child stops at its exec; the tracer is the thread that started it.
	runtime.LockOSThread()
	t := exec.Command("/bin/sh", "-c", "exit 3")
	t.SysProcAttr = &syscall.SysProcAttr{Ptrace: true}
	fmt.Println("traced", t.Start())
	if t.Process != nil {
		var ws syscall.WaitStatus
		pid, err := syscall.Wait4(t.Process.Pid, &ws, syscall.WUNTRACED, nil)
		fmt.Println(pid == t.Process.Pid, err, ws.Stopped(), ws.StopSignal())
		fmt.Println(syscall.PtraceDetach(t.Process.Pid)) // macOS does not end a traced child that is killed.
		pid, err = syscall.Wait4(t.Process.Pid, &ws, 0, nil)
		fmt.Println(pid == t.Process.Pid, err, ws.Exited(), ws.ExitStatus())
	}

	fmt.Println(strings.Repeat("-", 3), "the end")
}
