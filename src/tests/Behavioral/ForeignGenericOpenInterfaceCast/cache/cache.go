// Package cache holds a shape-witness carrier: a generic struct and the generic interface it implements, both over a
// type parameter constrained by a method-set interface (client-go's tools/cache event handlers).
package cache

type Object interface {
	GetName() string
}

type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return "key/" + i.Obj.GetName() }

type Handler[T Object] interface {
	OnAdd(obj T)
	Wrap(obj T) Item[T]
}

type HandlerFuncs[T Object] struct {
	AddFunc func(obj T)
}

func (r HandlerFuncs[T]) OnAdd(obj T) {
	if r.AddFunc != nil {
		r.AddFunc(obj)
	}
}

func (r HandlerFuncs[T]) Wrap(obj T) Item[T] { return Item[T]{Obj: obj} }

type Informer[T Object] struct{ handlers []Handler[T] }

func (s *Informer[T]) AddHandler(handler Handler[T]) {
	s.handlers = append(s.handlers, handler)
}

func (s *Informer[T]) Add(obj T) {
	for _, h := range s.handlers {
		h.OnAdd(obj)
		_ = h.Wrap(obj).Key()
	}
}
