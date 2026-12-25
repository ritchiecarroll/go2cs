// Package v1 (a) embeds b's types and has the same package name.
package v1

import metav1 "go2cs/P3F1/b/v1"

type Pod struct {
	metav1.Meta
	Kind  string
	Label metav1.Label
}

func (p *Pod) String() string { return p.Kind + "/" + p.Name }
