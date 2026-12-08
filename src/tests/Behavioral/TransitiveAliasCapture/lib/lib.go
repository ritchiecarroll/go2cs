package lib

import (
	osexec "os/exec"
	osuser "os/user"
)

// Pointer embed of a sub-package type: its spelling `os.user_package.Group` leads with `os`.
type Account struct {
	*osuser.Group
}

// Value embed of the same type.
type Profile struct {
	osuser.Group
}

func id[T any](x T) T { return x }

// The file never imports "os", yet names an os type through inference (`*os.ProcessState`), so the
// converter supplies `using os = os_package;` for it.
func Probe() (string, string, bool) {
	a := Account{&osuser.Group{Name: "gophers"}}
	p := Profile{osuser.Group{Gid: "42"}}
	c := &osexec.Cmd{}
	s := id(c.ProcessState)
	return a.Name, p.Gid, s == nil
}
