//go:build windows

// WindowsIocpRearmUnderCancel guards the re-arm github.com/fsnotify/fsnotify's windows backend does
// when a second path under one watched directory is added (startRead): CancelIo on the handle, then
// ReadDirectoryChanges again on the SAME OVERLAPPED, before the first read's aborted packet has
// been dequeued. The port then delivers two packets for one OVERLAPPED address: the aborted first
// read and the second read's event. Both must resolve to the same watch, and the second read's
// buffer must still be held when its event arrives.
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

func submit(h syscall.Handle, w *watch) {
	if err := syscall.ReadDirectoryChanges(h, &w.buf[0], uint32(len(w.buf)), false,
		syscall.FILE_NOTIFY_CHANGE_FILE_NAME, nil, &w.ov, 0); err != nil {
		panic(err)
	}
}

func main() {
	dir, err := os.MkdirTemp("", "iocprearm")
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
	defer func() {
		if h != syscall.InvalidHandle {
			syscall.CloseHandle(h)
		}
	}()

	if _, err := syscall.CreateIoCompletionPort(h, port, 0, 0); err != nil {
		panic(err)
	}

	w := &watch{path: dir, buf: make([]byte, 4096)}

	submit(h, w)

	// The re-arm: cancel, and submit again on the same OVERLAPPED without dequeuing first.
	if err := syscall.CancelIo(h); err != nil {
		panic(err)
	}
	submit(h, w)

	if err := os.WriteFile(filepath.Join(dir, "rearm.txt"), []byte("x"), 0o644); err != nil {
		panic(err)
	}

	aborted, events := 0, 0

	for i := 0; i < 2; i++ {
		var n, key uint32
		var ov *syscall.Overlapped

		err := syscall.GetQueuedCompletionStatus(port, &n, &key, &ov, 5000)
		if ov == nil {
			panic(fmt.Sprint("no packet: ", err))
		}

		got := (*watch)(unsafe.Pointer(ov))
		fmt.Println("packet", i+1, "same watch:", got == w, "path kept:", got.path == dir)

		if err == syscall.ERROR_OPERATION_ABORTED {
			aborted++
			continue
		}
		if err != nil {
			panic(err)
		}

		raw := (*syscall.FileNotifyInformation)(unsafe.Pointer(&got.buf[0]))
		chars := unsafe.Slice(&raw.FileName, int(raw.FileNameLength/2))
		fmt.Println("event:", raw.Action == syscall.FILE_ACTION_ADDED, syscall.UTF16ToString(chars))
		events++
	}

	fmt.Println("aborted:", aborted, "events:", events)

	// Remove (fsnotify remWatch): re-arm, then cancel, close the handle and drop the watch with the
	// aborted packet still queued. Only the packet's status is read here: Go hands back the dropped
	// watch's address, which no Go code may use once the watch is gone.
	submit(h, w)

	if err := syscall.CancelIo(h); err != nil {
		panic(err)
	}

	syscall.CloseHandle(h)
	h = syscall.InvalidHandle
	w = nil
	runtime.GC()
	runtime.GC()

	var n, key uint32
	var ov *syscall.Overlapped

	err = syscall.GetQueuedCompletionStatus(port, &n, &key, &ov, 5000)
	fmt.Println("remove: aborted packet dequeued:", err == syscall.ERROR_OPERATION_ABORTED)
}
