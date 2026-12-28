//go:build linux

// FieldNumberSyscalls: what the kernel is handed for the address of a number field beside a reference. The field's number is its
// place in the variable (FieldNumberPlaces), which is not where its bytes are, so each way to the kernel has to hand over the
// address: an argument, a pointer inside a struct, a slice over the field, a number moved from another field, a number kept. The
// futex shows that it is the field's own memory and not a copy.
package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type pair struct{ sec, nsec int64 }

type T struct {
	s    string
	word uint32
	b    [1]byte
	n    int32
	size uint32
	ts   pair
	r    uint64
	next *T
	c    byte
	stat inner
}

type inner struct {
	name string
	val  int32
	last uint16
}

type iovec struct {
	base *byte
	len  uint64
}

const (
	futexWait = 128
	futexWake = 129
	fionread  = 0x541B
)

func churn() {
	var keep [][]byte
	for i := 0; i < 200; i++ {
		keep = append(keep, make([]byte, 4096))
	}
	runtime.GC()
	runtime.KeepAlive(keep)
}

func call(name string, trap, a, b, c uintptr) uintptr {
	r, _, e := syscall.Syscall(trap, a, b, c)
	if e != 0 {
		fmt.Println(name, e)
	}
	return r
}

func doors(title string, t *T) {
	// read into a byte field, write from one
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		panic(err)
	}
	t.c = 'q'
	fmt.Println(title, "write", call("write", syscall.SYS_WRITE, uintptr(p[1]), uintptr(unsafe.Pointer(&t.c)), 1))
	fmt.Println(title, "ioctl", call("ioctl", syscall.SYS_IOCTL, uintptr(p[0]), fionread, uintptr(unsafe.Pointer(&t.n))), t.n)
	t.c = 0
	fmt.Println(title, "read", call("read", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&t.c)), 1), string(t.c))

	// a struct field the kernel fills, whole, and its second word alone
	call("clock", syscall.SYS_CLOCK_GETTIME, 0, uintptr(unsafe.Pointer(&t.ts)), 0)
	d := time.Now().Unix() - t.ts.sec
	fmt.Println(title, "clock", d >= 0 && d < 5, t.ts.nsec >= 0)

	// two pointers in one call, and the value the kernel reads and writes
	t.size = 4
	t.n = -1
	s, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		panic(err)
	}
	_, _, e := syscall.Syscall6(syscall.SYS_GETSOCKOPT, uintptr(s), syscall.SOL_SOCKET, syscall.SO_TYPE, uintptr(unsafe.Pointer(&t.n)), uintptr(unsafe.Pointer(&t.size)), 0)
	fmt.Println(title, "getsockopt", e, t.n, t.size)
	t.stat.val = 1
	_, _, e = syscall.RawSyscall6(syscall.SYS_SETSOCKOPT, uintptr(s), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, uintptr(unsafe.Pointer(&t.stat.val)), 4, 0)
	got, _ := syscall.GetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_REUSEADDR)
	fmt.Println(title, "setsockopt", e, got)
	syscall.Close(s)

	// a pointer to a field inside a struct the kernel reads
	t.c = 'v'
	io := [2]iovec{{&t.c, 1}, {(*byte)(unsafe.Pointer(&t.word)), 4}}
	atomic.StoreUint32(&t.word, 0x64636261)
	fmt.Println(title, "writev", call("writev", syscall.SYS_WRITEV, uintptr(p[1]), uintptr(unsafe.Pointer(&io[0])), 2))
	buf := make([]byte, 5)
	syscall.Read(p[0], buf)
	fmt.Println(title, "writev", string(buf))
	one := &iovec{&t.c, 1}
	syscall.Write(p[1], []byte("w"))
	fmt.Println(title, "readv", call("readv", syscall.SYS_READV, uintptr(p[0]), uintptr(unsafe.Pointer(one)), 1), string(t.c))

	// a word two threads and the kernel share
	atomic.StoreUint32(&t.word, 0)
	done := make(chan uintptr)
	go func() {
		for atomic.LoadUint32(&t.word) == 0 {
			syscall.Syscall6(syscall.SYS_FUTEX, uintptr(unsafe.Pointer(&t.word)), futexWait, 0, 0, 0, 0)
		}
		done <- 1
	}()
	time.Sleep(20 * time.Millisecond)
	churn()
	atomic.StoreUint32(&t.word, 1)
	for woken := uintptr(0); woken == 0; {
		woken, _, _ = syscall.Syscall(syscall.SYS_FUTEX, uintptr(unsafe.Pointer(&t.word)), futexWake, 1)
		if woken == 0 {
			select {
			case <-done:
				fmt.Println(title, "futex done")
				goto next
			default:
			}
		}
	}
	<-done
	fmt.Println(title, "futex done")
next:

	// a moved number, and one a third package keeps
	t.n = 0
	word := uintptr(unsafe.Pointer(&t.word)) + unsafe.Offsetof(t.n) - unsafe.Offsetof(t.word)
	syscall.Write(p[1], []byte("abcd"))
	fmt.Println(title, "moved", call("read", syscall.SYS_READ, uintptr(p[0]), word, 4), t.n)
	runtime.KeepAlive(t)

	// pinned: the address may be kept
	var pin runtime.Pinner
	pin.Pin(t)
	n := uintptr(unsafe.Pointer(&t.n))
	churn()
	syscall.Write(p[1], []byte("efgh"))
	fmt.Println(title, "pinned", call("read", syscall.SYS_READ, uintptr(p[0]), n, 4), t.n)
	pin.Unpin()

	// a slice over the field, through the library's own calls
	t.r = 0
	syscall.Write(p[1], []byte("12345678"))
	m, err := syscall.Read(p[0], unsafe.Slice((*byte)(unsafe.Pointer(&t.r)), 8)[1:7])
	fmt.Printf("%s slice %d %v %x\n", title, m, err, t.r)
	syscall.Read(p[0], unsafe.Slice((*byte)(unsafe.Pointer(&t.n)), 4)[2:])
	fmt.Printf("%s slice %x\n", title, t.n)
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		panic(err)
	}
	atomic.StoreUint32(&t.word, 0x64636261)
	m, err = syscall.SendmsgN(pair[0], unsafe.Slice((*byte)(unsafe.Pointer(&t.word)), 4), nil, nil, 0)
	fmt.Println(title, "sendmsg", m, err)
	m, _, _, _, err = syscall.Recvmsg(pair[1], unsafe.Slice((*byte)(unsafe.Pointer(&t.size)), 4)[1:], nil, 0)
	fmt.Printf("%s recvmsg %d %v %x\n", title, m, err, t.size)
	f := os.NewFile(uintptr(pair[0]), "pair")
	m, err = f.Write(unsafe.Slice((*byte)(unsafe.Pointer(&t.word)), 4)[2:])
	fmt.Println(title, "file", m, err)
	m, _, err = syscall.Recvfrom(pair[1], unsafe.Slice((*byte)(unsafe.Pointer(&t.ts.nsec)), 8)[:3], 0)
	fmt.Printf("%s recvfrom %d %v %x\n", title, m, err, uint64(t.ts.nsec)&0xffffff)
	f.Close()
	syscall.Close(pair[1])

	// reflect and unsafe over the bare number
	q := reflect.NewAt(reflect.TypeOf(int32(0)), unsafe.Pointer(uintptr(unsafe.Pointer(&t.n))))
	q.Elem().SetInt(77)
	reflect.NewAt(reflect.TypeOf(uint16(0)), unsafe.Pointer(uintptr(unsafe.Pointer(t))+unsafe.Offsetof(t.stat)+unsafe.Offsetof(t.stat.last))).Elem().SetUint(78)
	fmt.Println(title, "reflect", t.n, t.stat.last)
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.n)))), 4)
	copy(bytes, "\x01\x02\x03")
	fmt.Println(title, "slice", t.n, unsafe.String((*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.c)))), 1))

	// what the kernel refuses stays refused, by the kernel
	syscall.Write(p[1], []byte("i"))
	_, _, e = syscall.Syscall(syscall.SYS_READ, uintptr(p[0]), 8, 1)
	fmt.Println(title, "fault", e)
	syscall.Close(p[0])
	syscall.Close(p[1])
}

// A number field that comes first has the number of the variable.
type first struct {
	n    int32
	last int32
	name string
}

type firstPlain struct {
	n    int32
	last int32
	next *firstPlain
}

func firsts() {
	var p [2]int
	syscall.Pipe(p[:])
	a, b := &first{name: "a"}, &firstPlain{}
	b.next = b
	syscall.Write(p[1], []byte("abcdefghijklmnop"))
	call("first", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&a.n)), 4)
	call("first", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&b.n)), 4)
	fmt.Printf("first %x %x\n", a.n, b.n)
	na, nb := uintptr(unsafe.Pointer(&a.n)), uintptr(unsafe.Pointer(&b.n))
	var other [16]first
	sum := uintptr(0)
	for i := range other {
		sum += uintptr(unsafe.Pointer(&other[i])) - uintptr(unsafe.Pointer(&other[0]))
	}
	call("first", syscall.SYS_READ, uintptr(p[0]), na, 4)
	call("first", syscall.SYS_READ, uintptr(p[0]), nb, 4)
	fmt.Printf("first %x %x %d\n", a.n, b.n, sum)
	_, _, e := syscall.Syscall(syscall.SYS_FCNTL, uintptr(p[0]), syscall.F_GETFL, 0)
	fmt.Println("first", e, a.name, b.next == b, a.last, b.last)

	// a word of numbers that atomics share with pointers
	var ap atomic.Pointer[int32]
	ap.Store(&a.n)
	fmt.Println("atomic", ap.Load() == &a.n, ap.CompareAndSwap(&a.n, &b.n), ap.Swap(&a.last) == &b.n, ap.CompareAndSwap(&a.n, nil))
	var up unsafe.Pointer
	atomic.StorePointer(&up, unsafe.Pointer(&a.last))
	fmt.Println("atomic", atomic.LoadPointer(&up) == unsafe.Pointer(&a.last), atomic.CompareAndSwapPointer(&up, unsafe.Pointer(&a.last), unsafe.Pointer(&b.last)), (*int32)(up) == &b.last)
	word := uintptr(unsafe.Pointer(&a.last))
	atomic.CompareAndSwapUintptr(&word, uintptr(unsafe.Pointer(&a.last)), uintptr(unsafe.Pointer(&b.last)))
	*(*int32)(unsafe.Pointer(word)) = 5
	fmt.Println("atomic", b.last, a.last)
}

// An array field whose elements hold arrays themselves: its number and its elements' are places too.
type packet struct {
	name string
	rows [2]struct {
		id   uint32
		data [12]byte
	}
	tail int64
}

func rows() {
	var p [2]int
	syscall.Pipe(p[:])
	k := &packet{name: "k"}
	syscall.Write(p[1], []byte("abcdefghijklmnopqrstuvwxyzABCDEF"))
	fmt.Println("rows", call("rows", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&k.rows)), 8), k.rows)
	fmt.Println("rows", call("rows", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&k.rows[1])), 16), k.rows)
	fmt.Println("rows", call("rows", syscall.SYS_READ, uintptr(p[0]), uintptr(unsafe.Pointer(&k.rows[0].data)), 2), k.rows[0].data)
	word := uintptr(unsafe.Pointer(&k.rows[1].data[8]))
	fmt.Println("rows", call("rows", syscall.SYS_READ, uintptr(p[0]), word, 4), k.rows[1].data)
	io := [2]iovec{{(*byte)(unsafe.Pointer(&k.rows[1])), 1}, {&k.rows[1].data[8], 4}}
	fmt.Println("rows", call("rows", syscall.SYS_WRITEV, uintptr(p[1]), uintptr(unsafe.Pointer(&io[0])), 2))
	buf := make([]byte, 7)
	syscall.Read(p[0], buf)
	fmt.Println("rows", string(buf), k.name, k.tail)
	syscall.Close(p[0])
	syscall.Close(p[1])
}

func main() {
	firsts()
	rows()
	doors("new", &T{s: strings.Repeat("s", 3)})
	var t T
	doors("var", &t)
	ts := make([]T, 3)
	doors("element", &ts[1])
	fmt.Println(ts[0], ts[2])
}
