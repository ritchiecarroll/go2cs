//go:build windows

// WindowsIocpAsyncBufferLifetime guards the LIFETIME half of an overlapped read: the kernel writes the
// OVERLAPPED (its Internal/InternalHigh status words) and the read buffer AFTER the submitting call has
// returned. Go's heap does not move, so Go needs no pin here. This program forces collections and an
// allocation storm between the submit and the completion, then reads the results only through the
// ORIGINAL objects (no container_of), so a buffer that moved while the kernel held its address reads
// back empty here instead of crashing.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

type watch struct {
	ov   syscall.Overlapped
	path string
	buf  []byte
}

var sink [][]byte

func churn() {
	for round := 0; round < 4; round++ {
		for i := 0; i < 20000; i++ {
			sink = append(sink, make([]byte, 64+i%192))
		}

		sink = nil
		runtime.GC()
	}
}

func main() {
	dir, err := os.MkdirTemp("", "iocplifetime")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	port, err := syscall.CreateIoCompletionPort(syscall.InvalidHandle, 0, 0, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.CloseHandle(port)

	name, _ := syscall.UTF16PtrFromString(dir)
	h, err := syscall.CreateFile(name, syscall.FILE_LIST_DIRECTORY,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.CloseHandle(h)

	if _, err := syscall.CreateIoCompletionPort(h, port, 0, 0); err != nil {
		panic(err)
	}

	// Short-lived filler allocated just before w, and dropped before the collections: a
	// compacting collector then slides w down over the freed filler while the kernel holds the
	// address of w.ov. The buffer is allocated on its own, before the filler: an object that
	// sits beside a held buffer stays where it is, which would hide the move.
	buf := make([]byte, 4096)

	var filler [][]byte
	for i := 0; i < 2000; i++ {
		filler = append(filler, make([]byte, 128))
	}

	w := &watch{path: dir, buf: buf}

	filler = nil

	if err := syscall.ReadDirectoryChanges(h, &w.buf[0], uint32(len(w.buf)), false,
		syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, &w.ov, 0); err != nil {
		panic(err)
	}

	// Between the submit and the completion: anything movable moves now.
	churn()

	if err := os.WriteFile(filepath.Join(dir, "lifetime.txt"), []byte("x"), 0o644); err != nil {
		panic(err)
	}

	var n, key uint32
	var ov *syscall.Overlapped

	if err := syscall.GetQueuedCompletionStatus(port, &n, &key, &ov, 5000); err != nil {
		panic(err)
	}

	// Read back ONLY through w: the kernel's writes must have landed in w's own memory.
	fmt.Println("status word written:", uint32(w.ov.InternalHigh) == n && n > 0)

	raw := (*syscall.FileNotifyInformation)(unsafe.Pointer(&w.buf[0]))
	size := int(raw.FileNameLength / 2)
	fmt.Println("name length nonzero:", size > 0)

	if size > 0 && size < len(w.buf)/2 {
		chars := unsafe.Slice(&raw.FileName, size)
		fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars))
	} else {
		fmt.Println("event: none")
	}
}
