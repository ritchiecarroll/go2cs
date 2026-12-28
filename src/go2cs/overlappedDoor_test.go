// overlappedDoor_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the converter half of the user-owned IOCP door (overlappedDoor.go; golib's GoOverlapped):
// which funnel calls route an OVERLAPPED through the door, in which role, and what each leaves after the
// call. One function per role, each named for it, plus the controls the rule must leave alone: a pointer
// argument that is not an OVERLAPPED, and a proc the door does not know.
//
// The fixture declares its own procs, as fsnotify and go-winio do, so it reaches the rule the way a
// third-party package does. It is cross-targeted to windows/amd64 because SyscallN exists only there.

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const overlappedDoorGo = `package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procReadDirectoryChangesW              = modkernel32.NewProc("ReadDirectoryChangesW")
	procGetQueuedCompletionStatus          = modkernel32.NewProc("GetQueuedCompletionStatus")
	procPostQueuedCompletionStatus         = modkernel32.NewProc("PostQueuedCompletionStatus")
	procGetOverlappedResult                = modkernel32.NewProc("GetOverlappedResult")
	procCancelIoEx                         = modkernel32.NewProc("CancelIoEx")
	procCreateIoCompletionPort             = modkernel32.NewProc("CreateIoCompletionPort")
	procSetFileCompletionNotificationModes = modkernel32.NewProc("SetFileCompletionNotificationModes")
	procCloseHandle                        = modkernel32.NewProc("CloseHandle")
	procGetFileSize                        = modkernel32.NewProc("GetFileSize")

	modws2_32   = syscall.NewLazyDLL("ws2_32.dll")
	procWSASend = modws2_32.NewProc("WSASend")
)

// A handle type with another name, as a third-party package may declare one.
type fileHandle uintptr

type watch struct {
	ov   syscall.Overlapped
	path string
}

// SUBMIT - an *Overlapped argument; the buffer before it is retained.
func submit(handle syscall.Handle, buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(handle), uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// DEQUEUE - a **T whose first field is an Overlapped.
func dequeue(port syscall.Handle, qty *uint32, key *uintptr, w **watch) error {
	r1, _, e1 := syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), uintptr(port), uintptr(unsafe.Pointer(qty)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(w)), 0xFFFFFFFF)
	if r1 == 0 {
		return e1
	}
	return nil
}

// POST - PostQueuedCompletionStatus hands the kernel a token.
func post(port syscall.Handle, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), uintptr(port), 0, 0, uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// HARVEST - GetOverlappedResult looks the record up and may release it.
func harvest(handle syscall.Handle, ov *syscall.Overlapped, done *uint32) error {
	r1, _, e1 := syscall.SyscallN(procGetOverlappedResult.Addr(), uintptr(handle), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(done)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// LOOKUP - CancelIoEx looks the record up and releases nothing.
func cancel(handle syscall.Handle, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), uintptr(handle), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// OBSERVERS - the handle's port, its completion modes in both funnel forms, and its close.
func associate(handle syscall.Handle, port syscall.Handle) error {
	r0, _, e1 := syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(handle), uintptr(port), 0, 0)
	if r0 == 0 {
		return e1
	}
	return nil
}

func modesN(handle syscall.Handle, flags uint8) error {
	r1, _, e1 := syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), uintptr(handle), uintptr(flags))
	if r1 == 0 {
		return e1
	}
	return nil
}

func modesCounted(handle syscall.Handle, flags uint8) error {
	r1, _, e1 := syscall.Syscall(procSetFileCompletionNotificationModes.Addr(), 2, uintptr(handle), uintptr(flags), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func closeIt(handle syscall.Handle) error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), uintptr(handle))
	if r1 == 0 {
		return e1
	}
	return nil
}

// HANDLE BY POSITION - a raw uintptr (os.File.Fd()) and a handle type named otherwise.
func submitFd(fd uintptr, buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), fd, uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelFd(fd uintptr, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), fd, uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func associateNamed(h fileHandle, port syscall.Handle) error {
	r0, _, e1 := syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(h), uintptr(port), 0, 0)
	if r0 == 0 {
		return e1
	}
	return nil
}

// ROUTINE - x/sys's socket wrappers take the completion routine as croutine *byte, a pointer.
func wsaSend(s syscall.Handle, bufs *syscall.WSABuf, bufcnt uint32, sent *uint32, flags uint32, ov *syscall.Overlapped, croutine *byte) error {
	r1, _, e1 := syscall.Syscall9(procWSASend.Addr(), 7, uintptr(s), uintptr(unsafe.Pointer(bufs)), uintptr(bufcnt), uintptr(unsafe.Pointer(sent)), uintptr(flags), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(croutine)), 0, 0)
	if r1 != 0 {
		return e1
	}
	return nil
}

// ONE EVALUATION - a handle that is a call is evaluated once, for the system call and the door alike.
var fds uintptr

func nextFd() uintptr {
	fds++
	return fds
}

func submitNext(buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelNext(ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func closeNext() error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), nextFd())
	if r1 == 0 {
		return e1
	}
	return nil
}

// NOT A ROUTINE - a buffer whose name contains "routine", before the OVERLAPPED.
func submitRoutineBuf(h syscall.Handle, routineBuf *byte, n uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(routineBuf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// SPREAD - an argument list the door cannot see into is left alone.
func closeSpread(args ...uintptr) error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), args...)
	if r1 == 0 {
		return e1
	}
	return nil
}

// CONDITIONS - a call whose results go straight into a condition is hoisted into a tuple temp, and the
// door's statements run right after it, on every path the condition takes.
func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func ifElse(h syscall.Handle, buf *byte, n uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)) != 0 {
		return 1
	} else {
		return 0
	}
}

func elseIf(h syscall.Handle, buf *byte, n uint32, ov *syscall.Overlapped) int {
	if h == 0 {
		return 2
	} else if first(syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)) != 0 {
		return 1
	}
	return 0
}

func switchTag(h syscall.Handle, buf *byte, n uint32, ov *syscall.Overlapped) int {
	switch first(syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)) {
	case 0:
		return 0
	}
	return 1
}

func forCond(h syscall.Handle, buf *byte, n uint32, ov *syscall.Overlapped) int {
	count := 0
	for first(syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)) != 0 {
		count++
	}
	return count
}

// A ROUTINE - any argument after the OVERLAPPED whose name mentions a routine.
func submitRoutineFn(h syscall.Handle, buf *byte, n uint32, ov *syscall.Overlapped, routineFn uintptr) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), routineFn)
	if r1 == 0 {
		return e1
	}
	return nil
}

// ONE EVALUATION - a handle reached through a call, or converted from one.
type sock struct{ h syscall.Handle }

func (s *sock) inner() *sock { return s }

func cancelInner(s *sock, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), uintptr(s.inner().h), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelConverted(ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), uintptr(syscall.Handle(nextFd())), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// CONTROL - a pointer argument that is not an OVERLAPPED, on a proc the door does not know.
func control(handle syscall.Handle, high *uint32) uint32 {
	r0, _, _ := syscall.SyscallN(procGetFileSize.Addr(), uintptr(handle), uintptr(unsafe.Pointer(high)))
	return uint32(r0)
}

func main() {
	var w *watch
	fmt.Println(submit, dequeue, post, harvest, cancel, associate, modesN, modesCounted, closeIt, control, w)
	fmt.Println(submitFd, cancelFd, associateNamed, wsaSend)
	fmt.Println(submitNext, cancelNext, closeNext, submitRoutineBuf, closeSpread)
	fmt.Println(ifElse, elseIf, switchTag, forCond, submitRoutineFn, cancelInner, cancelConverted)
}
`

func TestOverlappedDoorRouting(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/overlappeddoor\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), overlappedDoorGo)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "overlappeddoor", "main.cs")), "\r\n", "\n")
	door := overlappedDoorClass + "."

	cases := []struct {
		function string
		want     []string
	}{
		{"submit", []string{door + "Submit(", ", (uintptr)handle, default, ", door + "Submitted("}},
		{"dequeue", []string{door + "Dequeue("}},
		{"post", []string{door + "Post(", door + "Submitted("}},
		{"harvest", []string{door + "Lookup(", door + "Harvested("}},
		{"cancel", []string{door + "Lookup("}},
		{"associate", []string{door + "NoteAssociated((uintptr)handle);"}},
		{"modesN", []string{door + "NoteCompletionModes((uintptr)handle, (byte)(nuint)((uintptr)flags));"}},
		{"modesCounted", []string{door + "NoteCompletionModes((uintptr)handle, (byte)(nuint)((uintptr)flags));"}},
		{"closeIt", []string{door + "NoteClosed((uintptr)handle);"}},
		{"submitFd", []string{door + "Submit(", ", fd, default, ", door + "Submitted("}},
		{"cancelFd", []string{door + "Lookup(", ", fd)"}},
		{"associateNamed", []string{door + "NoteAssociated((uintptr)h);"}},
		{"wsaSend", []string{door + "Submit("}},
	}

	for _, c := range cases {
		body := emittedFunction(t, mainCs, c.function)

		for _, want := range c.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: the emission must carry %q:\n%s", c.function, want, body)
			}
		}
	}

	// x/sys's croutine *byte is pointer-derived and is still the routine: Submit's third argument,
	// which refuses a non-nil one by name, and never a retain behind a default routine.
	if body := emittedFunction(t, mainCs, "wsaSend"); strings.Contains(body, ", (uintptr)s, default, ") {
		t.Errorf("wsaSend: a croutine *byte must reach Submit as the routine, not as default:\n%s", body)
	}

	// A handle that is a call is evaluated once: hoisted to one temp the call and the door both read.
	for _, function := range []string{"submitNext", "cancelNext", "closeNext"} {
		if body := emittedFunction(t, mainCs, function); strings.Count(body, "nextFd()") != 1 || !strings.Contains(body, door) {
			t.Errorf("%s: the handle nextFd() must be evaluated exactly once, and the call must still reach the door:\n%s", function, body)
		}
	}

	// A buffer named routineBuf, before the OVERLAPPED, is a retain and never the routine.
	if body := emittedFunction(t, mainCs, "submitRoutineBuf"); !strings.Contains(body, ", (uintptr)h, default, ") {
		t.Errorf("submitRoutineBuf: only an argument named as the routine, after the OVERLAPPED, is the routine:\n%s", body)
	}

	// A call in a condition: the door's after-call statement is the line right after the tuple temp, so it
	// runs whichever way the condition goes.
	for _, function := range []string{"ifElse", "elseIf", "switchTag", "forCond"} {
		body := emittedFunction(t, mainCs, function)
		lines := strings.Split(body, "\n")
		ok := false

		for i, line := range lines {
			if strings.Contains(line, "= syscall.SyscallN(") && i+1 < len(lines) {
				ok = strings.HasPrefix(strings.TrimSpace(lines[i+1]), door+"Submitted(")
				break
			}
		}

		if !ok {
			t.Errorf("%s: Submitted must follow the call's tuple temp, before the condition is tested:\n%s", function, body)
		}
	}

	// Any argument after the OVERLAPPED whose name mentions a routine is the routine.
	if body := emittedFunction(t, mainCs, "submitRoutineFn"); !strings.Contains(body, ", (uintptr)h, routineFn") {
		t.Errorf("submitRoutineFn: routineFn after the OVERLAPPED is the routine:\n%s", body)
	}

	// A handle reached through a call, or a conversion of one, is evaluated once.
	for _, c := range []struct{ function, call string }{{"cancelInner", "inner()"}, {"cancelConverted", "nextFd()"}} {
		if body := emittedFunction(t, mainCs, c.function); strings.Count(body, c.call) != 1 {
			t.Errorf("%s: the handle's %s must be evaluated exactly once:\n%s", c.function, c.call, body)
		}
	}

	// A spread argument list keeps today's emission.
	if body := emittedFunction(t, mainCs, "closeSpread"); strings.Contains(body, door) {
		t.Errorf("closeSpread: a spread argument list must not reach the door:\n%s", body)
	}

	// A lookup releases nothing, so CancelIoEx leaves no harvest after the call.
	if body := emittedFunction(t, mainCs, "cancel"); strings.Contains(body, door+"Harvested(") {
		t.Errorf("cancel: CancelIoEx must not harvest:\n%s", body)
	}

	// The control keeps today's emission: its pointer routes through the keepalive temp alone.
	if body := emittedFunction(t, mainCs, "control"); strings.Contains(body, door) || !strings.Contains(body, "(uintptr)ᴋ") {
		t.Errorf("control: a pointer that is not an OVERLAPPED must keep its keepalive temp and never reach the door:\n%s", body)
	}
}

const overlappedDoorStopsMainGo = `package main

import (
	"fmt"
	"syscall"
)

var (
	modkernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procReadFile                   = modkernel32.NewProc("ReadFile")
	procWriteFile                  = modkernel32.NewProc("WriteFile")
	procCloseHandle                = modkernel32.NewProc("CloseHandle")
	procCancelIoEx                 = modkernel32.NewProc("CancelIoEx")
	procPostQueuedCompletionStatus = modkernel32.NewProc("PostQueuedCompletionStatus")

	procCreateIoCompletionPort             = modkernel32.NewProc("CreateIoCompletionPort")
	procSetFileCompletionNotificationModes = modkernel32.NewProc("SetFileCompletionNotificationModes")
	procGetQueuedCompletionStatus          = modkernel32.NewProc("GetQueuedCompletionStatus")
)

var fds uintptr

func use(uintptr) {}

func nextFd() uintptr {
	fds++
	return fds
}

func flag() bool { return fds > 0 }

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func main() {
	fmt.Println(flag())
}
`

// overlappedDoorStops: one file per shape, each converted alone, and the stop it must make ("" for none).
var overlappedDoorStops = []struct {
	file, source, stop string
	// emits, for a shape that converts: lines its converted file must hold, in this order.
	emits []string
	// main, when set, replaces overlappedDoorStopsMainGo: a shape that must declare everything it reads itself.
	main string
}{
	// A pointer in the handle position, SyscallN's form.
	{"readp.go", `
func readP(p *byte, ov *syscall.Overlapped) uintptr {
	r1, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(unsafe.Pointer(p)), 0, 0, 0, uintptr(unsafe.Pointer(ov)))
	return r1
}
`, "overlapped I/O call, ReadFile: its handle was not found", nil, ""},
	// A pointer in the handle position, Syscall6's form, which counts first.
	{"syscall6p.go", `
func readP6(p *byte, ov *syscall.Overlapped) uintptr {
	r1, _, _ := syscall.Syscall6(procReadFile.Addr(), 5, uintptr(unsafe.Pointer(p)), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	return r1
}
`, "overlapped I/O call, ReadFile: its handle was not found", nil, ""},
	// No handle at all.
	{"closenone.go", `
func closeNone() uintptr {
	r1, _, _ := syscall.SyscallN(procCloseHandle.Addr())
	return r1 + uintptr(unsafe.Sizeof(r1))
}
`, "overlapped I/O call, CloseHandle: its handle was not found", nil, ""},
	// CloseHandle needs its handle with no OVERLAPPED in the call.
	{"closep.go", `
func closeP(p *byte) uintptr {
	r1, _, _ := syscall.SyscallN(procCloseHandle.Addr(), uintptr(unsafe.Pointer(p)))
	return r1
}
`, "overlapped I/O call, CloseHandle: its handle was not found", nil, ""},
	// PostQueuedCompletionStatus needs none: its OVERLAPPED is the packet's, not a request on the handle.
	{"postp.go", `
func postP(p *byte, ov *syscall.Overlapped) uintptr {
	r1, _, _ := syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), uintptr(unsafe.Pointer(p)), 0, 0, uintptr(unsafe.Pointer(ov)))
	return r1
}
`, "", nil, ""},
	// A door call after && may not run, and its after-call statement has nowhere to go.
	{"shortcircuit.go", `
func readIfFlag(h syscall.Handle, p *byte, ov *syscall.Overlapped) int {
	if flag() && first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(p)), 1, 0, uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}
`, "overlapped I/O call, ReadFile: it is in an operand that may not run", nil, ""},
	// So does one in a case label, which runs only when the labels before it did not match. A CloseHandle,
	// whose note needs no temp: one with an OVERLAPPED stops first, at its temp (caselookup.go).
	{"caselabel.go", `
func closeInCase(h syscall.Handle) int {
	switch {
	case h == 0:
		return 2
	case first(syscall.SyscallN(procCloseHandle.Addr(), uintptr(h))) != 0:
		return 1
	}
	return 0
}
`, "overlapped I/O call, CloseHandle: it is in an operand that may not run", nil, ""},
	// A handle that is a call, after ||: hoisting it would run it when the operand does not.
	{"shorthandle.go", `
func cancelIfFlag(ov *syscall.Overlapped) int {
	if !flag() || first(syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}
`, "overlapped I/O call, CancelIoEx: its handle cannot be evaluated once", nil, ""},
	// A deferred observer runs at unwind; its note would run at the defer statement, before it.
	{"deferclose.go", `
func deferClose(h syscall.Handle) {
	defer syscall.SyscallN(procCloseHandle.Addr(), uintptr(h))
	use(0)
}
`, "overlapped I/O call, CloseHandle: it is deferred or started by go", nil, ""},
	// So does a spawned one, on another goroutine.
	{"goassoc.go", `
func goAssociate(h, port syscall.Handle) {
	go syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(h), uintptr(port), 0, 0)
}
`, "overlapped I/O call, CreateIoCompletionPort: it is deferred or started by go", nil, ""},
	// The counted form, deferred.
	{"defermodes.go", `
func deferModes(h syscall.Handle) {
	defer syscall.Syscall(procSetFileCompletionNotificationModes.Addr(), 2, uintptr(h), 1, 0)
}
`, "overlapped I/O call, SetFileCompletionNotificationModes: it is deferred or started by go", nil, ""},
	// A door call that is an ARGUMENT of a deferred call runs at the defer statement: its note follows it.
	{"deferarg.go", `
func deferArg(h syscall.Handle) {
	defer use(first(syscall.SyscallN(procCloseHandle.Addr(), uintptr(h))))
}
`, "", nil, ""},
	// A package-level initializer has no statement after it: the note would land in the next function's body.
	{"pkgtuple.go", `
var gr, _, _ = syscall.SyscallN(procCloseHandle.Addr(), fds)
`, "overlapped I/O call, CloseHandle: it is in a package-level initializer", nil, ""},
	// Unless its results are spread into another call in the variable's init method: the note follows the
	// spread's tuple there, before the call that reads it (fds, declared in another file, relocates gpc).
	{"pkgfirst.go", `
var gpc = first(syscall.SyscallN(procCloseHandle.Addr(), fds))
`, "", []string{"var (ᴛ1, ᴛ2, ᴛ3) = syscall.SyscallN(", "global::go.golib.GoOverlapped.NoteClosed(fds);", "gpc = first(ᴛ1, ᴛ2, ᴛ3);"}, ""},
	// A spread that took its note leaves the next initializer in the file to stop on its own.
	{"pkgafter.go", `
var gpc2 = first(syscall.SyscallN(procCloseHandle.Addr(), fds))

var gr2, _, _ = syscall.SyscallN(procCloseHandle.Addr(), fds)
`, "overlapped I/O call, CloseHandle: it is in a package-level initializer", nil, ""},
	// A spread whose call passes a pointer still stops: its keep-alive temps have nowhere to be declared in
	// the init method, and their KeepAlive statements would land in the next function's body.
	{"pkgqueued.go", `
var qn uint32
var qkey uintptr
var qovp *syscall.Overlapped
var gqx = first(syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), fds, uintptr(unsafe.Pointer(&qn)), uintptr(unsafe.Pointer(&qkey)), uintptr(unsafe.Pointer(&qovp)), 0))
`, "overlapped I/O call, GetQueuedCompletionStatus: it is in a package-level initializer", nil, ""},
	// The same with a pointer completion key.
	{"pkgkey.go", `
var kkey uint32
var gkx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), fds, 0, uintptr(unsafe.Pointer(&kkey)), 0))
`, "overlapped I/O call, CreateIoCompletionPort: it is in a package-level initializer", nil, ""},
	// A spread into a static field, a variable with nothing in another file to wait for, has no statement after it.
	{"pkgfield.go", `
var procCloseHandle *syscall.LazyProc

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var gfield = first(syscall.SyscallN(procCloseHandle.Addr(), 7))
`, "overlapped I/O call, CloseHandle: it is in a package-level initializer", nil, "package main\n\nfunc main() {}\n"},
	// Any funnel call that passes a pointer in a package-level initializer stops: the temp that keeps the
	// pointer's box alive has no statement to be declared in, routed by the door or not (P3HR10 ka).
	{"pkgwrite.go", `
var kab byte
var kax = first(syscall.SyscallN(procWriteFile.Addr(), fds, uintptr(unsafe.Pointer(&kab)), 1, 0, 0))
`, "WriteFile call in a package-level initializer cannot pass a pointer", nil, ""},
	// A door call that adds nothing after itself (an OVERLAPPED of 0) and passes a pointer (P3HR12 pj).
	{"pkgpostkey.go", `
var pjk uint32
var pjx = first(syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), fds, 0, uintptr(unsafe.Pointer(&pjk)), 0))
`, "PostQueuedCompletionStatus call in a package-level initializer cannot pass a pointer", nil, ""},
	// The same with a buffer (P3HR13 pm).
	{"pkgreadbuf.go", `
var pmbuf [8]byte
var pmn uint32
var pmx = first(syscall.SyscallN(procReadFile.Addr(), fds, uintptr(unsafe.Pointer(&pmbuf[0])), 8, uintptr(unsafe.Pointer(&pmn)), 0))
`, "ReadFile call in a package-level initializer cannot pass a pointer", nil, ""},
	// A tuple initializer go2cs moves into an init method.
	{"pkgtuplebuf.go", `
var tub byte
var tur, _, _ = syscall.SyscallN(procWriteFile.Addr(), fds, uintptr(unsafe.Pointer(&tub)), 1, 0, 0)
`, "WriteFile call in a package-level initializer cannot pass a pointer", nil, ""},
	// A spread into a static field.
	{"pkgfieldbuf.go", `
var procWriteFile *syscall.LazyProc

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var fb byte
var fx = first(syscall.SyscallN(procWriteFile.Addr(), 7, uintptr(unsafe.Pointer(&fb)), 1, 0, 0))
`, "WriteFile call in a package-level initializer cannot pass a pointer", nil, "package main\n\nfunc main() {}\n"},
	// A tuple initializer into a static field.
	{"pkgfieldtuple.go", `
var procWriteFile *syscall.LazyProc

var tb byte
var ftr, _, _ = syscall.SyscallN(procWriteFile.Addr(), 7, uintptr(unsafe.Pointer(&tb)), 1, 0, 0)
`, "WriteFile call in a package-level initializer cannot pass a pointer", nil, "package main\n\nfunc main() {}\n"},
	// Controls: a pointer in a funnel call that has a statement around it converts, in a function literal of a
	// package-level initializer and in a return statement.
	{"pkgfunclitbuf.go", `
var lb byte
var writer = func(h uintptr) uintptr {
	r1, _, _ := syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(&lb)), 1, 0, 0)
	return r1
}
`, "", nil, ""},
	{"retbuf.go", `
func retBuf(h uintptr, b *byte) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)
}
`, "", nil, ""},
	// In a function, a var declaration of several names declares the temp in a prelude before itself, as a var
	// of one name does, and keeps the box alive after itself.
	{"fnvarbuf.go", `
func fnVarBuf(h uintptr, b *byte) uintptr {
	var r, _, _ = syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)
	return r
}
`, "", []string{"var ᴋ0 = b;", "var (r, _, _) = syscall.SyscallN(procWriteFile.Addr(), h, (uintptr)ᴋ0, 1, 0, 0);", "System.GC.KeepAlive(ᴋ0);", "return r;"}, ""},
	// Go reads the pointer where the argument stands. After && an earlier operand may change it, so the temp is declared
	// ahead with no read and takes the box at the argument, in a var declaration of several names (CS0103 before the
	// sink, then a read ahead of mutPtr) and in a short variable declaration.
	{"fnandvar.go", `
func both(ok bool) (bool, int) { return ok, 0 }

func mutPtr(p **byte) bool { *p = nil; return true }

func fnAndVar(h uintptr, b *byte) bool {
	var ok, _ = both(mutPtr(&b) && first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) == 6)
	return ok
}
`, "", []string{"var ᴋ0 = false ? b : default;", "(uintptr)(ᴋ0 = b), 1, 0, 0) is var (ᴛ1, ᴛ2, ᴛ3) && first(ᴛ1, ᴛ2, ᴛ3) == 6", "System.GC.KeepAlive(ᴋ0);"}, ""},
	{"fnanddef.go", `
func mutPtr(p **byte) bool { *p = nil; return true }

func fnAndDef(h uintptr, b *byte) bool {
	ok := mutPtr(&b) && first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) == 6
	return ok
}
`, "", []string{"var ᴋ0 = false ? b : default;", "(uintptr)(ᴋ0 = b), 1, 0, 0) is var (ᴛ1, ᴛ2, ᴛ3) && first(ᴛ1, ᴛ2, ᴛ3) == 6", "System.GC.KeepAlive(ᴋ0);"}, ""},
	// A loop condition is evaluated every iteration, so the temp takes the box there every time: declared once ahead of
	// the loop, it read the pointer once.
	{"fnforcond.go", `
func fnForCond(h uintptr, bs []*byte) int {
	n, b := 0, bs[0]
	for n < len(bs)-1 && first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0 {
		n++
		b = bs[n]
	}
	return n
}
`, "", []string{"var ᴋ0 = false ? b : default;", "(uintptr)(ᴋ0 = b), 1, 0, 0) is var", "System.GC.KeepAlive(ᴋ0);"}, ""},
	// A condition whose first-evaluated call spreads its results spills into the loop body, where the temp's declaration
	// runs every iteration, so it reads the box ahead of the call as a statement's first call does.
	{"fnforspill.go", `
func fnForSpill(h uintptr, bs []*byte) int {
	n, b := 0, bs[0]
	for first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0 && n < len(bs)-1 {
		n++
		b = bs[n]
	}
	return n
}
`, "", []string{"for (;;) {", "var ᴋ0 = b;", "(uintptr)ᴋ0, 1, 0, 0);", "System.GC.KeepAlive(ᴋ0);"}, ""},
	// The door reads an OVERLAPPED's temp inside the argument it rewrites, so one read at the argument (here, after an
	// operand that runs first) would be a temp never assigned: it stops.
	{"fnaddov.go", `
func fnAddOv(h syscall.Handle, p *byte, ov *syscall.Overlapped) uintptr {
	r := nextFd() + first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(p)), 1, 0, uintptr(unsafe.Pointer(ov))))
	return r
}
`, "overlapped I/O call, ReadFile: its OVERLAPPED must be read before the call", nil, ""},
	// The left side's index operand runs before the call (bump changes the pointer), so the temp takes the box at the
	// argument; a left side that evaluates nothing does not change that a statement's first call reads ahead.
	{"fnidxlhs.go", `
func bump(p **byte) int { *p = nil; return 0 }

func fnIdxLhs(h uintptr, b *byte, a []uintptr) {
	a[bump(&b)], _, _ = syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)
}
`, "", []string{"var ᴋ0 = false ? b : default;", "(uintptr)(ᴋ0 = b), 1, 0, 0)", "System.GC.KeepAlive(ᴋ0);"}, ""},
	// An if statement's init runs before its condition, so the condition's call is not its statement's first.
	{"fnifinit.go", `
func bump(p **byte) int { *p = nil; return 0 }

func fnIfInit(h uintptr, b *byte) int {
	if n := bump(&b); first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0 {
		return n
	}
	return 1
}
`, "", []string{"var ᴋ0 = false ? b : default;", "(uintptr)(ᴋ0 = b), 1, 0, 0)", "System.GC.KeepAlive(ᴋ0);"}, ""},
	// A function literal in a loop condition declares its temps in its own body, where they read the pointer each time the
	// literal runs: the condition converts as Go runs it (the while, three-clause and && forms).
	{"fnlitcond.go", `
func fnLitCond(b *byte, words [][]byte) int {
	n := 0
	for func() bool { r, _, _ := syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(b))); return r != 0 }() {
		n++
		b = &words[n][0]
	}
	return n
}
`, "", []string{"while (func(", "var ᴋ0 = Ꮡb;", "(uintptr)ᴋ0);", "System.GC.KeepAlive(ᴋ0);", "return r != 0;"}, ""},
	{"fnlitthree.go", `
func fnLitThree(b *byte) int {
	n := 0
	for i := 0; func() bool { r, _, _ := syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(b))); return r != 0 }(); i++ {
		n++
	}
	return n
}
`, "", []string{"for (nint i = 0; func(", "var ᴋ0 = b;", "(uintptr)ᴋ0);", "System.GC.KeepAlive(ᴋ0);", "return r != 0;"}, ""},
	{"fnlitand.go", `
func fnLitAnd(b *byte) int {
	n := 0
	for n < 10 && func() bool { return first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(b)))) != 0 }() {
		n++
	}
	return n
}
`, "", []string{"func(", "var ᴋ0 = b;", "(uintptr)ᴋ0);", "System.GC.KeepAlive(ᴋ0);", "return ᴛ"}, ""},
	// A condition's KeepAlive drains after the first statement converted after it; when that statement is a jump, the
	// KeepAlive goes before it, as a return's does, or it would be unreachable and nothing would hold the box during the
	// call in an optimized build.
	{"fnbrkcond.go", `
func fnBrkCond(b *byte, stop bool) int {
	n := 0
	for n < 10 && first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(b)))) != 0 {
		if stop {
			break
		}
		n++
	}
	return n
}
`, "", []string{"var ᴋ0 = false ? b : default;", "if (stop) {", "System.GC.KeepAlive(ᴋ0);", "break;"}, ""},
	{"fnifbrk.go", `
func fnIfBrk(p *byte) int {
	n := 0
	for {
		if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 {
			break
		}
		n++
	}
	return n
}
`, "", []string{"var ᴋ0 = p;", "if (first(", "System.GC.KeepAlive(ᴋ0);", "break;"}, ""},
	{"fnifcont.go", `
func fnIfCont(p *byte) int {
	n := 0
	for n < 10 {
		n++
		if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 {
			continue
		}
		n++
	}
	return n
}
`, "", []string{"var ᴋ0 = p;", "if (first(", "System.GC.KeepAlive(ᴋ0);", "continue;"}, ""},
	{"fnifgoto.go", `
func fnIfGoto(p *byte) int {
	n := 0
again:
	n++
	if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 && n < 10 {
		goto again
	}
	return n
}
`, "", []string{"var ᴋ0 = p;", "if (first(", "System.GC.KeepAlive(ᴋ0);", "goto again;"}, ""},
	// A labeled break out of the inner loop is a goto to the outer loop's break label.
	{"fnlblbrk.go", `
func fnLblBrk(p *byte) int {
	n := 0
outer:
	for n < 10 {
		for {
			if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 {
				break outer
			}
			n++
		}
	}
	return n
}
`, "", []string{"var ᴋ0 = p;", "if (first(", "System.GC.KeepAlive(ᴋ0);", "goto break_outer;"}, ""},
	// A fallthrough is a flag assignment followed by the next case, so a KeepAlive drained at it is already reachable.
	{"fnfall.go", `
func fnFall(p *byte, x int) int {
	n := 0
	if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 {
		switch x {
		case 1:
			fallthrough
		case 2:
			n++
		}
	}
	return n
}
`, "", []string{"var ᴋ0 = p;", "if (x is 1) {", "System.GC.KeepAlive(ᴋ0);", "fallthrough = true;"}, ""},
	// A case label, evaluated only when the cases before it fail, has no statement before it to declare the temp in.
	{"fnifpanic.go", `
func fnIfPanic(p *byte) {
	if first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(p)))) == 0 {
		panic("empty")
	}
}
`, "", []string{"var ᴋ0 = p;", "if (first(", "System.GC.KeepAlive(ᴋ0);", "throw panic(\"empty\");"}, ""},
	{"fnandpanic.go", `
func fnAndPanic(i int, b *byte) {
	if i >= 0 && first(syscall.SyscallN(procWriteFile.Addr(), uintptr(unsafe.Pointer(b)))) == 0 {
		panic("empty")
	}
}
`, "", []string{"var ᴋ0 = false ? b : default;", "System.GC.KeepAlive(ᴋ0);", "throw panic(\"empty\");"}, ""},
	{"fncasebuf.go", `
func fnCaseBuf(h uintptr, b *byte) int {
	switch {
	case first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0:
		return 1
	}
	return 0
}
`, "WriteFile call here cannot pass a pointer", nil, ""},
	// The index of an increment statement has the statement's own prelude, as that of `+= 1` has.
	{"fnincbuf.go", `
func fnIncBuf(h uintptr, b *byte, a []int) int {
	a[first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0))]++
	return a[0]
}
`, "", []string{
		"var ᴋ0 = false ? b : default;",
		"= syscall.SyscallN(procWriteFile.Addr(), h, (uintptr)(ᴋ0 = b), 1, 0, 0);",
		")]++;",
		"System.GC.KeepAlive(ᴋ0);",
	}, ""},
	// In a for statement's post clause it leaves the header for the end of the body, which holds the pointer alive.
	{"fnpostbuf.go", `
func fnPostBuf(h uintptr, b *byte, a []int) int {
	for i := 0; i < 2; a[first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0))]++ {
		i++
	}
	return a[0]
}
`, "", []string{
		"i++;",
		"var ᴋ0 = false ? b : default;",
		"= syscall.SyscallN(procWriteFile.Addr(), h, (uintptr)(ᴋ0 = b), 1, 0, 0);",
		")]++;",
		"System.GC.KeepAlive(ᴋ0);",
		"return a[0];",
	}, ""},
	// The sink is the declaration's own: a function literal in its initializer does not reach it, so a case label
	// inside the literal still stops.
	{"fnvarlit.go", `
func pair(f func(*byte) int) (uintptr, int) { return 0, f(nil) }

func fnVarLit(h uintptr) uintptr {
	var r, _ = pair(func(b *byte) int {
		switch {
		case first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0:
			return 1
		}
		return 0
	})
	return r
}
`, "WriteFile call here cannot pass a pointer", nil, ""},
	// Nor does a case label after the declaration.
	{"fnvarcase.go", `
func fnVarCase(h uintptr, b *byte) int {
	var r, _, _ = syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)
	switch {
	case first(syscall.SyscallN(procWriteFile.Addr(), r, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0:
		return 1
	}
	return 0
}
`, "WriteFile call here cannot pass a pointer", nil, ""},
	// A function literal in a package-level initializer has its own statements.
	{"pkgfunclit.go", `
var closer = func(h uintptr) uintptr {
	r1, _, _ := syscall.SyscallN(procCloseHandle.Addr(), h)
	return r1
}
`, "", nil, ""},
	// A package-level funnel call the door does not route queues nothing.
	{"pkgread.go", `
var gread, _, _ = syscall.SyscallN(procReadFile.Addr(), fds, 0, 0, 0, 0)
`, "", nil, ""},
	// A case label has no statement before it to declare the OVERLAPPED's temp in.
	{"caselookup.go", `
func cancelInCase(h syscall.Handle, ov *syscall.Overlapped) int {
	switch {
	case h == 0:
		return 2
	case first(syscall.SyscallN(procCancelIoEx.Addr(), uintptr(h), uintptr(unsafe.Pointer(ov)))) != 0:
		return 1
	}
	return 0
}
`, "overlapped I/O call, CancelIoEx: no statement comes before it", nil, ""},
	// A var declaration of several names, in a function, declares it ahead of itself as the := form does.
	{"varread.go", `
func varRead(h syscall.Handle, ov *syscall.Overlapped) uintptr {
	var r, _, _ = syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))
	return r
}
`, "", []string{
		"var ᴋ0 = ov;",
		"var (r, _, _) = syscall.SyscallN(procReadFile.Addr(), (uintptr)h, 0, 0, 0, global::go.golib.GoOverlapped.Submit(ᴋ0, (uintptr)h, default));",
		"System.GC.KeepAlive(ᴋ0);",
		"global::go.golib.GoOverlapped.Submitted(ᴋ0);",
	}, ""},
	// The index of an increment statement reads the pointer at the argument, as that of `+= 1` does, where the door would
	// read it before the call.
	{"incread.go", `
func incRead(h syscall.Handle, ov *syscall.Overlapped, a []int) int {
	a[first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))))]++
	return a[0]
}
`, "overlapped I/O call, ReadFile: its OVERLAPPED must be read before the call, and here it is read at the argument (after && or ||, in a loop condition or inside another expression", nil, ""},
	// A for INIT clause has no statement after it that runs once; the stop renders the note it would have run.
	{"forinit.go", `
func forInit(h syscall.Handle) int {
	n := 0
	for r, _, _ := syscall.SyscallN(procCloseHandle.Addr(), uintptr(h)); r == 0; {
		n++
		break
	}
	return n
}
`, "queues global::go.golib.GoOverlapped.NoteClosed((uintptr)h);", nil, ""},
}

// requireOrderedLines finds the one converted file named name under out and requires each of lines in it,
// in order.
func requireOrderedLines(t *testing.T, out, name string, lines []string) {
	t.Helper()

	var found []string

	_ = filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == name {
			found = append(found, path)
		}

		return nil
	})

	if len(found) != 1 {
		t.Fatalf("want one converted %s under %s, found %v", name, out, found)
	}

	text, err := os.ReadFile(found[0])

	if err != nil {
		t.Fatal(err)
	}

	rest := string(text)

	for _, line := range lines {
		at := strings.Index(rest, line)

		if at < 0 {
			t.Fatalf("%s must hold %q after the lines before it:\n%s", name, line, text)
		}

		rest = rest[at+len(line):]
	}
}

// TestOverlappedDoorStops: each shape the door cannot route stops its file's conversion by name
// (GO2CS2008), never a Submit on handle 0 or an after-call statement on one path only.
// TestLoopCondKeepAliveStopsASingleResultFunnel reaches visitForStmt's assertLoopCondKeepAlive. A funnel with one
// result (darwin's crypto/x509/internal/macos syscall) does not spread its results, so as a loop condition's first call
// it declares its temp ahead of the loop, where the temp would read the pointer once, and the condition does not spill.
// The fixture's own package stands in for that one: the test widens the funnel set to it and restores the set after.
func TestLoopCondKeepAliveStopsASingleResultFunnel(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	const module = "example.com/loopcondfunnel"

	syscallFunnelPackagePaths[module] = true
	t.Cleanup(func() { delete(syscallFunnelPackagePaths, module) })

	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles() })

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module "+module+"\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "unsafe"

// Syscall has macos syscall's shape: one result.
func Syscall(fn, a1 uintptr) uintptr { return 0 }

func count(bs []*byte) int {
	n, p := 0, bs[0]
	for Syscall(1, uintptr(unsafe.Pointer(p))) != 0 && n < len(bs)-1 {
		n++
		p = bs[n]
	}
	return n
}

func main() { println(count([]*byte{new(byte)})) }
`)

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	err := droppedFileError()

	if err == nil || !strings.Contains(err.Error(), "@assertLoopCondKeepAlive") {
		t.Fatalf("a single-result funnel in a loop condition must stop at the loop-condition assertion; got %v", err)
	}
}

func TestOverlappedDoorStops(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	for _, c := range overlappedDoorStops {
		t.Run(c.file, func(t *testing.T) {
			takeDroppedFiles()
			t.Cleanup(func() { takeDroppedFiles() })

			root := t.TempDir()
			appDir := filepath.Join(root, "app")

			writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/overlappeddoorstops\n\ngo 1.23\n")
			mainGo := overlappedDoorStopsMainGo

			if c.main != "" {
				mainGo = c.main
			}

			writeModuleFile(t, filepath.Join(appDir, "main.go"), mainGo)
			imports := "import \"syscall\"\n"

			if strings.Contains(c.source, "unsafe.") {
				imports = "import (\n\t\"syscall\"\n\t\"unsafe\"\n)\n"
			}

			writeModuleFile(t, filepath.Join(appDir, c.file), "package main\n\n"+imports+c.source)

			options := Options{
				goRoot:              goRoot,
				goPath:              build.Default.GOPATH,
				go2csPath:           filepath.Join(root, "out"),
				recurse:             true,
				targetPlatform:      "windows/amd64",
				indentSpaces:        4,
				preferVarDecl:       true,
				useChannelOperators: true,
			}

			build.Default.GOROOT = options.goRoot
			build.Default.GOPATH = options.goPath

			if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
				t.Fatalf("ConvertModule: %v", err)
			}

			err := droppedFileError()

			if err != nil && strings.ContainsRune(err.Error(), 0) {
				t.Errorf("%s: the stop text carries a NUL byte: %q", c.file, err.Error())
			}

			if c.stop == "" {
				if err != nil {
					t.Fatalf("%s must convert: %v", c.file, err)
				}

				if len(c.emits) > 0 {
					requireOrderedLines(t, filepath.Join(root, "out"), strings.TrimSuffix(c.file, ".go")+".cs", c.emits)
				}

				return
			}

			if err == nil {
				t.Fatalf("%s must stop its conversion (%q); no file was dropped", c.file, c.stop)
			}

			if !strings.Contains(err.Error(), c.file+" (.cs): ") || !strings.Contains(err.Error(), c.stop) {
				t.Errorf("%s: the stop must name the call (%q): %v", c.file, c.stop, err)
			}
		})
	}
}
