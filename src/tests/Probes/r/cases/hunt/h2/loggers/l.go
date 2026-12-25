// Package loggers has a logger that is reached through its interface.
package loggers

import "fmt"

type Logger interface {
	Println(v ...any)
	Printf(format string, v ...any)
}

type adapter struct{ prefix string }

func New(prefix string) Logger { return &adapter{prefix} }

func (l *adapter) Println(v ...any) {
	for _, x := range v {
		s, ok := x.(string)
		fmt.Print(l.prefix, ok, s, " ")
	}
	fmt.Println()
}

func (l *adapter) Printf(format string, v ...any) { fmt.Printf(l.prefix+format, v...) }

// App is a struct of this package that holds a logger, plain and promoted.
type App struct {
	Log Logger
}

type Wrap struct{ App }

func (a *App) Me() *App { return a }
