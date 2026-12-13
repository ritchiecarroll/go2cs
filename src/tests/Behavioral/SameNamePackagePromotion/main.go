// Methods promoted from an embed of ANOTHER package that shares the embedding package's NAME (k8s.io/api/rbac/v1
// over k8s.io/apimachinery/pkg/apis/meta/v1, both `package v1`). go2cs-gen told same-package from cross-package
// promotion by the package name alone, so it took meta/v1's methods for rbac/v1's own and wrote the forwarders
// without meta/v1's method namespace: every promoted call was CS1929 (1925 errors across ten k8s.io/api packages).
package main

import (
	"fmt"

	metav1 "SameNamePackagePromotion/meta/v1"
	rbacv1 "SameNamePackagePromotion/rbac/v1"
)

func main() {
	r := rbacv1.Role{TypeMeta: metav1.TypeMeta{Kind: "Role", APIVersion: "rbac/v1"}, ObjectMeta: metav1.ObjectMeta{Name: "reader"}}
	r.SetSelfLink("/roles/reader")
	r.SetLabels(map[string]string{"tier": "read"})
	r.SetKind("ClusterRole")
	fmt.Println(r.GetName(), r.GetSelfLink(), r.GetLabels()["tier"], r.GroupVersionKind())

	var o metav1.Object = &r
	o.SetSelfLink("/roles/reader2")
	fmt.Println(o.GetName(), o.GetSelfLink(), r.SelfLink)

	l := rbacv1.RoleList{Items: []rbacv1.Role{r}}
	l.SetResourceVersion("42")
	l.SetKind("RoleList")
	fmt.Println(l.GetResourceVersion(), l.GroupVersionKind(), len(l.Items))

	b := rbacv1.Binding{ObjectMeta: &metav1.ObjectMeta{Name: "bind"}, Subject: "alice"}
	b.SetName("binding")
	var bo metav1.Object = b
	bo.SetSelfLink("/bindings/binding")
	fmt.Println(b.GetName(), b.GetSelfLink(), b.Subject)
}
