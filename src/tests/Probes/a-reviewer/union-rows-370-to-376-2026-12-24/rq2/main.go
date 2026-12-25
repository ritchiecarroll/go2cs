// Two adapters for one pair: a third package and main each convert impl's pointer and value to the interface, and
// two packages of one name with one type name each.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"rq2/iface"
	"rq2/impl"
	"rq2/other"
	xhttp "rq2/x/http"
	yhttp "rq2/y/http"
)

func main() {
	p := &impl.T{N: 1}
	v := impl.V{N: 2}
	var mine iface.Shower = p
	third := other.AsIface(p)
	m := map[iface.Shower]int{mine: 1}
	m[third]++
	t, ok := third.(*impl.T)
	fmt.Println("01", mine == third, len(m), m[mine], ok && t == p, reflect.TypeOf(mine) == reflect.TypeOf(third),
		fmt.Sprintf("%T %T", mine, third), any(mine) == any(third), any(mine) == other.AsError(p), any(third) == any(p))
	var mineV iface.Shower = v
	thirdV := other.VIface(v)
	mv := map[iface.Shower]int{mineV: 1}
	mv[thirdV]++
	fmt.Println("02", mineV == thirdV, len(mv), mv[thirdV], reflect.TypeOf(mineV) == reflect.TypeOf(thirdV), any(mineV) == any(v))
	set := map[any]bool{mine: true, third: true, p: true, mineV: true, thirdV: true, v: true}
	fmt.Println("03", len(set))

	ex := xhttp.New(404)
	py := &yhttp.ResponseError{Code: 500}
	px := &xhttp.ResponseError{Code: 400}
	var ey error = py
	var ex2 error = px
	var tx *xhttp.ResponseError
	var ty *yhttp.ResponseError
	fmt.Println("04", ex, ey, ex2, errors.As(ex, &tx), tx.Code, errors.As(ey, &ty), ty.Code, errors.As(ey, &tx), errors.As(ex, &ty))
	fmt.Println("05", ey == error(py), ex2 == error(px), errors.Is(ey, py), fmt.Sprintf("%T %T", ex, ey), ex == ex2,
		reflect.TypeOf(ex) == reflect.TypeOf(ex2), reflect.TypeOf(ex) == reflect.TypeOf(ey))
	wrapped := fmt.Errorf("w: %w", ey)
	fmt.Println("06", errors.Is(wrapped, py), errors.Unwrap(wrapped) == ey, wrapped)
}
