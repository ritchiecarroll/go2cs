// Package c10 is one shape.
package c10

import (
	"errors"
	"example.com/probe/lib"
	"fmt"
)

type E struct{ lib.Failure }
type error2 struct{ error }
type F struct {
	error2
	error string
}

func Run() string {
	e := E{lib.NewFailure(errors.New("e"))}
	f := F{error2{errors.New("f")}, "text"}
	var i error = e
	var j error = f
	_, ok := any(e).(error)
	_, okF := any(f).(error)
	g, h := e.Error, f.Error
	return fmt.Sprint(g(), h(), e.Error(), f.Error(), i, j, ok, okF)
}
