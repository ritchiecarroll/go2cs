//go:build windows

// WindowsIocpTwoOverlappeds guards two OVERLAPPEDs that share one allocation: the first fields of two
// elements of one slice, each in flight on its own directory handle through one completion port. Each
// packet must resolve to its OWN element, so a pair keyed by the allocation and the field alone (one
// record for both) is told apart from a pair keyed by the element.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"unsafe"
)

type op struct {
	ov   syscall.Overlapped
	name string
	buf  []byte
}

func main() {
	port, err := syscall.CreateIoCompletionPort(syscall.InvalidHandle, 0, 0, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.CloseHandle(port)

	ops := make([]op, 2)
	dirs := make([]string, 2)

	for i := range ops {
		dir, err := os.MkdirTemp("", "iocptwo")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		dirs[i] = dir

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

		ops[i] = op{name: fmt.Sprint("op", i), buf: make([]byte, 4096)}

		if err := syscall.ReadDirectoryChanges(h, &ops[i].buf[0], uint32(len(ops[i].buf)), false,
			syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, &ops[i].ov, 0); err != nil {
			panic(err)
		}
	}

	for i := range ops {
		file := fmt.Sprint("file", i, ".txt")
		if err := os.WriteFile(filepath.Join(dirs[i], file), []byte("x"), 0o644); err != nil {
			panic(err)
		}
	}

	var lines []string

	for i := 0; i < 2; i++ {
		var n, key uint32
		var ov *syscall.Overlapped

		if err := syscall.GetQueuedCompletionStatus(port, &n, &key, &ov, 5000); err != nil {
			panic(err)
		}

		got := (*op)(unsafe.Pointer(ov))
		index := -1
		for j := range ops {
			if got == &ops[j] {
				index = j
			}
		}

		raw := (*syscall.FileNotifyInformation)(unsafe.Pointer(&got.buf[0]))
		chars := unsafe.Slice(&raw.FileName, int(raw.FileNameLength/2))
		lines = append(lines, fmt.Sprint("element ", index, " ", got.name, " event ", syscall.UTF16ToString(chars)))
	}

	sort.Strings(lines)
	for _, line := range lines {
		fmt.Println(line)
	}
}
