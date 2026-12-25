package main

import (
	"fmt"

	_ "k8s.io/api/admission/v1"
	_ "k8s.io/api/admission/v1beta1"
	_ "k8s.io/api/admissionregistration/v1"
	_ "k8s.io/api/admissionregistration/v1alpha1"
	_ "k8s.io/api/admissionregistration/v1beta1"
	_ "k8s.io/api/apidiscovery/v2"
	_ "k8s.io/api/apidiscovery/v2beta1"
	_ "k8s.io/api/apiserverinternal/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	_ "k8s.io/api/apps/v1beta1"
	_ "k8s.io/api/apps/v1beta2"
	_ "k8s.io/api/authentication/v1"
	_ "k8s.io/api/authentication/v1alpha1"
	_ "k8s.io/api/authentication/v1beta1"
	_ "k8s.io/api/authorization/v1"
	_ "k8s.io/api/authorization/v1beta1"
	_ "k8s.io/api/autoscaling/v1"
	_ "k8s.io/api/autoscaling/v2"
	_ "k8s.io/api/batch/v1"
	_ "k8s.io/api/batch/v1beta1"
	_ "k8s.io/api/certificates/v1"
	_ "k8s.io/api/certificates/v1alpha1"
	_ "k8s.io/api/certificates/v1beta1"
	_ "k8s.io/api/coordination/v1"
	_ "k8s.io/api/coordination/v1alpha2"
	_ "k8s.io/api/coordination/v1beta1"
	corev1 "k8s.io/api/core/v1"
	_ "k8s.io/api/discovery/v1"
	_ "k8s.io/api/discovery/v1beta1"
	_ "k8s.io/api/events/v1"
	_ "k8s.io/api/events/v1beta1"
	_ "k8s.io/api/extensions/v1beta1"
	_ "k8s.io/api/flowcontrol/v1"
	_ "k8s.io/api/flowcontrol/v1beta1"
	_ "k8s.io/api/flowcontrol/v1beta2"
	_ "k8s.io/api/flowcontrol/v1beta3"
	_ "k8s.io/api/imagepolicy/v1alpha1"
	_ "k8s.io/api/lifecycle/v1alpha1"
	_ "k8s.io/api/networking/v1"
	_ "k8s.io/api/networking/v1beta1"
	_ "k8s.io/api/node/v1"
	_ "k8s.io/api/node/v1alpha1"
	_ "k8s.io/api/node/v1beta1"
	_ "k8s.io/api/policy/v1"
	_ "k8s.io/api/policy/v1beta1"
	rbacv1 "k8s.io/api/rbac/v1"
	_ "k8s.io/api/rbac/v1alpha1"
	_ "k8s.io/api/rbac/v1beta1"
	_ "k8s.io/api/resource/v1"
	_ "k8s.io/api/resource/v1alpha3"
	_ "k8s.io/api/resource/v1beta1"
	_ "k8s.io/api/resource/v1beta2"
	_ "k8s.io/api/scheduling/v1"
	_ "k8s.io/api/scheduling/v1alpha3"
	_ "k8s.io/api/scheduling/v1beta1"
	_ "k8s.io/api/storage/v1"
	_ "k8s.io/api/storage/v1alpha1"
	_ "k8s.io/api/storage/v1beta1"
	_ "k8s.io/api/storagemigration/v1"
	_ "k8s.io/api/storagemigration/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func main() {
	p := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod", Namespace: "ns"}}
	p.SetSelfLink("/p")
	d := appsv1.Deployment{}
	d.SetName("dep")
	r := rbacv1.Role{}
	r.SetLabels(map[string]string{"a": "b"})
	var objs = []metav1.Object{&p, &d, &r}
	for _, o := range objs {
		fmt.Println(o.GetName(), o.GetNamespace(), o.GetSelfLink(), len(o.GetLabels()))
	}
}
