package lib

import "fmt"

func sprint(v any) string       { return fmt.Sprint(v) }
func sprintAll(v ...any) string { return fmt.Sprint(v...) }
