// Package meta declares a second interface named Object, as k8s.io/apimachinery/pkg/apis/meta/v1 does.
package meta

// Object is anything that can name itself.
type Object interface {
	Name() string
}
