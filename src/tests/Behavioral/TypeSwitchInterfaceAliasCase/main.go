package main

import (
	"errors"
	"fmt"

	"TypeSwitchInterfaceAliasCase/lib"
)

// A type-switch case that names an ALIAS of an unnamed interface takes every value whose type has the methods, as a case that
// names a defined interface does.
type Local = interface{ Message() string }

type Foreign = lib.Messager

type Setter = interface {
	Local
	Set(s string)
}

type Whatever = interface{}

type note struct{ text string }

func (n *note) Message() string { return "note " + n.text }
func (n *note) Set(s string)    { n.text = s }

type text string

func (t text) Message() string { return "text " + string(t) }

type stop struct{}

func (stop) Error() string   { return "stop" }
func (stop) Temporary() bool { return true }

func bound(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case Setter:
		v.Set("set")
		return "setter " + v.Message()
	case Local:
		return "local " + v.Message()
	}
	return "other"
}

func foreign(v any) string {
	switch v := v.(type) {
	case Foreign:
		return "foreign " + v.Message()
	default:
		return fmt.Sprintf("default %T", v)
	}
}

func unbound(v any) string {
	switch v.(type) {
	case int, Setter:
		return "int or setter"
	case string, lib.Messager:
		return "string or messager"
	}
	return "other"
}

func inner(v any) string {
	type here = interface{ Temporary() bool }
	switch v := v.(type) {
	case here:
		return fmt.Sprint("here ", v.Temporary())
	}
	return "other"
}

func every(v any) string {
	switch v.(type) {
	case Whatever:
		return "whatever"
	}
	return "nil"
}

func fromError(err error) string {
	switch e := err.(type) {
	case lib.Temporary:
		return fmt.Sprint(e.Error(), " ", e.Temporary())
	case nil:
		return "no error"
	}
	return err.Error()
}

func generic[T any](v T) string {
	switch v := any(v).(type) {
	case Local:
		return "generic " + v.Message()
	}
	return "other"
}

func main() {
	for _, v := range []any{&note{"one"}, text("two"), stop{}, 3, "four", nil, (*note)(nil), note{"value"}} {
		if n, isNote := v.(*note); isNote && n == nil {
			fmt.Println(unbound(v), "|", inner(v), "|", every(v))
			continue
		}
		fmt.Println(bound(v), "|", foreign(v), "|", unbound(v), "|", inner(v), "|", every(v), "|", lib.Kind(v))
	}
	fmt.Println(fromError(stop{}), "|", fromError(nil), "|", fromError(errors.New("plain")))
	fmt.Println(generic(&note{"five"}), "|", generic(text("six")), "|", generic(7))
}
