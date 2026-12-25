package loggers

import "fmt"

type Base interface {
	Printf(format string, v ...any)
}

type Logger interface {
	Println(v ...any)
	Errorln(level int, v ...any)
	Base
	With(kv ...string) Logger
}

type L struct{ Name string }

func (l *L) Println(v ...any) { fmt.Println(append([]any{l.Name}, v...)...) }

func (l *L) Errorln(level int, v ...any) { fmt.Println(level, len(v), v) }

func (l *L) Printf(format string, v ...any) { fmt.Printf(format, v...) }

func (l *L) With(kv ...string) Logger { return &L{Name: fmt.Sprint(kv)} }

func New() Logger { return &L{Name: "n"} }
