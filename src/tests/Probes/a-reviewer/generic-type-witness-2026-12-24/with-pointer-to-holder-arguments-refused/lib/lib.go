// Aliases declared inside generic functions, and generic aliases as type arguments of other generics.
package lib

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ Items []S }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.Items {
		t += v.Label()
	}
	return t
}

func (h *Holder[S]) Label() string { return "H:" + h.Text() }

type Pair[A Labeler, B Labeler] struct {
	First  A
	Second B
}

func (p Pair[A, B]) String() string { return p.First.Label() + "/" + p.Second.Label() }

type Wrap[T any] struct{ V T }
type List[T any] []T

type Alias[S Labeler] = Holder[S]

func Local[S Both](x S) any {
	type local = Holder[S]
	return &local{Items: []S{x}}
}

func Local2[S Both](x S) any {
	type local = Alias[S]
	type local2 = local
	var v local2
	v.Items = append(v.Items, x, x)
	return v
}

func LocalSl[S Both](x S) any {
	type ls = []*Holder[S]
	return ls{{Items: []S{x}}}
}

func LocalAssert[S Both](v any) (bool, string) {
	type local = *Holder[S]
	h, ok := v.(local)
	if !ok {
		return false, ""
	}
	return ok, h.Text()
}

func LocalSwitch[S Both](v any) string {
	type one = *Alias[S]
	type many = []*Holder[S]
	switch v.(type) {
	case one:
		return "one"
	case many:
		return "many"
	}
	return "other"
}

func ArgW[S Both](x S) any    { return Wrap[Alias[S]]{Alias[S]{Items: []S{x}}} }
func ArgP[S Both](x S) any    { return &Wrap[*Alias[S]]{&Alias[S]{Items: []S{x}}} }
func ArgL[S Both](x S) any    { return List[Alias[S]]{{Items: []S{x}}} }
func ArgH[S Both](x S) any    { return &Holder[*Alias[S]]{Items: []*Alias[S]{{Items: []S{x}}}} }
func ArgPair[S Both](x S) any { return Pair[*Alias[S], S]{&Alias[S]{Items: []S{x}}, x} }

func ArgTyped[S Both](x S) (w Wrap[*Alias[S]], p Pair[S, *Alias[S]]) {
	w.V = &Alias[S]{Items: []S{x}}
	p = Pair[S, *Alias[S]]{x, w.V}
	return
}

func ArgAssert[S Both](v any) (bool, bool, bool) {
	_, a := v.(Wrap[Alias[S]])
	_, b := v.(*Holder[*Alias[S]])
	_, c := v.(Pair[*Alias[S], S])
	return a, b, c
}
