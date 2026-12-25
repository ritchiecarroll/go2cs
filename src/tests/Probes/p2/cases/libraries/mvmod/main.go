package main

import (
	"fmt"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func main() {
	r := rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Name: "reader", Namespace: "ns"}}
	r.SetSelfLink("x")
	var o metav1.Object = &r
	fmt.Println(r.GetName(), o.GetNamespace(), r.GetSelfLink())
}
