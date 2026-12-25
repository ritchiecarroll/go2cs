package gk

import "runtime"

type TableEntry struct {
	Desc any
	Line int
	Args []any
}

func Entry(desc any, args ...any) TableEntry {
	_, _, l, _ := runtime.Caller(1)
	return TableEntry{Desc: desc, Args: args, Line: l}
}

func Plain(desc string) TableEntry {
	_, _, l, _ := runtime.Caller(1)
	return TableEntry{Desc: desc, Line: l}
}

func Table(name string, args ...any) bool {
	print(name)
	for _, a := range args {
		if e, ok := a.(TableEntry); ok {
			print(" ", e.Line)
		}
	}
	println()
	return true
}

func Describe(name string, f func()) bool { f(); return true }
