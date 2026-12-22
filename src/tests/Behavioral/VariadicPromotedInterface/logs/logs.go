// Package logs declares the interface and a base type that embeds it, for a type of another package to embed.
package logs

type Logger interface {
	Logf(format string, args ...any)
	Count(names ...string) int
}

type Base struct {
	Logger
	ID int
}
