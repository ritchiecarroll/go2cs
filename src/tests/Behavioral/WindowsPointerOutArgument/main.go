// WindowsPointerOutArgument guards a system call that stores a pointer into a Go pointer variable:
// `var p *T; proc.Call(…, uintptr(unsafe.Pointer(&p)))`, the "address of a pointer" parameter that a Windows
// function fills with memory it allocated. The converted call passed the address of the .NET reference itself, so
// Windows stored a number over a live reference: a crash, or a pointer that read as nil.
//
// Every case asks ConvertStringSidToSidW for the SID "S-1-5-18" and prints the fields read through the pointer.
//   1. SyscallN, a local variable.
//   2. LazyProc.Call.
//   3. Proc.Call.
//   4. A struct's field, and a slice's element.
//   5. A variable of type **T that holds the address.
//   6. A variable that already points at Go memory: the call replaces the pointer, and that memory keeps its value.
//   7. A call that fails: the variable keeps its pointer.
//   8. A write through the pointer reaches Windows' memory, which EqualSid reads.

//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type sid struct {
	Revision, Count        byte
	A0, A1, A2, A3, A4, A5 byte
	Sub                    uint32
}

type holder struct {
	n int32
	p *sid
}

var (
	advapi   = syscall.NewLazyDLL("advapi32.dll")
	toSid    = advapi.NewProc("ConvertStringSidToSidW")
	equalSid = advapi.NewProc("EqualSid")
)

func show(name string, r uintptr, p *sid) {
	fmt.Println(name, r, p != nil)

	if p != nil {
		fmt.Println(p.Revision, p.Count, p.A5, p.Sub, *p)
	}
}

func main() {
	text, _ := syscall.UTF16PtrFromString("S-1-5-18")
	bad, _ := syscall.UTF16PtrFromString("no SID")

	var a *sid
	r, _, _ := syscall.SyscallN(toSid.Addr(), uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&a)))
	show("SyscallN", r, a)

	var b *sid
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&b)))
	show("LazyProc.Call", r, b)

	proc := syscall.MustLoadDLL("advapi32.dll").MustFindProc("ConvertStringSidToSidW")
	var c *sid
	r, _, _ = proc.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&c)))
	show("Proc.Call", r, c)

	h := holder{n: 7}
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&h.p)))
	show("field", r, h.p)
	fmt.Println(h.n)

	list := make([]*sid, 3)
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&list[1])))
	show("element", r, list[1])
	fmt.Println(list[0] == nil, list[2] == nil)

	var d *sid
	where := &d
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(where)))
	show("**T", r, d)

	mine := sid{Revision: 9, Sub: 99}
	e := &mine
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&e)))
	show("replaced", r, e)
	fmt.Println(mine.Revision, mine.Sub, e == &mine)

	f := &mine
	r, _, _ = toSid.Call(uintptr(unsafe.Pointer(bad)), uintptr(unsafe.Pointer(&f)))
	fmt.Println("failed", r, f == &mine, f.Sub)

	r, _, _ = equalSid.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)))
	fmt.Println("equal", r&0xff != 0)
	b.Sub = 19
	r, _, _ = equalSid.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)))
	fmt.Println("equal", r&0xff != 0, b.Sub, a.Sub)
}
