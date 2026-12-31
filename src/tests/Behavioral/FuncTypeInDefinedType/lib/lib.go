package lib

type Hooks []func(struct{ ID int }) string
type Table map[string]func(string) (struct{ Name string }, error)
type hidden []func(struct{ h int }) int
type Point struct{ X int }
type Movers [2]func(*Point, struct{ DX int }) struct{ P Point }
type Done chan func() struct{ OK bool }
type Ptr *func(struct{ Q int }) int

func (h Hooks) Run(id int) (out []string) {
	for _, f := range h {
		out = append(out, f(struct{ ID int }{id}))
	}
	return
}

func Hidden(n int) int { return hidden{func(s struct{ h int }) int { return s.h + 1 }}[0](struct{ h int }{n}) }

func Lookup(t Table, k string) string {
	s, err := t[k](k)
	if err != nil {
		return err.Error()
	}
	return s.Name
}

type Gen[T any] []func(T, struct{ N int }) T
