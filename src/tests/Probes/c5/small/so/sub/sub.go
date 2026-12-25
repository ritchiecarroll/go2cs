package sub

import "reflect"

type hidden struct{ N int }

func (h hidden) Name() string { return "hidden" }

func Type() reflect.Type { return reflect.TypeOf(hidden{}) }
func New(n int) any      { return hidden{n} }
