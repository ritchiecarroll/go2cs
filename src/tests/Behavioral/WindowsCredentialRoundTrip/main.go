// WindowsCredentialRoundTrip stores one entry in the credential store of Windows, reads it back by CredReadW and by
// CredEnumerateW, compares each field and removes it. The calls are those of github.com/danieljoos/wincred: a Go struct whose
// pointer fields Windows reads, and structs that Windows allocated.
//
// It writes to the store of the account that runs it, so it does so only on a hosted runner (GITHUB_ACTIONS). Anywhere else it
// prints one line and ends. The entry has a name of its own, lasts for the session at most, and is removed.

//go:build windows

package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	typeGeneric    = 1
	persistSession = 1
	errNotFound    = syscall.Errno(1168)
)

// credential is Windows' CREDENTIALW, attribute its CREDENTIAL_ATTRIBUTEW.
type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         *attribute
	TargetAlias        *uint16
	UserName           *uint16
}

type attribute struct {
	Keyword   *uint16
	Flags     uint32
	ValueSize uint32
	Value     *byte
}

var (
	advapi        = syscall.NewLazyDLL("advapi32.dll")
	credWrite     = advapi.NewProc("CredWriteW")
	credRead      = advapi.NewProc("CredReadW")
	credEnumerate = advapi.NewProc("CredEnumerateW")
	credDelete    = advapi.NewProc("CredDeleteW")
	credFree      = advapi.NewProc("CredFree")
)

// entry is a credential in Go's memory.
type entry struct {
	name, user, comment, alias string
	blob                       []byte
	persist, attributes        uint32
	written                    bool
}

func wide(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)

	if err != nil {
		panic(err)
	}

	return p
}

func narrow(p *uint16) string {
	if p == nil {
		return ""
	}

	var units []uint16

	for at := unsafe.Pointer(p); *(*uint16)(at) != 0; at = unsafe.Add(at, 2) {
		units = append(units, *(*uint16)(at))
	}

	return syscall.UTF16ToString(units)
}

func copied(p *byte, n uint32) []byte {
	if p == nil || n == 0 {
		return []byte{}
	}

	b := make([]byte, n)
	copy(b, *(*[]byte)(unsafe.Pointer(&reflect.SliceHeader{Data: uintptr(unsafe.Pointer(p)), Len: int(n), Cap: int(n)})))
	return b
}

func fromWindows(c *credential) entry {
	return entry{
		name: narrow(c.TargetName), user: narrow(c.UserName), comment: narrow(c.Comment), alias: narrow(c.TargetAlias),
		blob: copied(c.CredentialBlob, c.CredentialBlobSize), persist: c.Persist, attributes: c.AttributeCount,
		written: c.LastWritten.Nanoseconds() > 0,
	}
}

func write(e entry) error {
	c := new(credential)
	c.Type = typeGeneric
	c.TargetName = wide(e.name)
	c.Comment = wide(e.comment)
	c.LastWritten = syscall.NsecToFiletime(time.Now().UnixNano())
	c.CredentialBlobSize = uint32(len(e.blob))
	c.CredentialBlob = &e.blob[0]
	c.Persist = e.persist
	c.TargetAlias = wide(e.alias)
	c.UserName = wide(e.user)

	ok, _, err := credWrite.Call(uintptr(unsafe.Pointer(c)), 0)
	runtime.KeepAlive(c)

	if ok == 0 {
		return err
	}

	return nil
}

func read(name string) (entry, error) {
	var c *credential
	ok, _, err := syscall.SyscallN(credRead.Addr(), uintptr(unsafe.Pointer(wide(name))), typeGeneric, 0, uintptr(unsafe.Pointer(&c)))

	if ok == 0 {
		return entry{}, err
	}

	defer credFree.Call(uintptr(unsafe.Pointer(c)))
	return fromWindows(c), nil
}

// enumerate lists the entries that match filter. It reads the list of addresses that Windows allocated word by word, or, with
// asSlice, as wincred does: as a []*credential over it.
func enumerate(filter string, asSlice bool) ([]entry, error) {
	var count uint32
	var list uintptr
	ok, _, err := syscall.SyscallN(credEnumerate.Addr(), uintptr(unsafe.Pointer(wide(filter))), 0, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&list)))

	if ok == 0 {
		return nil, err
	}

	defer credFree.Call(list)
	var entries []entry

	if asSlice {
		for _, c := range *(*[]*credential)(unsafe.Pointer(&reflect.SliceHeader{Data: list, Len: int(count), Cap: int(count)})) {
			entries = append(entries, fromWindows(c))
		}

		return entries, nil
	}

	for i := uintptr(0); i < uintptr(count); i++ {
		at := *(*uintptr)(unsafe.Pointer(list + i*unsafe.Sizeof(list)))
		entries = append(entries, fromWindows((*credential)(unsafe.Pointer(at))))
	}

	return entries, nil
}

// listedOrRefused reports whether wincred's form of the list gives the one entry, or panics with a text that names the refusal,
// which the converted program does (issue 107). Go always gives the entry.
func listedOrRefused(want entry) (good bool) {
	defer func() {
		if r := recover(); r != nil {
			text := fmt.Sprint(r)
			good = strings.Contains(text, "cannot alias native memory") || strings.Contains(text, "cannot read native memory as")
		}
	}()

	list, err := enumerate(want.name+"*", true)
	return err == nil && len(list) == 1 && list[0].name == want.name && string(list[0].blob) == string(want.blob)
}

func remove(name string) error {
	ok, _, err := credDelete.Call(uintptr(unsafe.Pointer(wide(name))), typeGeneric, 0)

	if ok == 0 {
		return err
	}

	return nil
}

func compare(form string, got, want entry) {
	fmt.Println(form, "name", got.name == want.name, "user", got.user, "comment", got.comment, "alias", got.alias == "")
	fmt.Printf("%s blob %q persist %d attributes %d written %t\n", form, got.blob, got.persist, got.attributes, got.written)
}

func main() {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		fmt.Println("not a hosted runner: the credential store was not touched")
		return
	}

	want := entry{
		name: fmt.Sprintf("go2cs-test-107-%d", time.Now().UnixNano()), user: "a test user", comment: "written by a test of go2cs",
		blob: []byte("only a test \x00\xff"), persist: persistSession,
	}

	_, err := read(want.name)
	fmt.Println("absent before:", err == errNotFound)

	if err := write(want); err != nil {
		fmt.Println("write:", err)
		os.Exit(1)
	}

	defer func() {
		fmt.Println("delete:", remove(want.name))
		_, err := read(want.name)
		fmt.Println("absent after:", err == errNotFound)
		_, err = enumerate(want.name+"*", false)
		fmt.Println("none listed after:", err == errNotFound)
	}()

	got, err := read(want.name)
	fmt.Println("read:", err)
	compare("read", got, want)

	list, err := enumerate(want.name+"*", false)
	fmt.Println("listed:", len(list), err)

	for _, got := range list {
		compare("listed", got, want)
	}

	fmt.Println("listed or refused:", listedOrRefused(want))
}
