package lib

func Show[T error](e T) string { return e.Error() }

func Wrap[T error](e T) error { return e }
