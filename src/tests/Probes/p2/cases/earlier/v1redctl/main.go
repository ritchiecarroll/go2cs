package main

import (
	"fmt"

	metav1 "v1redctl/meta/v1"
	rbacv1 "v1redctl/rbac/v1"
)

func main() {
	r := rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Name: "reader"}}
	r.SetSelfLink("x")
	var o metav1.Object = &r
	fmt.Println(r.GetName(), o.GetSelfLink())
}
