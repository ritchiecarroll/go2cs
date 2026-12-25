package codec

import "fmt"

// Stamp has value methods: Go copies it at the defer or go statement.
type Stamp struct{ N int }

func (s Stamp) Show()              { fmt.Println("show", s.N) }
func (s Stamp) Many(n ...int)      { fmt.Println("stamps", n, s.N) }
func (s Stamp) Next(n int) int     { fmt.Println("next", s.N+n); return s.N + n }
func (s Stamp) Send(c chan string) { c <- fmt.Sprint("sent ", s.N) }
