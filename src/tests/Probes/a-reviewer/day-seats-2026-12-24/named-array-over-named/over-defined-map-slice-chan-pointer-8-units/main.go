// A type defined over a DEFINED map, slice, channel or pointer whose elements are arrays.
package main

import (
	"fmt"
	"reflect"
)

type M1 map[string][2]int8
type M2 M1
type L [][2]int16
type L2 L
type C chan [2]string
type C2 C
type P *[2]float64
type P2 P
type K map[[2]int8]string
type K2 K
type LL [][2][3]int8
type LL2 LL
type L3 L2

func (m M2) Sum() (n int) {
	for _, v := range m {
		n += int(v[0]) + int(v[1])
	}
	return
}
func (l L2) First() [2]int16  { return l[0] }
func (l *L2) Push(a, b int16) { *l = append(*l, [2]int16{a, b}) }

type holder struct {
	M  M2
	L  L2
	C  C2
	P  P2
	K  K2
	LL LL2
}

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func alen(t reflect.Type) string {
	if t.Kind() != reflect.Array {
		return "-"
	}
	return fmt.Sprint(t.Len(), " ", t.Elem())
}

func which(x any) string {
	switch x.(type) {
	case M1:
		return "M1"
	case M2:
		return "M2"
	case map[string][2]int8:
		return "map"
	case L:
		return "L"
	case L2:
		return "L2"
	case L3:
		return "L3"
	case [][2]int16:
		return "slice"
	case C:
		return "C"
	case C2:
		return "C2"
	case chan [2]string:
		return "chan"
	case P:
		return "P"
	case P2:
		return "P2"
	case *[2]float64:
		return "ptr"
	case K:
		return "K"
	case K2:
		return "K2"
	case LL:
		return "LL"
	case LL2:
		return "LL2"
	}
	return "other"
}

func main() {
	arr := &[2]float64{1, 2}
	show("01 %T", func() string {
		return fmt.Sprintf("%T %T %T %T %T %T %T %T | %T %T %T %T %T %T | %T %T %T %T", M1{}, M2{}, L{}, L2{}, C(nil), C2(nil), P(nil), P2(nil),
			[]M2{}, [1]L2{}, map[string]C2{}, &M2{}, struct{ F L2 }{}, func(P2) M2 { return nil }, K2{}, LL2{}, L3{}, []K2{})
	})
	show("02 the types by reflect", func() string {
		out := ""
		for _, t := range []reflect.Type{reflect.TypeFor[M1](), reflect.TypeFor[M2](), reflect.TypeFor[L](), reflect.TypeFor[L2](), reflect.TypeFor[L3](), reflect.TypeFor[C](), reflect.TypeFor[C2](),
			reflect.TypeFor[P](), reflect.TypeFor[P2](), reflect.TypeFor[K2](), reflect.TypeFor[LL2]()} {
			out += fmt.Sprint(t, " ", t.Name(), " ", t.Kind(), " ", t.Elem(), " ", t.Elem().Kind(), " ", alen(t.Elem()), " ", t.NumMethod(), "; ")
		}
		k, ll := reflect.TypeFor[K2](), reflect.TypeFor[LL2]()
		return out + fmt.Sprint(k.Key(), k.Key().Len(), " ", ll.Elem().Elem(), ll.Elem().Elem().Len(), ll.Elem().Size(), " ", reflect.TypeFor[C2]().ChanDir(), reflect.PointerTo(reflect.TypeFor[L2]()).NumMethod())
	})
	show("03 map[reflect.Type]", func() string {
		m := map[reflect.Type]string{}
		for _, x := range []any{M1{}, M2{}, map[string][2]int8{}, L{}, L2{}, L3{}, [][2]int16{}, C(nil), C2(nil), make(chan [2]string), P(nil), P2(nil), arr, K{}, K2{}, LL{}, LL2{}} {
			m[reflect.TypeOf(x)] += which(x)
		}
		var h holder
		ht := reflect.TypeOf(h)
		return fmt.Sprint(len(m), " ", m[reflect.TypeOf(M2{})], m[reflect.TypeFor[M2]()], m[ht.Field(0).Type], " ", m[reflect.TypeOf(L2{})], m[reflect.TypeFor[L2]()], m[ht.Field(1).Type], " ",
			m[reflect.TypeOf(C2(nil))], m[reflect.TypeFor[C2]()], m[ht.Field(2).Type], " ", m[reflect.TypeOf(P2(nil))], m[reflect.TypeFor[P2]()], m[ht.Field(3).Type], " ",
			m[reflect.TypeFor[K2]()], m[ht.Field(4).Type], m[reflect.TypeFor[LL2]()], m[ht.Field(5).Type], " ",
			m[reflect.TypeOf([]M2{}).Elem()], m[reflect.TypeOf(map[string]L2{}).Elem()], m[reflect.TypeOf(&h.C).Elem()], m[reflect.TypeOf([1]P2{}).Elem()], " ",
			m[reflect.TypeFor[M1]()], m[reflect.TypeFor[L]()], m[reflect.TypeFor[C]()], m[reflect.TypeFor[P]()], m[reflect.TypeFor[map[string][2]int8]()], m[reflect.TypeFor[[][2]int16]()], m[reflect.TypeFor[*[2]float64]()])
	})
	show("04 identities", func() string {
		t := reflect.TypeOf
		return fmt.Sprint(t(M2{}) == t(M1{}), t(M2{}) == reflect.TypeFor[M2](), t(L2{}) == t(L{}), t(L2{}) == t(L3{}), t(C2(nil)) == t(C(nil)), t(P2(nil)) == t(P(nil)), t(P2(nil)) == t(arr), " ",
			t(M2{}).Elem() == t([2]int8{}), t(L2{}).Elem() == t([2]int16{}), t(C2(nil)).Elem() == t([2]string{}), t(P2(nil)).Elem() == t([2]float64{}), t(K2{}).Key() == t([2]int8{}), t(LL2{}).Elem() == t([2][3]int8{}), " ",
			reflect.SliceOf(t(M2{})) == t([]M2{}), reflect.MapOf(t(""), t(L2{})) == t(map[string]L2{}), reflect.PointerTo(t(M2{})) == t(&M2{}), reflect.ArrayOf(1, t(L2{})) == t([1]L2{}), " ",
			t(M2{}).ConvertibleTo(t(M1{})), t(M2{}).AssignableTo(t(M1{})), t(map[string][2]int8{}).AssignableTo(t(M2{})), t(L2{}).ConvertibleTo(t([][2]int16{})), t(P2(nil)).ConvertibleTo(t(arr)), t(arr).AssignableTo(t(P2(nil))), " ",
			which(M1{}), which(M2{}), which(map[string][2]int8{}), which(L{}), which(L2{}), which(L3{}), which([][2]int16{}), which(C(nil)), which(C2(nil)), which(make(chan [2]string)), which(P(nil)), which(P2(nil)), which(arr), which(K{}), which(K2{}), which(LL{}), which(LL2{}))
	})
	show("05 values", func() string {
		m2 := M2{"a": {1, 2}}
		v := m2["a"]
		v[0] = 9
		m2["b"] = [2]int8{3, 4}
		l2 := L2{{1, 2}}
		l2[0][1] = 5
		e := l2[0]
		e[0] = 7
		l2 = append(l2, [2]int16{8, 9})
		l2.Push(10, 11)
		c2 := make(C2, 1)
		c2 <- [2]string{"a", "b"}
		got := <-c2
		got[0] = "z"
		p2 := P2(&[2]float64{1, 2})
		p2[1] = 3
		q := *p2
		q[0] = 50
		sum := 0.0
		for _, f := range p2 {
			sum += f
		}
		k2 := K2{{1, 2}: "x"}
		k2[[2]int8{3, 4}] = "y"
		ll := LL2{{{1, 2, 3}, {4, 5, 6}}}
		ll[0][1][2] = 60
		row := ll[0][0]
		row[0] = 70
		return fmt.Sprint(m2, v, m2.Sum(), " ", l2, e, l2.First(), len(l2), " ", got, len(c2), cap(c2), " ", *p2, q, sum, len(p2), " ", k2, k2[[2]int8{1, 2}], len(k2), " ", ll, row, len(ll[0]), len(ll[0][0]))
	})
	show("06 conversions keep the storage", func() string {
		m2 := M2{"a": {1, 2}}
		m1 := M1(m2)
		m1["b"] = [2]int8{3, 4}
		um := map[string][2]int8(m2)
		um["c"] = [2]int8{5, 6}
		back := M2(um)
		l2 := L2{{1, 2}}
		l := L(l2)
		l[0][0] = 9
		ul := [][2]int16(l2)
		ul[0][1] = 8
		l3 := L3(l2)
		l3[0][0]++
		c2 := make(C2, 1)
		c := C(c2)
		c <- [2]string{"a", "b"}
		p2 := P2(&[2]float64{1, 2})
		p := P(p2)
		p[0] = 7
		up := (*[2]float64)(p2)
		up[1] = 6
		return fmt.Sprint(len(m2), m2, len(back), " ", l2, l, ul, l3, " ", len(c2), <-c2, c == C(c2), " ", *p2, p == P(p2), up == (*[2]float64)(p2))
	})
	show("07 reflect makes and sets them", func() string {
		mv := reflect.MakeMap(reflect.TypeFor[M2]())
		mv.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf([2]int8{1, 2}))
		m2 := mv.Interface().(M2)
		got := mv.MapIndex(reflect.ValueOf("a")).Interface().([2]int8)
		lv := reflect.MakeSlice(reflect.TypeFor[L2](), 1, 2)
		lv.Index(0).Index(1).SetInt(5)
		lv = reflect.Append(lv, reflect.ValueOf([2]int16{6, 7}))
		l2 := lv.Interface().(L2)
		cv := reflect.MakeChan(reflect.TypeFor[C2](), 1)
		cv.Send(reflect.ValueOf([2]string{"a", "b"}))
		r, ok := cv.Recv()
		pv := reflect.New(reflect.TypeFor[P2]().Elem())
		pv.Elem().Index(1).SetFloat(2.5)
		p2 := pv.Convert(reflect.TypeFor[P2]()).Interface().(P2)
		conv := reflect.ValueOf(m2).Convert(reflect.TypeFor[M1]())
		conv2 := reflect.ValueOf(map[string][2]int8{"z": {9, 9}}).Convert(reflect.TypeFor[M2]())
		var slot M2
		reflect.ValueOf(&slot).Elem().Set(reflect.ValueOf(map[string][2]int8{"s": {1, 1}}))
		var lslot L2
		reflect.ValueOf(&lslot).Elem().Set(reflect.ValueOf([][2]int16{{4, 4}}))
		return fmt.Sprint(m2, got, mv.Len(), " ", l2, lv.Len(), lv.Type(), lv.Index(0).Type(), lv.Index(0).Len(), " ", r.Interface().([2]string), ok, cv.Type(), " ", *p2, pv.Type(), " ",
			conv.Type(), conv.Interface().(M1), conv2.Type(), conv2.Interface().(M2), " ", slot, lslot, " ",
			reflect.Zero(reflect.TypeFor[M2]()).IsNil(), reflect.Zero(reflect.TypeFor[P2]()).IsNil(), reflect.DeepEqual(m2, M2{"a": {1, 2}}), reflect.DeepEqual(m2, M1{"a": {1, 2}}), reflect.DeepEqual(l2, L2{{0, 5}, {6, 7}}))
	})
	show("08 the holder by reflect", func() string {
		h := holder{M: M2{"a": {1, 2}}, L: L2{{1, 2}}, C: make(C2, 1), P: P2(arr), K: K2{{1, 2}: "x"}, LL: LL2{{{1, 2, 3}, {4, 5, 6}}}}
		v := reflect.ValueOf(&h).Elem()
		out := ""
		for i := 0; i < v.NumField(); i++ {
			out += fmt.Sprint(v.Type().Field(i).Name, " ", v.Field(i).Type(), " ", v.Field(i).Kind(), " ", v.Field(i).Type().Elem(), "; ")
		}
		v.Field(1).Index(0).Index(0).SetInt(11)
		v.Field(3).Elem().Index(1).SetFloat(12)
		v.Field(5).Index(0).Index(1).Index(2).SetInt(13)
		v.Field(0).SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf([2]int8{3, 4}))
		k := v.Field(4).MapKeys()[0]
		return out + fmt.Sprint(h.M, h.L, *h.P, h.LL, " ", k.Type(), k.Interface().([2]int8), " ", fmt.Sprintf("%T %v %T %v", v.Field(0).Interface(), v.Field(0).Interface(), v.Field(5).Interface(), v.Field(5).Interface()))
	})
}
