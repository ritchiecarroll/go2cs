// WindowsForeignStructFields guards the pointer fields of a struct that a Windows call allocated: `var p *T`,
// `proc.Call(…, uintptr(unsafe.Pointer(&p)))`, and then `p.Name` for a Name of type *uint16. In that memory the field is an
// address, where the C# struct holds a reference. A read answers a pointer to the address. A store must reach the memory or
// panic by name, and never be lost: each form in which a program can store has its line here.
//
// The struct stands in for a CREDENTIALW. fill builds it in the process heap, and RtlMoveMemory stores its address in the
// variable, as CredReadW does.
//
// "stored" lines print true when the memory holds the new value. "kept" lines print true when it does, or when the store
// panicked with a text that names it; Go always stores.

//go:build windows

package main

import (
	"fmt"
	"reflect"
	"strings"
	"syscall"
	"unsafe"
)

type attribute struct {
	Keyword *uint16
	Size    uint32
	Value   *byte
	Next    *attribute
}

type credential struct {
	Flags     uint32
	Name      *uint16
	Written   syscall.Filetime
	BlobSize  uint32
	Blob      *byte
	Count     uint32
	Attribute *attribute
	User      *uint16
	Raw       unsafe.Pointer
}

type named struct{ Name *uint16 }

// record holds pointers in an embedded struct and in a struct of its own.
type record struct {
	User *uint16
	named
	Sub named
}

type holder struct {
	n    int
	cred *credential
}

var (
	kernel  = syscall.NewLazyDLL("kernel32.dll")
	getHeap = kernel.NewProc("GetProcessHeap")
	alloc   = kernel.NewProc("HeapAlloc")
	move    = kernel.NewProc("RtlMoveMemory")
)

func bytes(n uintptr) uintptr {
	heap, _, _ := getHeap.Call()
	address, _, _ := alloc.Call(heap, 8, n)
	return address
}

func word(at uintptr) *uintptr    { return (*uintptr)(unsafe.Pointer(at)) }
func number(at uintptr) *uint32   { return (*uint32)(unsafe.Pointer(at)) }
func letter(c uint16) (a uintptr) { a = bytes(4); *(*uint16)(unsafe.Pointer(a)) = c; return a }

// fill returns the variable's struct: Name "n", User "u", a blob of two bytes and two linked attributes.
func fill() *credential {
	var layout credential
	var item attribute

	m := bytes(unsafe.Sizeof(layout))
	*number(m) = 7
	*word(m + unsafe.Offsetof(layout.Name)) = letter('n')
	*number(m + unsafe.Offsetof(layout.Written)) = 10
	*number(m + unsafe.Offsetof(layout.BlobSize)) = 2
	*word(m + unsafe.Offsetof(layout.Blob)) = letter('b')
	*word(m + unsafe.Offsetof(layout.User)) = letter('u')
	*word(m + unsafe.Offsetof(layout.Raw)) = m

	first, second := bytes(unsafe.Sizeof(item)), bytes(unsafe.Sizeof(item))
	*word(m + unsafe.Offsetof(layout.Attribute)) = first
	*word(first) = letter('k')
	*number(first + unsafe.Offsetof(item.Size)) = 3
	*word(first + unsafe.Offsetof(item.Next)) = second
	*word(second) = letter('l')

	var p *credential
	move.Call(uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&m)), 8)
	return p
}

func fillRecord() *record {
	m := bytes(24)
	*word(m), *word(m + 8), *word(m + 16) = letter('u'), letter('n'), letter('s')

	var p *record
	move.Call(uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&m)), 8)
	return p
}

// refused reports whether f panicked with a text that names the refusal.
func refused(f func()) (named bool) {
	defer func() {
		if r := recover(); r != nil {
			message := fmt.Sprint(r)
			named = strings.Contains(message, "is refused") || strings.Contains(message, "cannot read native memory as") || strings.Contains(message, "holds a managed reference")
		}
	}()
	f()
	return false
}

func text(p *uint16) string {
	if p == nil {
		return "nil"
	}
	return string(rune(*p))
}

func blob(p *byte, n uint32) []byte {
	b := make([]byte, n)
	copy(b, *(*[]byte)(unsafe.Pointer(&reflect.SliceHeader{Data: uintptr(unsafe.Pointer(p)), Len: int(n), Cap: int(n)})))
	return b
}

// attributes is wincred's own view of a credential's list, here of a credential with none.
func attributes(p *credential) int {
	list := *(*[]attribute)(unsafe.Pointer(&reflect.SliceHeader{Data: uintptr(unsafe.Pointer(p.Attribute)), Len: int(p.Count), Cap: int(p.Count)}))
	n := 0
	for range list {
		n++
	}
	return n
}

func names(p *credential) string          { return text(p.Name) + text(p.User) }
func (p *credential) name() string        { return text(p.Name) }
func clearName(p *credential)             { p.Name = nil }
func setName(p *credential, q *uint16)    { p.Name = q }
func setHeld(h *holder, q *uint16)        { h.cred.Name = q }
func storeThrough(at **uint16, q *uint16) { *at = q }

// stored runs a store that both sides carry out.
func stored(form, want string, store func(p *credential)) {
	p := fill()
	store(p)
	fmt.Println("stored", form, names(p) == want, p.Flags, p.BlobSize)
}

// kept runs a store that the converted program may refuse by name.
func kept(form, want string, store func(p *credential)) {
	p := fill()
	if refused(func() { store(p) }) {
		fmt.Println("kept", form, names(p) == "nu")
	} else {
		fmt.Println("kept", form, names(p) == want)
	}
}

func main() {
	p := fill()
	fmt.Println(p.Flags, text(p.Name), text(p.User), p.Written.LowDateTime, blob(p.Blob, p.BlobSize), p.Raw == unsafe.Pointer(p))
	fmt.Println(names(p), p.name(), p.Name == p.Name, p.Name == p.User, p.Name != nil, attributes(p))

	for a := p.Attribute; a != nil; a = a.Next {
		fmt.Println(text(a.Keyword), a.Size, a.Value == nil)
	}

	c := *p
	c.Name = nil
	fmt.Println(names(&c), names(p), c.Flags)

	stored("nil", "nilu", func(p *credential) { p.Name = nil })
	stored("parameter", "nilu", clearName)
	stored("own pointer", "uu", func(p *credential) { p.Name = p.User })
	stored("swap", "un", func(p *credential) { p.Name, p.User = p.User, p.Name })
	stored("two results", "uu", func(p *credential) {
		f := func() (*uint16, error) { return p.User, nil }
		p.Name, _ = f()
	})
	stored("range", "uu", func(p *credential) {
		for _, p.Name = range []*uint16{nil, p.User} {
		}
	})
	stored("a holder's", "uu", func(p *credential) { h := &holder{cred: p}; setHeld(h, h.cred.User) })
	stored("literal", "nilu", func(p *credential) { func() { p.Name = nil }() })
	stored("field named Value", "nu", func(p *credential) { p.Attribute.Size = 0; p.Attribute = p.Attribute.Next })
	stored("raw", "nu", func(p *credential) { p.Raw = nil; p.Flags++; p.BlobSize -= 1 })

	x, _ := syscall.UTF16PtrFromString("x")
	kept("Go pointer", "xu", func(p *credential) { setName(p, x) })
	kept("address", "nilu", func(p *credential) { q := &p.Name; *q = nil })
	kept("address argument", "uu", func(p *credential) { storeThrough(&p.Name, p.User) })
	kept("Value", "uu", func(p *credential) {
		p.Attribute.Value = (*byte)(unsafe.Pointer(p.User))
		p.Name = (*uint16)(unsafe.Pointer(p.Attribute.Value))
	})
	kept("whole struct", "nilnil", func(p *credential) { *p = credential{Flags: 1} })

	for _, sub := range []bool{false, true} {
		p := fillRecord()
		done := false
		no := refused(func() {
			if sub {
				p.Sub.Name = p.User
				done = text(p.Sub.Name) == "u"
			} else {
				p.Name = p.User
				done = text(p.Name) == "u"
			}
		})
		fmt.Println("kept in a struct inside", text(p.User), done || no)
	}

	// The same type in Go memory takes every store.
	g := &credential{Name: x, Flags: 1}
	g.User, g.Name = g.Name, g.User
	fmt.Println(names(g))
	setName(g, x)
	storeThrough(&g.User, nil)
	fmt.Println(names(g), g.name())
	*g = credential{User: x}
	fmt.Println(names(g), g.Flags, g.Attribute == nil)
}
