package cache

import (
	"fmt"
	"strings"

	"WitnessForeignPointerHome/meta"
)

type Object interface {
	comparable
	GetName() string
	GetNamespace() string
}

type Handler[T Object] interface {
	OnAdd(obj T)
	OnDelete(obj DeletedObject[T])
}

type DeletedObject[T Object] struct {
	OptionalObj T
}

func (d DeletedObject[T]) GetName() string {
	var zero T
	if d.OptionalObj == zero {
		return "<missing>"
	}
	return d.OptionalObj.GetName()
}

type HandlerFuncs[T Object] struct {
	AddFunc    func(obj T)
	DeleteFunc func(obj DeletedObject[T])
}

var _ Handler[*meta.ObjectMeta] = HandlerFuncs[*meta.ObjectMeta]{}

func (r HandlerFuncs[T]) OnAdd(obj T) {
	if r.AddFunc != nil {
		r.AddFunc(obj)
	}
}

func (r HandlerFuncs[T]) OnDelete(obj DeletedObject[T]) {
	if r.DeleteFunc != nil {
		r.DeleteFunc(obj)
	}
}

type FilteringHandler[T Object] struct {
	FilterFunc func(obj T) bool
	Handler    Handler[T]
}

func (r FilteringHandler[T]) OnAdd(obj T) {
	if r.FilterFunc(obj) {
		r.Handler.OnAdd(obj)
	}
}

func (r FilteringHandler[T]) OnDelete(obj DeletedObject[T]) {
	if r.FilterFunc(obj.OptionalObj) {
		r.Handler.OnDelete(obj)
	}
}

// Run drives a filtering handler over ObjectMeta pointers, all inside this package.
func Run(objs []*meta.ObjectMeta) string {
	var log []string
	h := FilteringHandler[*meta.ObjectMeta]{
		FilterFunc: func(o *meta.ObjectMeta) bool { return o == nil || o.GetNamespace() != "skip" },
		Handler: HandlerFuncs[*meta.ObjectMeta]{
			AddFunc:    func(o *meta.ObjectMeta) { log = append(log, "add "+o.GetName()) },
			DeleteFunc: func(d DeletedObject[*meta.ObjectMeta]) { log = append(log, "delete "+d.GetName()) },
		},
	}
	for _, o := range objs {
		h.OnAdd(o)
	}
	h.OnDelete(DeletedObject[*meta.ObjectMeta]{OptionalObj: objs[0]})
	h.OnDelete(DeletedObject[*meta.ObjectMeta]{})
	return fmt.Sprint(len(log), ": ", strings.Join(log, ", "))
}

// Named satisfies Object by value: a value type argument takes the generic witness.
type Named struct{ Name, Namespace string }

func (n Named) GetName() string      { return n.Name }
func (n Named) GetNamespace() string { return n.Namespace }

// Wrapped holds a handler over its own T and is never instantiated with a pointer here: it reaches the witness only
// because the handler it holds is a carrier.
type Wrapped[T Object] struct {
	Inner Handler[T]
}

func (w Wrapped[T]) Add(objs ...T) {
	for _, o := range objs {
		w.Inner.OnAdd(o)
	}
	w.Inner.OnDelete(DeletedObject[T]{})
}

// RunNamed drives a Wrapped over values.
func RunNamed() string {
	var log []string
	w := Wrapped[Named]{Inner: HandlerFuncs[Named]{
		AddFunc:    func(n Named) { log = append(log, "add "+n.GetName()) },
		DeleteFunc: func(d DeletedObject[Named]) { log = append(log, "delete "+d.GetName()) },
	}}
	w.Add(Named{Name: "x"}, Named{Name: "y", Namespace: "ns"})
	return strings.Join(log, ", ")
}

// Setter is the pointer-method idiom; Move instantiates it with another package's type.
type Setter[T any] interface {
	*T
	SetNamespace(ns string)
}

func Move[T any, PT Setter[T]](objs []T, ns string) []T {
	for i := range objs {
		PT(&objs[i]).SetNamespace(ns)
	}
	return objs
}

// RunMove moves ObjectMeta values through the pointer-method idiom.
func RunMove() string {
	objs := Move([]meta.ObjectMeta{{Name: "p"}, {Name: "q"}}, "moved")
	return objs[0].Name + "/" + objs[0].Namespace + ", " + objs[1].Name + "/" + objs[1].Namespace
}
