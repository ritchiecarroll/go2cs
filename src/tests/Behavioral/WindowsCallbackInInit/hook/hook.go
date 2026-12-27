//go:build windows

// Package hook makes a Windows callback in its init function.
package hook

import "syscall"

// Order lists what initialized, in order.
var Order []string

// Made is the callback that init made.
var Made uintptr

var enumerate = syscall.NewLazyDLL("kernel32.dll").NewProc("EnumSystemLocalesW")

var calls int

func init() {
	Count("hook's init")
	Made = Make()
}

// Make returns the callback of seen.
func Make() uintptr {
	return syscall.NewCallback(seen)
}

func seen(name uintptr) uintptr {
	if name != 0 {
		calls++
	}

	return 0
}

// Call has Windows call Made, which asks for no more, and returns how many calls there were.
func Call() int {
	enumerate.Call(Made, 1)
	return calls
}

// Count adds name to Order and returns its length.
func Count(name string) int {
	Order = append(Order, name)
	return len(Order)
}
