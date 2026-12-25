package v1

import metav1 "v1red/meta/v1"

type Role struct {
	metav1.ObjectMeta
	Rules []string
}
