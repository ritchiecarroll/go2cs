// Package cache has client-go tools/cache's shapes: a constraint satisfied through pointer-receiver methods of
// another package's struct, instantiated with that struct's pointer, beside a local type with a method of the same
// name.
package cache

import (
	"flag"
	"strings"

	corev1 "P3W2/api/core/v1"
	lflag "P3W2/apimachinery/meta/flag"
	metav1 "P3W2/apimachinery/meta/v1"
)

type Object interface {
	comparable

	GetName() string
	GetNamespace() string
}

// tombstone is a local type whose GetName is a pointer-receiver method too, as in mutation_cache.go.
type tombstone struct{ name string }

func (t *tombstone) GetName() string { return t.name }

type ResourceEventHandler interface {
	OnAdd(obj any)
	OnDelete(obj any)
}

// DeletedObject's methods call T's, so it carries the witness, and the handler interface hands T to it.
type DeletedObject[T Object] struct {
	OptionalObj T
}

func (d DeletedObject[T]) GetName() string {
	var zero T
	if d.OptionalObj == zero {
		return "<nil>"
	}
	return d.OptionalObj.GetName()
}

// GetKey reads both methods through the constraint.
func (d DeletedObject[T]) GetKey() string {
	if ns := d.OptionalObj.GetNamespace(); ns != "" {
		return ns + "/" + d.OptionalObj.GetName()
	}
	return d.OptionalObj.GetName()
}

type TypedResourceEventHandler[T Object] interface {
	OnAdd(obj T)
	OnDelete(obj DeletedObject[T])
}

type TypedResourceEventHandlerFuncs[T Object] struct {
	AddFunc    func(obj T)
	DeleteFunc func(obj DeletedObject[T])
}

func (r TypedResourceEventHandlerFuncs[T]) OnAdd(obj T) {
	if r.AddFunc != nil {
		r.AddFunc(obj)
	}
}

func (r TypedResourceEventHandlerFuncs[T]) OnDelete(obj DeletedObject[T]) {
	if r.DeleteFunc != nil {
		r.DeleteFunc(obj)
	}
}

var _ TypedResourceEventHandler[*metav1.ObjectMeta] = TypedResourceEventHandlerFuncs[*metav1.ObjectMeta]{}

type typedResourceEventHandler[T Object] struct {
	handler TypedResourceEventHandler[T]
}

var _ ResourceEventHandler = &typedResourceEventHandler[*metav1.ObjectMeta]{}

func (h *typedResourceEventHandler[T]) OnAdd(obj any) {
	h.handler.OnAdd(obj.(T))
}

func (h *typedResourceEventHandler[T]) OnDelete(obj any) {
	if obj == nil {
		h.handler.OnDelete(DeletedObject[T]{})
		return
	}
	h.handler.OnDelete(DeletedObject[T]{OptionalObj: obj.(T)})
}

// Run drives the handler over ObjectMeta pointers, and the local tombstone.
func Run() string {
	var log []string

	var h ResourceEventHandler = &typedResourceEventHandler[*metav1.ObjectMeta]{
		handler: TypedResourceEventHandlerFuncs[*metav1.ObjectMeta]{
			AddFunc: func(o *metav1.ObjectMeta) {
				log = append(log, "add "+DeletedObject[*metav1.ObjectMeta]{OptionalObj: o}.GetKey())
			},
			DeleteFunc: func(d DeletedObject[*metav1.ObjectMeta]) { log = append(log, "delete "+d.GetName()) },
		},
	}

	h.OnAdd(&metav1.ObjectMeta{Name: "a"})
	h.OnAdd(&metav1.ObjectMeta{Name: "b", Namespace: "ns"})
	h.OnDelete(&metav1.ObjectMeta{Name: "c"})
	h.OnDelete(nil)

	// A second package named v1, whose Pod's accessors are promoted from the embedded metav1.ObjectMeta.
	var pods ResourceEventHandler = &typedResourceEventHandler[*corev1.Pod]{
		handler: TypedResourceEventHandlerFuncs[*corev1.Pod]{
			AddFunc: func(p *corev1.Pod) {
				log = append(log, "add pod "+DeletedObject[*corev1.Pod]{OptionalObj: p}.GetKey()+" "+p.Phase)
			},
			DeleteFunc: func(d DeletedObject[*corev1.Pod]) { log = append(log, "delete pod "+d.GetName()) },
		},
	}

	pods.OnAdd(&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "p", Namespace: "kube"}, Phase: "Running"})
	pods.OnDelete(&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "q"}})

	labels := metav1.Labels{"app": "web"}
	log = append(log, "labels "+labels["app"])

	t := &tombstone{name: "gone"}
	log = append(log, "tombstone "+t.GetName())

	if flag.CommandLine.Usage != nil {
		log = append(log, "std flag init ran")
	} else {
		log = append(log, "std flag init DID NOT run")
	}
	log = append(log, lflag.Label("x"))

	return strings.Join(log, ", ")
}
