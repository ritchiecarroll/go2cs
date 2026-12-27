// Calls of golang.org/x/sys/unix that return no error, beside the standard library's own.
// For linux; every line is the same on amd64 and arm64 except the two marked lines.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"

	"golang.org/x/sys/unix"
)

func main() {
	if len(os.Args) > 1 {
		exitAtOnce()
		return
	}

	runtime.LockOSThread()

	fmt.Println("Getpid", unix.Getpid() == os.Getpid(), unix.Getpid() > 0)
	fmt.Println("Getppid", unix.Getppid() == os.Getppid(), unix.Getppid() > 0)
	fmt.Println("Getuid", unix.Getuid() == os.Getuid())
	fmt.Println("Geteuid", unix.Geteuid() == os.Geteuid())
	fmt.Println("Getgid", unix.Getgid() == os.Getgid())
	fmt.Println("Getegid", unix.Getegid() == os.Getegid())
	fmt.Println("Gettid", unix.Gettid() == syscall.Gettid(), unix.Gettid() > 0)

	old := unix.Umask(0o027)
	back := unix.Umask(old)
	fmt.Printf("Umask %#o %v\n", back, unix.Umask(old) == old)

	r, e, s := unix.Getresuid()
	fmt.Println("Getresuid", r == os.Getuid(), e == os.Geteuid(), s >= 0)
	r, e, s = unix.Getresgid()
	fmt.Println("Getresgid", r == os.Getgid(), e == os.Getegid(), s >= 0)

	unix.Sync()
	fmt.Println("Sync")

	// the two calls themselves: r1 is the result register, r2 the second one, which the kernel leaves alone
	r1, r2 := unix.RawSyscallNoError(unix.SYS_GETPID, 0x11, 0x22, 0x33)
	fmt.Printf("raw getpid %v r2=%#x\n", int(r1) == os.Getpid(), r2) // 0x33 on amd64, 0x22 on arm64
	r1, r2 = unix.SyscallNoError(unix.SYS_GETPPID, 0x44, 0x55, 0x66)
	fmt.Printf("getppid %v r2=%#x\n", int(r1) == os.Getppid(), r2) // 0x66 on amd64, 0x55 on arm64

	// a call that fails: the result register holds the negated errno, and nothing turns it into -1
	r1, r2 = unix.RawSyscallNoError(unix.SYS_CLOSE, ^uintptr(0), 0x77, 0x88)
	fmt.Printf("raw close(-1) r1=%d r2=%#x\n", int(r1), r2)
	r1, r2 = unix.SyscallNoError(unix.SYS_CLOSE, ^uintptr(0), 0x77, 0x88)
	fmt.Printf("close(-1) r1=%d r2=%#x\n", int(r1), r2)

	// Exit ends a process, so this program starts itself for it and prints the exit code.
	self, err := os.Executable()
	if err != nil {
		fmt.Println("Executable", err)
		return
	}

	child := exec.Command(self, "exit")
	child.Stdout = os.Stdout
	fmt.Println("Exit", child.Run(), child.ProcessState.ExitCode())
}

func exitAtOnce() {
	defer fmt.Println("deferred: not printed, Exit ends the process at once")
	fmt.Println("before Exit")
	unix.Exit(3)
	fmt.Println("after Exit: not printed")
}
