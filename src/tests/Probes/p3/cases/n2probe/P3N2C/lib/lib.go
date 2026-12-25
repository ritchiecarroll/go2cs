package lib

func Gen[T any](v T) T { return v }

var Fs = []func() int{func() int { return 41 }}
