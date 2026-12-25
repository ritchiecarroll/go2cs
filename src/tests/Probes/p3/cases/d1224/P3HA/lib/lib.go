package lib

type Op func(int) int

func (op Op) Twice(x int) int { return op(op(x)) }

func Apply[F ~func(int) int](f F, x int) int { return f(x) }

func Make[F ~func(int) int](n int) F { return func(x int) int { return x + n } }

func Each[F ~func(T) bool, T any](xs []T, keep F) (out []T) {
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

type Chain[F ~func(int) int] struct{ Steps []F }

func (c *Chain[F]) Add(f F) *Chain[F] {
	c.Steps = append(c.Steps, f)
	return c
}

func (c Chain[F]) Run(x int) int {
	for _, step := range c.Steps {
		x = step(x)
	}
	return x
}
