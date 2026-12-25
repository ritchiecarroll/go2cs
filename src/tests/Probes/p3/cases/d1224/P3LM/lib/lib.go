package lib

type Dur int64

type Ratio float64

type Pick func(bool) Dur

func Run(p Pick) Dur { return p(true) + p(false) }

func Call[T any](f func(bool) T) (T, T) { return f(true), f(false) }
