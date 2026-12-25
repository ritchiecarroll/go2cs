package lib2

import "errors"

type Base struct{ error }

type hidden Base

type Open = hidden

type hid2 struct{ error }

type Open2 = hid2

type Wrap struct{ hidden }

type Shown Base

func New() (Open, Open2, Wrap, Shown) {
	e := errors.New("e")
	return Open{e}, Open2{e}, Wrap{hidden{e}}, Shown{e}
}
