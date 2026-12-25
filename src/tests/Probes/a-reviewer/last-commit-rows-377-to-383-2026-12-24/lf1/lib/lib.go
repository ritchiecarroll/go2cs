// Package lib has a logger whose methods take ...any and say what each argument is.
package lib

import "fmt"

type Logger struct{ Name string }

func kind(v any) string {
	switch x := v.(type) {
	case string:
		return "string:" + x
	case int:
		return fmt.Sprint("int:", x)
	case rune:
		return fmt.Sprint("rune:", x)
	case float64:
		return fmt.Sprint("float64:", x)
	case bool:
		return fmt.Sprint("bool:", x)
	case nil:
		return "nil"
	case error:
		return "error:" + x.Error()
	case fmt.Stringer:
		return "stringer:" + x.String()
	}
	return fmt.Sprintf("other:%T", v)
}

func (l *Logger) Println(v ...any) string {
	out := l.Name
	for _, x := range v {
		out += " " + kind(x)
	}
	return out
}

func (l *Logger) Printf(format string, v ...any) string {
	return l.Println(v...) + " | " + fmt.Sprintf(format, v...)
}

func (l Logger) Value(v ...any) string { return l.Println(v...) }

type Holder struct {
	Log *Logger
	Val Logger
}

type Deep struct{ Holder }

func Pick[T any](x T) T { return x }

func Free(v ...any) string { return (&Logger{"free"}).Println(v...) }
