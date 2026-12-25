package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

func main() {
	for _, a := range []struct {
		name  string
		attrs syscall.SysProcAttr
	}{
		{"Setpgid", syscall.SysProcAttr{Setpgid: true}},
		{"Setsid", syscall.SysProcAttr{Setsid: true}},
		{"Credential", syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}},
		{"Chroot", syscall.SysProcAttr{Chroot: "/"}},
		{"Noctty", syscall.SysProcAttr{Setsid: true, Noctty: true}},
		{"Pdeathsig", syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}},
		{"Cloneflags", syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUTS}},
		{"Unshareflags", syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWUTS}},
	} {
		c := exec.Command("id", "-u")
		c.SysProcAttr = &a.attrs
		out, err := c.CombinedOutput()
		fmt.Printf("%s: %q %v\n", a.name, out, err)
	}
}
