package lib

import "fmt"

// Two receivers whose Info methods share a name and a shape, as logr.Logger's and slog.Logger's do: a value
// receiver and a pointer receiver.
type Value struct{ Name string }

func (v Value) Info(msg string, kv ...any) { fmt.Println("value", v.Name, msg, kv) }

type Pointer struct {
	Name  string
	Calls int
}

func (p *Pointer) Info(msg string, kv ...any) {
	p.Calls++
	fmt.Println("pointer", p.Name, msg, kv, p.Calls)
}

// Show reports the dynamic type each argument arrived with, so a literal that reached the callee as anything but a Go
// string would print differently.
func Show(kv ...any) {
	for _, x := range kv {
		fmt.Printf("%T ", x)
	}
	fmt.Println()
}

// Logger is reached through its interface; Print says whether each argument arrived as a Go string.
type Logger interface{ Print(args ...any) }

// Printer implements Logger.
type Printer struct{}

func (Printer) Print(args ...any) {
	for _, arg := range args {
		s, ok := arg.(string)
		fmt.Print(ok, s, " ")
	}
	fmt.Println()
}
