package lim

type Backend interface{ Name() string }

func Wrap[B Backend](f func(n string) B) func(n string) Backend {
	return func(n string) Backend { return f(n) }
}
