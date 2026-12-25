// Two generic types of another package with a pointer method of one name.
package lib

type One[T any] struct{ V T }
type Two[V any] struct{ W V }

func (p *One[T]) Send(c chan<- T, a [2]int) [3]T   { return [3]T{} }
func (p *Two[V]) Send(c <-chan V, a [4]int) [5]V   { return [5]V{} }
func (p *One[T]) Keep(a [2][3]T) (r [1]chan<- T)   { return }
func (p *Two[V]) Keep(a [4][5]V) (r [2]<-chan V)   { return }
func (p One[T]) Val(c <-chan T, a [6]T) chan<- int { return nil }
func (p Two[V]) Val(c chan<- V, a [7]V) <-chan int { return nil }
