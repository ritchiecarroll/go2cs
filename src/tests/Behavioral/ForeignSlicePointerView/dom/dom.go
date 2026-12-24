package dom

type User struct {
	Name string
	ID   *string
}

type Labels []User

type List[T any] []T

type Reply struct {
	Labels *Labels
	Codes  Codes
}

type Codes []int

func (c *Codes) Add(n int) { *c = append(*c, n) }
