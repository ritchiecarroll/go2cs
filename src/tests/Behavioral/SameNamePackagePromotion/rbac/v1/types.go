// Package v1 plays an API group's role (k8s.io/api/rbac/v1): it embeds ../../meta/v1's types and promotes their
// methods. Both packages are NAMED v1, and THIS file calls none of meta/v1's methods itself, so nothing here brings
// meta/v1's method namespace into scope: the generated forwarders must bring it themselves.
package v1

import metav1 "SameNamePackagePromotion/meta/v1"

// Role embeds two metadata types by value.
type Role struct {
	metav1.TypeMeta
	metav1.ObjectMeta
	Rules []string
}

// RoleList embeds TypeMeta and ListMeta, the List shape.
type RoleList struct {
	metav1.TypeMeta
	metav1.ListMeta
	Items []Role
}

// Binding embeds its metadata through a POINTER.
type Binding struct {
	*metav1.ObjectMeta
	Subject string
}
