// Package api declares the objects and their interface (k8s.io/apimachinery's role). It has no generics.
package api

// Object is runtime.Object's role: an interface of another package that two libraries constrain generics with.
type Object interface {
	GetName() string
}

type Pod struct{ Name string }

func (p *Pod) GetName() string { return "pod/" + p.Name }

type PodList struct{ Items []Pod }

func (l *PodList) GetName() string { return "podlist" }
