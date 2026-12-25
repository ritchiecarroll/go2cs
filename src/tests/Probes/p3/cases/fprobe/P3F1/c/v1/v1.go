// Package v1 (c) embeds b's Meta and declares a Meta of its own.
package v1

import metav1 "go2cs/P3F1/b/v1"

type Meta struct{ Other int }

func (m *Meta) GetName() string { return "c-own" }

type Job struct {
	metav1.Meta
	Own Meta
}

func (j *Job) String() string { return "job/" + j.Name }
