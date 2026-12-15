// Package cache is client-go's tools/cache in miniature: a generic event handler interface whose type parameter
// carries a shape witness, and the generic struct of funcs that implements it.
package cache

type Object interface {
	GetName() string
}

type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return "key/" + i.Obj.GetName() }

type TypedResourceEventHandler[T Object] interface {
	OnAdd(obj T)
	OnDelete(obj T)
	Wrap(obj T) Item[T]
}

type TypedResourceEventHandlerFuncs[T Object] struct {
	AddFunc    func(obj T)
	DeleteFunc func(obj T)
}

func (r TypedResourceEventHandlerFuncs[T]) OnAdd(obj T) {
	if r.AddFunc != nil {
		r.AddFunc(obj)
	}
}

func (r TypedResourceEventHandlerFuncs[T]) OnDelete(obj T) {
	if r.DeleteFunc != nil {
		r.DeleteFunc(obj)
	}
}

func (r TypedResourceEventHandlerFuncs[T]) Wrap(obj T) Item[T] { return Item[T]{Obj: obj} }

type TypedInformer[T Object] struct{ handlers []TypedResourceEventHandler[T] }

func (s *TypedInformer[T]) AddTypedEventHandler(handler TypedResourceEventHandler[T]) {
	s.handlers = append(s.handlers, handler)
}

func (s *TypedInformer[T]) Add(obj T) {
	for _, h := range s.handlers {
		h.OnAdd(obj)
	}
}

func (s *TypedInformer[T]) Delete(obj T) (keys []string) {
	for _, h := range s.handlers {
		h.OnDelete(obj)
		keys = append(keys, h.Wrap(obj).Key())
	}

	return keys
}
