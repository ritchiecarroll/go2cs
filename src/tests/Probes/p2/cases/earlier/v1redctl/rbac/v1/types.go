package v1

import metav1 "v1redctl/meta/v1"

type Role struct {
	metav1.ObjectMeta
	Rules []string
}
