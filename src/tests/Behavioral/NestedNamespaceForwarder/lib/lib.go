package lib

import (
	"net/http"
	osexec "os/exec"
	"strings"
)

// ExitError is k8s.io/utils exec's interface over os/exec's ExitError.
type ExitError interface {
	String() string
	Error() string
	Exited() bool
	ExitStatus() int
}

// ExitErrorWrapper is k8s.io/utils exec's wrapper: a pointer embed of a type whose methods are declared in a NESTED
// namespace (go.os), promoted into a struct of a module package (namespace go.NestedNamespaceForwarder).
type ExitErrorWrapper struct {
	*osexec.ExitError
}

var _ ExitError = ExitErrorWrapper{}

// ExitStatus is part of the ExitError interface.
func (eew ExitErrorWrapper) ExitStatus() int {
	return eew.ExitCode()
}

// ValueWrapper embeds the same type by value.
type ValueWrapper struct {
	osexec.ExitError
}

// RequestWrapper embeds a type of a different nested namespace (go.net).
type RequestWrapper struct {
	*http.Request
}

// ExitCoder, Requester and Lengther make each wrapper implement an interface: the generator emits a cross-package
// forwarder only for a promoted method an interface needs, so a direct call (resolved at conversion) exercises none.
type ExitCoder interface {
	ExitCode() int
	String() string
}

type Requester interface {
	ProtoAtLeast(major, minor int) bool
}

type Lengther interface {
	Len() int
	String() string
}

// BuilderWrapper is the control: strings' methods are in the root namespace go, which every package's encloses.
type BuilderWrapper struct {
	*strings.Builder
}

func Probe() []string {
	w := ExitErrorWrapper{&osexec.ExitError{}}
	var e ExitError = w
	var v ExitCoder = ValueWrapper{}
	var r Requester = RequestWrapper{&http.Request{ProtoMajor: 1, ProtoMinor: 1}}
	builder := BuilderWrapper{&strings.Builder{}}
	builder.WriteString("gopher")
	var b Lengther = builder

	// os/exec's own struct converted to an interface: a value adapter and a pointer adapter over a FOREIGN struct whose
	// ExitCode and String are promoted from another package (os.ProcessState).
	var foreignValue ExitCoder = osexec.ExitError{}
	var foreignPointer ExitCoder = &osexec.ExitError{}

	return []string{
		e.Error(), e.String(),
		intText(e.ExitStatus()),
		intText(v.ExitCode()), v.String(),
		boolText(r.ProtoAtLeast(1, 1)), boolText(r.ProtoAtLeast(2, 0)),
		intText(b.Len()), b.String(),
		intText(foreignValue.ExitCode()), foreignValue.String(),
		intText(foreignPointer.ExitCode()), foreignPointer.String(),
	}
}

func boolText(b bool) string {
	if b {
		return "true"
	}

	return "false"
}

func intText(n int) string {
	if n < 0 {
		return "-" + intText(-n)
	}

	if n < 10 {
		return string(rune('0' + n))
	}

	return intText(n/10) + string(rune('0'+n%10))
}
