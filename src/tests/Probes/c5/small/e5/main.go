package main

import "fmt"

type Sprinter func(format string, args ...any) string
type Logf func(format string, args ...any) (int, error)
type NewErr func(format string, args ...any) error

type Options struct {
	Format Sprinter
	Log    Logf
	Err    NewErr
}

func defaults(o *Options) {
	if o.Format == nil {
		o.Format = fmt.Sprintf
	}
	if o.Log == nil {
		o.Log = fmt.Printf
	}
	if o.Err == nil {
		o.Err = fmt.Errorf
	}
}

func main() {
	var o Options
	defaults(&o)
	fmt.Println(o.Format("%d", 3), o.Err("e%d", 4))
	o.Log("log %s\n", "x")
}
