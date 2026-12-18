//go:build windows

// WindowsIocpContainerOf guards the IOCP container_of round trip that github.com/fsnotify/fsnotify's
// windows backend is built on: an OVERLAPPED embedded FIRST in a Go struct is handed to the kernel by
// address (ReadDirectoryChanges), the kernel hands the same address back through the completion port
// (GetQueuedCompletionStatus), and the struct is recovered from it by `(*watch)(unsafe.Pointer(ov))`.
// The struct holds managed references (a pointer, a string, a map and a slice), so the recovered
// pointer must name the SAME Go object, not a reading of its bytes.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

type inode struct {
	handle syscall.Handle
}

type watch struct {
	ov    syscall.Overlapped
	ino   *inode
	path  string
	names map[string]uint64
	buf   []byte
}

func main() {
	dir, err := os.MkdirTemp("", "iocpcontainerof")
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

	w := &watch{ino: &inode{handle: h}, path: dir, names: map[string]uint64{"a.txt": 7}, buf: make([]byte, 4096)}

	if err := syscall.ReadDirectoryChanges(h, &w.buf[0], uint32(len(w.buf)), false,
		syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, &w.ov, 0); err != nil {
		panic(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		panic(err)
	}

	var n, key uint32
	var ov *syscall.Overlapped

	if err := syscall.GetQueuedCompletionStatus(port, &n, &key, &ov, 5000); err != nil {
		panic(err)
	}

	// The container_of: ov is the address of w.ov, the first field of w.
	got := (*watch)(unsafe.Pointer(ov))

	fmt.Println("same watch:", got == w)
	fmt.Println("path kept:", got.path == dir)
	fmt.Println("names kept:", got.names["a.txt"])
	fmt.Println("handle kept:", got.ino.handle == h)

	raw := (*syscall.FileNotifyInformation)(unsafe.Pointer(&got.buf[0]))
	size := int(raw.FileNameLength / 2)
	chars := unsafe.Slice(&raw.FileName, size)
	fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars))
	fmt.Println("bytes reported:", n > 0)
}
