package v1

import metav1 "v1ctl/meta/v1"

type Role struct {
	metav1.ObjectMeta
	Rules []string
}

func (r *Role) Describe() string { return r.GetName() + ":" + r.GetSelfLink() }
