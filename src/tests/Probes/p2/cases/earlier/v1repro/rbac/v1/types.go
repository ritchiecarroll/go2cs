package v1

import metav1 "v1repro/meta/v1"

type Role struct {
	metav1.ObjectMeta
	Rules []string
}

func (r *Role) Describe() string { return r.GetName() + ":" + r.GetSelfLink() }
