// Package v1 has client-go's corev1 shape: a second package named v1, in its own C# namespace, whose Pod reaches
// the name and namespace accessors through an embedded metav1.ObjectMeta.
package v1

import metav1 "WitnessForeignMethodHost/apimachinery/meta/v1"

type Pod struct {
	metav1.ObjectMeta

	Phase string
}
