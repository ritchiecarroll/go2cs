package other

import "reflect"

type secret [2]string

func Type() reflect.Type { return reflect.TypeFor[map[string]*secret]() }
