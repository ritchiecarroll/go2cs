// Package kinds declares an interface named Object, as k8s.io/apimachinery/pkg/runtime does.
package kinds

// Object is anything that can name its kind.
type Object interface {
	Kind() string
}
