package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/creack/pty"
)

const script = `if [ -t 0 ] && [ -t 1 ]; then echo a terminal; else echo no terminal; fi; stty size`

func show(name string, f *os.File, cmd *exec.Cmd, err error) {
	if err != nil {
		fmt.Println(name, "error:", err, errors.Is(err, errors.ErrUnsupported))
		return
	}
	out, rerr := io.ReadAll(f) // a pty's end reads as EIO on linux
	fmt.Printf("%s: %q eio=%v wait=%v\n", name, out, errors.Is(rerr, syscall.EIO), cmd.Wait())
	f.Close()
}

func main() {
	size := &pty.Winsize{Rows: 30, Cols: 90}

	c1 := exec.Command("sh", "-c", script)
	f, err := pty.StartWithSize(c1, size)
	show("Start", f, c1, err)

	c2 := exec.Command("sh", "-c", script)
	f, err = pty.StartWithAttrs(c2, size, &syscall.SysProcAttr{})
	show("StartWithAttrs, none", f, c2, err)

	c3 := exec.Command("sh", "-c", script)
	f, err = pty.StartWithAttrs(c3, size, &syscall.SysProcAttr{Setsid: true})
	show("StartWithAttrs, Setsid", f, c3, err)

	c4 := exec.Command("cat")
	f, err = pty.StartWithAttrs(c4, size, &syscall.SysProcAttr{Setsid: true})
	if err == nil {
		f.WriteString("hello\n")
		f.WriteString("\x04") // end of file
	}
	show("a program that reads", f, c4, err)

	for _, attrs := range []*syscall.SysProcAttr{{Setsid: true}, {Setsid: true, Setctty: true}} {
		c := exec.Command("sh", "-c", `if (: </dev/tty) 2>/dev/null; then echo has one; else echo has none; fi; sleep 2; echo not interrupted`)
		f, err = pty.StartWithAttrs(c, size, attrs)
		if err == nil {
			time.Sleep(time.Second)
			f.WriteString("\x03") // Ctrl-C
		}
		show(fmt.Sprintf("controlling terminal, Setctty %v", attrs.Setctty), f, c, err)
	}

	out, err := exec.Command("script", "-qec", script, "/dev/null").CombinedOutput()
	fmt.Printf("script: %q %v\n", out, err)
}
