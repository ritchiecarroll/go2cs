// Generated: one switch a unit, with fallthroughs and labels that do not exclude one another.
package main

import "fmt"

var tr string

var k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 = 0, 1, 2, 3, 4, 5, 6, 7, 8, 9

func c(b bool, n string) bool      { tr += n; return b }
func lv(v int, n string) int       { tr += n; return v }
func ls(v string, n string) string { tr += n; return v }
func av(v any, n string) any       { tr += n; return v }
func tv(v int) int                 { tr += "T"; return v }
func dv(v, k int) int              { return 12 / (v - k) }
func anyOf(v int, ks ...int) bool {
	for _, k := range ks {
		if k == v {
			return true
		}
	}
	return false
}
func pv(x int) any {
	return []any{1, "s", 2.5, nil, int64(1), true, 'r', uint8(1), "t", 2, false, 1.5}[x%12]
}
func sv(x int) string { return []string{"a", "b", "c", "d", "e", "f", "g"}[x%7] }
func rec(r *string) {
	if e := recover(); e != nil {
		tr += "!"
		*r = "panic"
	}
}

func show(id int, f func() string) { fmt.Printf("%04d %s\n", id, f()) }

func u0001() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0001(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0001(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 6:
		tr += "0"
		switch tv(x) {
		case 13, k2:
			tr += "A"
			tr += "+"
		case lv(6, "a"):
			tr += "B"
			tr += "+"
		case 1:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		fallthrough
	case x > 10, x%2 == 1:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0002() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0002(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0002(x int) (r string) {
	switch x {
	case 11, 4:
		tr += "0"
		tr += "+"
	case 12:
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	default:
		tr += "2"
		tr += "+"
	case 3:
		tr += "3"
		if x%3 == 0 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0003() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0003(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0003(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "b", "n":
			tr += "0"
			fallthrough
		default:
			tr += "1"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0004() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0004(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0004(x int) (r string) {
	switch {
	case x < 1:
		tr += "0"
	case c(x < 8, "a"):
		tr += "1"
	case func() bool { tr += "b"; return x > 4 }():
		tr += "2"
		if x%4 == 0 {
			goto done
		}
		switch {
		case c(x < 5, "c"):
			tr += "A"
			fallthrough
		case anyOf(x, []int{2, 3}...):
			tr += "B"
			tr += "+"
		case c(x < 1, "d"):
			tr += "C"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
			fallthrough
		case anyOf(x, []int{5, 9}...):
			tr += "D"
			tr += "+"
			fallthrough
		case c(x >= 10, "e") && c(x < 13, "f"):
			tr += "E"
			fallthrough
		case c(x < 0, "g"):
			tr += "F"
			if x%4 == 2 {
				goto done
			}
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0005() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0005(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0005(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case 10:
		tr += "0"
		tr += "+"
		return "0"
	default:
		tr += "1"
		switch sv(x) {
		case ls("d", "a"), ls("b", "b"):
			tr += "A"
			if x == 6 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case ls("c", "c"), "k":
			tr += "B"
			tr += "+"
		case ls("a", "d"), ls("b", "e"):
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case "m":
			tr += "D"
		case ls("d", "f"), ls("b", "g"):
			tr += "E"
			if x == 8 {
				return "rE"
			}
		}
		tr += "+"
		return "1"
	case k6:
		tr += "2"
		if x == 7 {
			return "r2"
		}
		tr += "+"
		return "2"
	case k5:
		tr += "3"
		return "3"
	case 5:
		tr += "4"
		if x == 8 {
			return "r4"
		}
		return "4"
	}
}

func u0006() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0006(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0006(x int) (r string) {
sw:
	switch pv(x) {
	case "s", 2.5:
		tr += "0"
		if x == 6 {
			return "r0"
		}
		fallthrough
	case 1.5:
		tr += "1"
		if x == 4 {
			return "r1"
		}
		fallthrough
	case "t", 1:
		tr += "2"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0007() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0007(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0007(x int) (r string) {
sw:
	switch sv(x) {
	case "l", "n":
		tr += "0"
		if x%3 == 1 {
			break sw
		}
		fallthrough
	case "g", "h":
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0008() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0008(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0008(x int) (r string) {
	switch x {
	case 3, 1:
		tr += "0"
		switch {
		case x < 10, x%2 == 0:
			tr += "A"
			tr += "+"
			fallthrough
		case c(x < 1, "a"):
			tr += "B"
		case anyOf(x, []int{1, 6}...), c(x >= 9, "b") && c(x < 12, "c"):
			tr += "C"
			tr += "+"
		}
		fallthrough
	case 5:
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case 11:
		tr += "3"
		if x%3 == 2 {
			break
		}
	case 6:
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0009() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0009(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0009(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x % 7; y0 {
	case k9:
		tr += "0"
		switch tv(x) {
		case lv(2, "a"):
			tr += "A"
		case lv(7, "b"):
			tr += "B"
		case lv(8, "c"):
			tr += "C"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		case lv(7, "d"), lv(3, "e"):
			tr += "D"
			tr += "+"
		case lv(8, "f"), lv(0, "g"):
			tr += "E"
			tr += "+"
		case lv(9, "h"):
			tr += "F"
			if x == 0 {
				return "rF"
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case k1, k5:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0010() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0010(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0010(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case k0:
			tr += "0"
			switch {
			default:
				tr += "A"
				tr += "+"
			case dv(z, 9) > 3, z < 7:
				tr += "B"
				tr += "+"
			case c(z < 0, "a"), c(z < 6, "b"):
				tr += "C"
				if x%3 == 2 {
					break
				}
				tr += "+"
				fallthrough
			case func() bool { tr += "c"; return z > 4 }(), z > 4:
				tr += "D"
				tr += "+"
				fallthrough
			case z%2 == 1:
				tr += "E"
			}
			tr += "+"
		case lv(2, "d"):
			tr += "1"
			tr += "+"
		case lv(4, "e"):
			tr += "2"
			if x == 8 {
				return "r2"
			}
		default:
			tr += "3"
			if x == 1 {
				panic("p")
			}
			tr += "+"
		case lv(2, "f"):
			tr += "4"
			if x == 7 {
				panic("p")
			}
			switch pv(z) {
			case nil:
				tr += "A"
			case 'r', 1.5:
				tr += "B"
				if x%3 == 1 {
					continue
				}
				tr += "+"
			case true:
				tr += "C"
				tr += "+"
			case int32(1), "t":
				tr += "D"
			case "s":
				tr += "E"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0011() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0011(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0011(x int) (r string) {
	switch pv(x) {
	case 1:
		tr += "0"
		tr += "+"
	case true:
		tr += "1"
	case nil:
		tr += "2"
		if x%3 == 2 {
			break
		}
		switch pv(x) {
		case 'r':
			tr += "A"
			if x%4 == 0 {
				goto done
			}
		case nil, 1:
			tr += "B"
		case true, 2.5:
			tr += "C"
			tr += "+"
		case uint8(1), int32(1):
			tr += "D"
			tr += "+"
		case 1.5:
			tr += "E"
		}
	case av(2, "a"), 2:
		tr += "3"
		if x == 3 {
			return "r3"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0012() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0012(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0012(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 2.5:
		tr += "0"
		if x == 9 {
			return "r0"
		}
		switch pv(x) {
		case "s":
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case uint8(1), false:
			tr += "B"
			if x == 6 {
				panic("p")
			}
			fallthrough
		case 'r', "t":
			tr += "C"
			tr += "+"
			fallthrough
		case av(2, "a"):
			tr += "D"
		}
		tr += "+"
	case int64(1), false:
		tr += "1"
		switch pv(x) {
		case uint8(1):
			tr += "A"
			fallthrough
		default:
			tr += "B"
		case 1, "s":
			tr += "C"
			tr += "+"
		case av(int64(1), "b"), true:
			tr += "D"
			fallthrough
		case av(int64(1), "c"):
			tr += "E"
		}
		tr += "+"
		fallthrough
	case av("s", "d"), av(nil, "e"):
		tr += "2"
		if x%3 == 1 {
			break
		}
		tr += "+"
	default:
		tr += "3"
		if x%3 == 0 {
			break
		}
		switch sv(x) {
		default:
			tr += "A"
		case "i":
			tr += "B"
			if x%3 == 2 {
				break
			}
		case "e", "l":
			tr += "C"
			tr += "+"
		}
		fallthrough
	case av(1, "f"):
		tr += "4"
		switch tv(x) {
		case lv(6, "g"):
			tr += "A"
		case lv(0, "h"):
			tr += "B"
			if x%3 == 2 {
				break
			}
			fallthrough
		case k6:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case k7:
			tr += "D"
			fallthrough
		case lv(5, "i"):
			tr += "E"
		case k5, 4:
			tr += "F"
			tr += "+"
		}
		fallthrough
	case av(2, "j"), "s":
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0013() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0013(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0013(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case ls("c", "a"), ls("d", "b"):
			tr += "0"
			tr += "+"
			fallthrough
		case ls("a", "c"):
			tr += "1"
			tr += "+"
			fallthrough
		case ls("c", "d"):
			tr += "2"
		case "b", ls("e", "e"):
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0014() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0014(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0014(x int) (r string) {
	switch y0 := x + 1; {
	case c(y0 < 10, "a"), y0 < 1:
		tr += "0"
		return "0"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case c(y0 >= 3, "b") && c(y0 < 6, "c"):
		tr += "2"
		fallthrough
	case anyOf(y0, []int{6, 9, 3}...):
		tr += "3"
		return "3"
	}
}

func u0015() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0015(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0015(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case av(1, "a"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	default:
		tr += "1"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
		fallthrough
	case int32(1), 2:
		tr += "2"
		switch {
		case dv(x, 3) > 3:
			tr += "A"
		default:
			tr += "B"
			if x%3 == 0 {
				break
			}
			fallthrough
		case c(x >= 7, "b") && c(x < 10, "c"):
			tr += "C"
			if x%3 == 2 {
				break
			}
		case dv(x, 10) > 0:
			tr += "D"
		}
		tr += "+"
	case "t", 1:
		tr += "3"
		switch {
		case anyOf(x, []int{9}...), c(x >= 9, "d") && c(x < 12, "e"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case anyOf(x, []int{8, 2, 9}...):
			tr += "B"
		case x%2 == 0, c(x < 1, "f"):
			tr += "C"
			tr += "+"
			fallthrough
		case x > 0, x%2 == 0:
			tr += "D"
		case x%2 == 0:
			tr += "E"
		case c(x < 9, "g"):
			tr += "F"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0016() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0016(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0016(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case 8:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case 4:
		tr += "2"
	case 5:
		tr += "3"
		fallthrough
	case 7, 13:
		tr += "4"
		switch pv(x) {
		case 1.5:
			tr += "A"
			tr += "+"
		case 0:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "s":
			tr += "C"
			fallthrough
		case false:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
	case 6:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0017() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0017(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0017(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 >= 1, "a") && c(y0 < 4, "b"):
		tr += "0"
		if x == 9 {
			return "r0"
		}
		fallthrough
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case c(y0 >= 8, "c") && c(y0 < 11, "d"):
		tr += "2"
		switch x {
		case k9:
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case 13:
			tr += "B"
		case k2:
			tr += "C"
			if x == 3 {
				panic("p")
			}
		case lv(6, "e"):
			tr += "D"
			tr += "+"
		default:
			tr += "E"
		}
		return "2"
	}
}

func u0018() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0018(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0018(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 5:
		tr += "0"
		switch sv(x) {
		case "j":
			tr += "A"
			if x == 0 {
				return "rA"
			}
			fallthrough
		case "d":
			tr += "B"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case "c", "h":
			tr += "C"
		case "i":
			tr += "D"
			tr += "+"
		default:
			tr += "E"
		}
		tr += "+"
		return "0"
	case anyOf(x, []int{1, 4, 7}...), func() bool { tr += "a"; return x > 6 }():
		tr += "1"
		return "1"
	case x > 1:
		tr += "2"
		fallthrough
	default:
		tr += "3"
		tr += "+"
		return "3"
	case x%2 == 1, x > 8:
		tr += "4"
		tr += "+"
		return "4"
	case x%2 == 1, c(x < 3, "b"):
		tr += "5"
		if x == 8 {
			panic("p")
		}
		return "5"
	}
}

func u0019() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0019(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0019(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case "l":
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
		fallthrough
	case "g":
		tr += "2"
		tr += "+"
		fallthrough
	case "k", "d":
		tr += "3"
		if x == 2 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0020() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0020(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0020(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		return "0"
	case true:
		tr += "1"
		if x == 4 {
			panic("p")
		}
		return "1"
	case "s":
		tr += "2"
		tr += "+"
		return "2"
	case 2.5:
		tr += "3"
		switch {
		case c(x >= 10, "a") && c(x < 13, "b"):
			tr += "A"
			fallthrough
		case func() bool { tr += "c"; return x > 10 }(), c(x < 0, "d"):
			tr += "B"
		case x < 4, c(x < 2, "e"):
			tr += "C"
			if x%3 == 2 {
				break
			}
		}
		return "3"
	}
}

func u0021() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0021(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0021(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 10:
		tr += "0"
		tr += "+"
		fallthrough
	case 3, 13:
		tr += "1"
		tr += "+"
		fallthrough
	case 1:
		tr += "2"
		if x == 9 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0022() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0022(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0022(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case lv(1, "a"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		fallthrough
	case 11:
		tr += "1"
		if x%3 == 2 {
			break
		}
		switch {
		case c(x < 1, "b"):
			tr += "A"
		case x < 10:
			tr += "B"
			tr += "+"
		case c(x < 3, "c"):
			tr += "C"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case lv(5, "d"):
		tr += "2"
		if x == 5 {
			return "r2"
		}
		tr += "+"
		fallthrough
	case k3, k9:
		tr += "3"
		if x == 3 {
			panic("p")
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0023() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0023(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0023(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 4, "a"):
		tr += "0"
		if x == 1 {
			return "r0"
		}
	case func() bool { tr += "b"; return x > 8 }():
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case x > 5:
		tr += "2"
		tr += "+"
	case x < 8:
		tr += "3"
		switch {
		case x > 7:
			tr += "A"
			tr += "+"
			fallthrough
		case x%2 == 1:
			tr += "B"
			if x%3 == 0 {
				break
			}
		case c(x >= 10, "c") && c(x < 13, "d"):
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0024() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0024(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0024(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		switch x {
		case 8:
			tr += "A"
		case 12:
			tr += "B"
			tr += "+"
		case 10:
			tr += "C"
			tr += "+"
			fallthrough
		case 7, 6:
			tr += "D"
			if x%3 == 2 {
				break
			}
		}
		tr += "+"
	case av(2, "a"):
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0025() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0025(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0025(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 9:
		tr += "0"
		fallthrough
	case k1, lv(9, "a"):
		tr += "1"
		if x == 5 {
			panic("p")
		}
		switch x {
		case lv(1, "b"), 7:
			tr += "A"
			tr += "+"
			fallthrough
		case lv(4, "c"):
			tr += "B"
			tr += "+"
			fallthrough
		case 12, k3:
			tr += "C"
		case k8:
			tr += "D"
			if x%3 == 2 {
				break
			}
		}
		tr += "+"
		fallthrough
	case 2:
		tr += "2"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	case lv(6, "d"), lv(4, "e"):
		tr += "3"
		if x%3 == 1 {
			break
		}
	default:
		tr += "4"
		switch pv(x) {
		case int32(1), av(1, "f"):
			tr += "A"
		default:
			tr += "B"
		case av(1, "g"), av(2, "h"):
			tr += "C"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0026() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0026(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0026(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case "t":
		tr += "0"
		switch y1 := x + 1; {
		case c(y1 < 4, "a"):
			tr += "A"
			if x == 2 {
				return "rA"
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
		case c(y1 >= 8, "b") && c(y1 < 11, "c"):
			tr += "C"
			fallthrough
		case c(y1 >= 1, "d") && c(y1 < 4, "e"), y1 < 10:
			tr += "D"
			tr += "+"
		case y1 > 6:
			tr += "E"
			tr += "+"
			fallthrough
		case y1 < 10:
			tr += "F"
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 3 {
			panic("p")
		}
		switch sv(x) {
		default:
			tr += "A"
			tr += "+"
		case ls("a", "f"):
			tr += "B"
			if x%3 == 2 {
				break
			}
		case ls("b", "g"):
			tr += "C"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		case ls("b", "h"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += "+"
		return "1"
	case uint8(1):
		tr += "2"
		if x == 9 {
			panic("p")
		}
		return "2"
	}
}

func u0027() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0027(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0027(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch y0 := z + 1; {
		case c(y0 < 0, "a"):
			tr += "0"
			tr += "+"
		default:
			tr += "1"
		case c(y0 < 2, "b"):
			tr += "2"
			tr += "+"
		case anyOf(y0, []int{1}...):
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch tv(z) {
			case lv(5, "c"), lv(9, "d"):
				tr += "A"
				if x%4 == 1 {
					goto done
				}
				fallthrough
			case lv(3, "e"):
				tr += "B"
				if x%3 == 2 {
					break sw
				}
				tr += "+"
				fallthrough
			case k0:
				tr += "C"
				fallthrough
			case lv(6, "f"):
				tr += "D"
				tr += "+"
				fallthrough
			default:
				tr += "E"
				if x%3 == 0 {
					break sw
				}
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0028() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0028(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0028(x int) (r string) {
sw:
	switch x {
	case 6:
		tr += "0"
		if x%3 == 0 {
			break
		}
		tr += "+"
	default:
		tr += "1"
	case 0, 10:
		tr += "2"
		if x%4 == 0 {
			goto done
		}
		switch y1 := x % 7; y1 {
		case lv(0, "a"):
			tr += "A"
			if x == 1 {
				return "rA"
			}
			tr += "+"
		case k2:
			tr += "B"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
		}
		tr += "+"
	case 2:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case 11:
		tr += "4"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0029() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0029(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0029(x int) (r string) {
	switch {
	case x < 10:
		tr += "0"
	default:
		tr += "1"
	case x < 10:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0030() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0030(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0030(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 1, "a"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case x < 9:
		tr += "1"
		tr += "+"
	case x < 10:
		tr += "2"
		tr += "+"
		fallthrough
	default:
		tr += "3"
		if x == 8 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0031() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0031(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0031(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 < 8, "a"):
		tr += "0"
		tr += "+"
		return "0"
	case c(y0 < 10, "b"):
		tr += "1"
		if x == 7 {
			return "r1"
		}
		return "1"
	case y0 > 9, anyOf(y0, []int{8}...):
		tr += "2"
		tr += "+"
		fallthrough
	default:
		tr += "3"
		switch x {
		default:
			tr += "A"
			fallthrough
		case 13:
			tr += "B"
			tr += "+"
		case lv(4, "c"):
			tr += "C"
			if x == 9 {
				return "rC"
			}
			tr += "+"
			fallthrough
		case lv(1, "d"), lv(7, "e"):
			tr += "D"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case lv(8, "f"):
			tr += "E"
			if x == 0 {
				panic("p")
			}
			tr += "+"
		}
		tr += "+"
		return "3"
	case y0 > 9:
		tr += "4"
		if x == 0 {
			panic("p")
		}
		tr += "+"
		return "4"
	}
}

func u0032() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0032(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0032(x int) (r string) {
	switch x {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case lv(8, "a"), 11:
		tr += "1"
		switch pv(x) {
		default:
			tr += "A"
			if x == 5 {
				return "rA"
			}
			tr += "+"
		case 2, true:
			tr += "B"
		}
		tr += "+"
	case lv(6, "b"):
		tr += "2"
		if x%3 == 0 {
			break
		}
		fallthrough
	case lv(5, "c"):
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0033() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0033(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0033(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case 5:
		tr += "0"
		switch pv(x) {
		case 2.5:
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 0:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		default:
			tr += "C"
			if x%3 == 1 {
				break
			}
			fallthrough
		case "t", uint8(1):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		return "0"
	case 10:
		tr += "1"
		if x == 5 {
			return "r1"
		}
		tr += "+"
		return "1"
	case 6:
		tr += "2"
		return "2"
	case 3:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "3"
	default:
		tr += "4"
		if x == 0 {
			return "r4"
		}
		tr += "+"
		return "4"
	}
}

func u0034() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0034(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0034(x int) (r string) {
	switch y0 := x % 7; y0 {
	case lv(6, "a"), lv(4, "b"):
		tr += "0"
		fallthrough
	case k5:
		tr += "1"
		if x == 3 {
			return "r1"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0035() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0035(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0035(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case lv(6, "a"):
		tr += "0"
		if x == 4 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case k5:
		tr += "1"
		tr += "+"
	default:
		tr += "2"
		tr += "+"
		fallthrough
	case k3:
		tr += "3"
		if x%3 == 1 {
			break
		}
		switch sv(x) {
		case "e", "b":
			tr += "A"
			tr += "+"
		case "f", "d":
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "m", "c":
			tr += "C"
			if x%3 == 0 {
				break
			}
		default:
			tr += "D"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		case "g":
			tr += "E"
			tr += "+"
		case "h":
			tr += "F"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		fallthrough
	case k6, k5:
		tr += "4"
	case 11, lv(6, "b"):
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0036() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0036(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0036(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	default:
		tr += "0"
		switch y1 := x % 7; y1 {
		case lv(2, "a"):
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case 10:
			tr += "B"
		}
		tr += "+"
	case ls("e", "b"):
		tr += "1"
		tr += "+"
	case ls("a", "c"):
		tr += "2"
		tr += "+"
	case ls("d", "d"):
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0037() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0037(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0037(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case y0 > 9:
			tr += "0"
			fallthrough
		case c(y0 < 6, "a"), c(y0 < 1, "b"):
			tr += "1"
			tr += "+"
		default:
			tr += "2"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0038() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0038(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0038(x int) (r string) {
	switch {
	case c(x < 10, "a"):
		tr += "0"
		switch x {
		default:
			tr += "A"
			if x == 8 {
				return "rA"
			}
			tr += "+"
		case lv(5, "b"):
			tr += "B"
			tr += "+"
			fallthrough
		case k3:
			tr += "C"
			fallthrough
		case lv(9, "c"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case 7:
			tr += "E"
		}
		tr += "+"
		fallthrough
	case c(x < 1, "d"):
		tr += "1"
		if x%3 == 0 {
			break
		}
	default:
		tr += "2"
		tr += "+"
	case x < 3:
		tr += "3"
	case func() bool { tr += "e"; return x > 1 }():
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0039() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0039(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0039(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 9, c(x < 0, "a"):
		tr += "0"
	case c(x < 4, "b"):
		tr += "1"
	case x < 4, x > 9:
		tr += "2"
		if x%3 == 1 {
			break
		}
	default:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0040() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0040(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0040(x int) (r string) {
	switch x {
	case 2:
		tr += "0"
		tr += "+"
	case 12:
		tr += "1"
	case 3:
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case 13:
		tr += "3"
	case 1, 8:
		tr += "4"
	case 5:
		tr += "5"
		switch {
		case x < 10:
			tr += "A"
		case x%2 == 0:
			tr += "B"
		default:
			tr += "C"
			fallthrough
		case c(x < 0, "a"):
			tr += "D"
		case c(x < 2, "b"):
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case c(x < 1, "c"):
			tr += "F"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0041() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0041(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0041(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case nil, 'r':
		tr += "0"
		tr += "+"
	case int32(1), uint8(1):
		tr += "1"
		if x == 5 {
			panic("p")
		}
	case int64(1):
		tr += "2"
	case 1:
		tr += "3"
		switch x {
		default:
			tr += "A"
		case 7:
			tr += "B"
			tr += "+"
		case 5, 3:
			tr += "C"
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0042() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0042(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0042(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
	case x%2 == 1:
		tr += "1"
		if x%3 == 2 {
			break
		}
		switch x {
		case 9, 3:
			tr += "A"
			tr += "+"
		case k6, 8:
			tr += "B"
		case lv(7, "a"), k7:
			tr += "C"
			fallthrough
		case lv(0, "b"), lv(8, "c"):
			tr += "D"
			if x%3 == 2 {
				break
			}
		case lv(1, "d"):
			tr += "E"
		}
		tr += "+"
		fallthrough
	case func() bool { tr += "e"; return x > 1 }(), x > 7:
		tr += "2"
		switch x {
		case k2, lv(5, "f"):
			tr += "A"
			if x == 7 {
				panic("p")
			}
			tr += "+"
		case 12:
			tr += "B"
			if x%3 == 1 {
				break
			}
			fallthrough
		case lv(2, "g"):
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case k9:
			tr += "D"
		case k6:
			tr += "E"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
		}
		fallthrough
	case func() bool { tr += "h"; return x > 8 }():
		tr += "3"
		switch pv(x) {
		case "s":
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case int64(1):
			tr += "B"
			if x == 4 {
				panic("p")
			}
			fallthrough
		case uint8(1):
			tr += "C"
		case 2.5:
			tr += "D"
			fallthrough
		case av(nil, "i"):
			tr += "E"
			tr += "+"
			fallthrough
		case 2:
			tr += "F"
		}
		tr += "+"
	case dv(x, 5) > 2:
		tr += "4"
		switch {
		case dv(x, 3) > 3:
			tr += "A"
			fallthrough
		case x < 3:
			tr += "B"
			tr += "+"
			fallthrough
		case x < 8:
			tr += "C"
		default:
			tr += "D"
			if x%4 == 1 {
				goto done
			}
		}
		fallthrough
	case c(x < 6, "j"), x > 9:
		tr += "5"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0043() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0043(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0043(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "g":
		tr += "0"
		if x == 4 {
			return "r0"
		}
	case "f":
		tr += "1"
		fallthrough
	case "l", "k":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch {
		case dv(x, 7) > 1, x < 4:
			tr += "A"
			tr += "+"
			fallthrough
		case c(x < 5, "a"):
			tr += "B"
			tr += "+"
			fallthrough
		default:
			tr += "C"
			if x == 7 {
				return "rC"
			}
			fallthrough
		case x < 7:
			tr += "D"
			tr += "+"
		}
	case "b":
		tr += "3"
		if x%3 == 0 {
			break
		}
		switch pv(x) {
		default:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case false:
			tr += "B"
		}
	default:
		tr += "4"
		if x%3 == 1 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0044() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0044(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0044(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(1, "a"):
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		switch {
		case x%2 == 0:
			tr += "A"
			if x%3 == 0 {
				break
			}
		case anyOf(x, []int{8}...), x < 0:
			tr += "B"
			tr += "+"
		case c(x >= 5, "b") && c(x < 8, "c"):
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case x < 8:
			tr += "D"
			if x == 7 {
				return "rD"
			}
		case anyOf(x, []int{0, 2}...):
			tr += "E"
		case c(x < 8, "d"):
			tr += "F"
			if x == 2 {
				panic("p")
			}
			tr += "+"
		}
		tr += "+"
	case 4, lv(4, "e"):
		tr += "2"
		tr += "+"
	case 0:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0045() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0045(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0045(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case lv(1, "a"), lv(6, "b"):
		tr += "1"
		switch tv(x) {
		case k5:
			tr += "A"
			tr += "+"
		case 12:
			tr += "B"
			tr += "+"
		case k4, k0:
			tr += "C"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		}
	case 3, 8:
		tr += "2"
		if x%3 == 0 {
			break
		}
		fallthrough
	case k2:
		tr += "3"
		if x == 4 {
			return "r3"
		}
	}
	tr += "."
	return "v"
}

func u0046() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0046(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0046(x int) (r string) {
	switch {
	default:
		tr += "0"
		switch y1 := x % 7; y1 {
		default:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case k1:
			tr += "B"
		case lv(3, "a"):
			tr += "C"
			fallthrough
		case lv(3, "b"), 5:
			tr += "D"
			tr += "+"
		case lv(4, "c"), 11:
			tr += "E"
		}
		fallthrough
	case x < 1:
		tr += "1"
		if x%3 == 2 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0047() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0047(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0047(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case c(x < 1, "a"):
		tr += "0"
		if x%3 == 0 {
			break
		}
		tr += "+"
	default:
		tr += "1"
	case func() bool { tr += "b"; return x > 7 }():
		tr += "2"
		if x%3 == 0 {
			break sw
		}
	case c(x < 3, "c"):
		tr += "3"
	case c(x < 6, "d"):
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0048() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0048(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0048(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		tr += "+"
	case 2:
		tr += "1"
	case 1.5:
		tr += "2"
	case int32(1):
		tr += "3"
	case av("s", "a"):
		tr += "4"
		tr += "+"
	case nil:
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0049() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0049(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0049(x int) (r string) {
	switch {
	case anyOf(x, []int{4}...):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "1"
	case anyOf(x, []int{7, 3, 3}...):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "2"
	case c(x < 0, "a"):
		tr += "3"
		switch {
		case x < 7, x < 6:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case x%2 == 0:
			tr += "B"
			tr += "+"
		}
		tr += "+"
		return "3"
	case c(x < 0, "b"), x > 10:
		tr += "4"
		tr += "+"
		return "4"
	}
}

func u0050() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0050(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0050(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "f":
		tr += "0"
		if x == 8 {
			return "r0"
		}
		switch pv(x) {
		case false, nil:
			tr += "A"
			tr += "+"
			fallthrough
		case 0:
			tr += "B"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case int32(1):
			tr += "C"
		}
		tr += "+"
		return "0"
	case "g":
		tr += "1"
		return "1"
	case "k", "h":
		tr += "2"
		return "2"
	default:
		tr += "3"
		switch {
		case c(x < 8, "a"):
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
		default:
			tr += "B"
			tr += "+"
		case func() bool { tr += "b"; return x > 5 }():
			tr += "C"
			if x == 6 {
				panic("p")
			}
		}
		return "3"
	}
}

func u0051() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0051(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0051(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		fallthrough
	case lv(1, "a"):
		tr += "1"
		if x == 8 {
			panic("p")
		}
		fallthrough
	case 10:
		tr += "2"
		fallthrough
	case 4:
		tr += "3"
		if x == 2 {
			return "r3"
		}
		tr += "+"
		fallthrough
	case k2:
		tr += "4"
		if x == 1 {
			panic("p")
		}
		tr += "+"
		return "4"
	case k8, 11:
		tr += "5"
		if x == 0 {
			return "r5"
		}
		switch {
		case func() bool { tr += "b"; return x > 4 }():
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case x%2 == 1, c(x < 1, "c"):
			tr += "B"
			tr += "+"
		case x < 8:
			tr += "C"
			if x == 9 {
				return "rC"
			}
			tr += "+"
		}
		return "5"
	}
}

func u0052() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0052(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0052(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 'r':
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case 2.5, 1.5:
		tr += "1"
	case uint8(1):
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0053() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0053(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0053(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z > 9:
			tr += "0"
		case z < 9:
			tr += "1"
			if i == 1 {
				break loop
			}
			fallthrough
		case c(z < 8, "a"):
			tr += "2"
			if x%3 == 1 {
				break
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0054() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0054(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0054(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		default:
			tr += "0"
		case true:
			tr += "1"
			fallthrough
		case "t":
			tr += "2"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0055() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0055(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0055(x int) (r string) {
	switch pv(x) {
	case av("s", "a"):
		tr += "0"
		tr += "+"
	case av(2, "b"):
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0056() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0056(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0056(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		switch {
		case dv(x, 0) > 0:
			tr += "A"
			tr += "+"
			fallthrough
		case x > 6:
			tr += "B"
			if x%3 == 1 {
				break
			}
		case dv(x, 6) > 2, dv(x, 7) > 2:
			tr += "C"
			if x%3 == 0 {
				break
			}
		case c(x >= 6, "a") && c(x < 9, "b"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		default:
			tr += "E"
			tr += "+"
			fallthrough
		case x < 0, func() bool { tr += "c"; return x > 5 }():
			tr += "F"
		}
		fallthrough
	case anyOf(x, []int{7, 8}...):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "1"
	}
}

func u0057() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0057(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0057(x int) (r string) {
	switch {
	case x > 3:
		tr += "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case c(x < 4, "a"), x < 8:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0058() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0058(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0058(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case 6, 2:
			tr += "0"
			if x%3 == 1 {
				continue
			}
			tr += "+"
		case 9:
			tr += "1"
			tr += "+"
		case 4, 3:
			tr += "2"
			switch tv(z) {
			case 4:
				tr += "A"
				if i == 1 {
					break loop
				}
				fallthrough
			case 11:
				tr += "B"
				if x == 5 {
					return "rB"
				}
				tr += "+"
			case 7:
				tr += "C"
				tr += "+"
			case 6:
				tr += "D"
				tr += "+"
			default:
				tr += "E"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0059() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0059(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0059(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case y0 < 1, y0 > 0:
		tr += "0"
		fallthrough
	case anyOf(y0, []int{7, 3, 2}...):
		tr += "1"
		switch pv(x) {
		case uint8(1):
			tr += "A"
			tr += "+"
		case av(2, "a"):
			tr += "B"
			tr += "+"
		case 1:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "s":
			tr += "D"
			fallthrough
		case av(1, "b"):
			tr += "E"
		case false, av(2, "c"):
			tr += "F"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case c(y0 >= 4, "d") && c(y0 < 7, "e"):
		tr += "2"
		if x == 2 {
			panic("p")
		}
		switch y1 := x % 7; y1 {
		default:
			tr += "A"
			if x == 2 {
				panic("p")
			}
		case 7:
			tr += "B"
		case 8, lv(2, "f"):
			tr += "C"
			if x == 8 {
				return "rC"
			}
			tr += "+"
		case k2, k6:
			tr += "D"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case k7, lv(1, "g"):
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case lv(7, "h"), 1:
			tr += "F"
		}
		fallthrough
	default:
		tr += "3"
		if x == 2 {
			panic("p")
		}
		return "3"
	}
}

func u0060() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0060(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0060(x int) (r string) {
	switch {
	case x < 2:
		tr += "0"
		tr += "+"
	case c(x < 2, "a"):
		tr += "1"
		if x%4 == 1 {
			goto done
		}
	default:
		tr += "2"
		if x == 7 {
			return "r2"
		}
		tr += "+"
	case c(x < 1, "b"):
		tr += "3"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0061() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0061(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0061(x int) (r string) {
	switch {
	case x < 9, c(x < 10, "a"):
		tr += "0"
	case x > 6:
		tr += "1"
	case c(x < 7, "b"):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case c(x < 5, "c"):
		tr += "3"
		if x%3 == 2 {
			break
		}
	case x%2 == 1, x%2 == 0:
		tr += "4"
		if x%3 == 2 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0062() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0062(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0062(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case lv(2, "a"):
			tr += "0"
			tr += "+"
		case lv(2, "b"):
			tr += "1"
			if x%3 == 0 {
				continue loop
			}
			tr += "+"
			fallthrough
		case k7, 13:
			tr += "2"
		case k4:
			tr += "3"
		case lv(9, "c"):
			tr += "4"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0063() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0063(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0063(x int) (r string) {
	switch y0 := x + 1; {
	default:
		tr += "0"
		fallthrough
	case c(y0 < 10, "a"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "1"
	}
}

func u0064() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0064(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0064(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 7:
		tr += "0"
		fallthrough
	case c(x < 5, "a"), x < 9:
		tr += "1"
	case dv(x, 5) > 3:
		tr += "2"
		switch {
		case c(x >= 8, "b") && c(x < 11, "c"):
			tr += "A"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
			fallthrough
		case x > 1:
			tr += "B"
			if x == 5 {
				return "rB"
			}
			fallthrough
		case x < 8, dv(x, 7) > 1:
			tr += "C"
		default:
			tr += "D"
			tr += "+"
		}
		tr += "+"
	case x < 0, c(x < 7, "d"):
		tr += "3"
		switch y1 := x % 7; y1 {
		default:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case k5:
			tr += "B"
			tr += "+"
		}
		tr += "+"
	default:
		tr += "4"
		tr += "+"
		fallthrough
	case c(x < 1, "e"), c(x < 0, "f"):
		tr += "5"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0065() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0065(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0065(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		switch pv(x) {
		case av(1, "a"), av(int64(1), "b"):
			tr += "A"
			tr += "+"
			fallthrough
		case 2.5:
			tr += "B"
			if x == 0 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case int64(1), nil:
			tr += "C"
			tr += "+"
		}
	case c(x < 8, "c"):
		tr += "1"
		if x%3 == 2 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0066() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0066(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0066(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x >= 2, "a") && c(x < 5, "b"):
		tr += "0"
		switch {
		case x < 4:
			tr += "A"
		case func() bool { tr += "c"; return x > 3 }(), c(x >= 5, "d") && c(x < 8, "e"):
			tr += "B"
			fallthrough
		case x < 4, x < 2:
			tr += "C"
			tr += "+"
			fallthrough
		case x < 1:
			tr += "D"
		}
	case dv(x, 3) > 1, x < 2:
		tr += "1"
	case x > 3, c(x >= 3, "f") && c(x < 6, "g"):
		tr += "2"
	case x%2 == 0:
		tr += "3"
	case c(x >= 6, "h") && c(x < 9, "i"):
		tr += "4"
	case c(x < 2, "j"), anyOf(x, []int{5}...):
		tr += "5"
		if x%3 == 2 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0067() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0067(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0067(x int) (r string) {
	defer rec(&r)
	switch x {
	case k4, k7:
		tr += "0"
		if x == 5 {
			return "r0"
		}
		tr += "+"
		fallthrough
	case lv(4, "a"):
		tr += "1"
		tr += "+"
		fallthrough
	case lv(7, "b"), lv(4, "c"):
		tr += "2"
		tr += "+"
	case lv(2, "d"):
		tr += "3"
		if x == 7 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case lv(8, "e"):
		tr += "4"
		if x == 9 {
			panic("p")
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0068() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0068(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0068(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case lv(1, "a"):
			tr += "0"
			tr += "+"
			fallthrough
		case lv(8, "b"):
			tr += "1"
			switch y1 := z + 1; {
			case y1%2 == 0:
				tr += "A"
				fallthrough
			case c(y1 < 7, "c"):
				tr += "B"
			case c(y1 < 1, "d"):
				tr += "C"
				if x == 0 {
					panic("p")
				}
				tr += "+"
			default:
				tr += "D"
				tr += "+"
			}
			tr += "+"
		case k9:
			tr += "2"
		case lv(7, "e"):
			tr += "3"
			if x%3 == 1 {
				continue loop
			}
			tr += "+"
			fallthrough
		case lv(5, "f"):
			tr += "4"
			if i == 1 {
				break loop
			}
			fallthrough
		default:
			tr += "5"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0069() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0069(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0069(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case k6:
			tr += "0"
			switch y1 := z % 7; y1 {
			case k1:
				tr += "A"
				if x%3 == 0 {
					break
				}
			case k5, k4:
				tr += "B"
				fallthrough
			case lv(0, "a"):
				tr += "C"
				if i == 1 {
					break loop
				}
			}
			tr += "+"
		case lv(3, "b"), k3:
			tr += "1"
			if i == 1 {
				break loop
			}
			tr += "+"
		case lv(6, "c"):
			tr += "2"
			switch y1 := z % 7; y1 {
			case 8:
				tr += "A"
			default:
				tr += "B"
				if x%3 == 0 {
					continue loop
				}
			case 2, 11:
				tr += "C"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
			case 12:
				tr += "D"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
			case 5, 4:
				tr += "E"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0070() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0070(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0070(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "c":
			tr += "0"
			if x%3 == 2 {
				continue loop
			}
			switch pv(z) {
			case nil:
				tr += "A"
			case 0:
				tr += "B"
			}
			tr += "+"
		case "i":
			tr += "1"
			if x == 0 {
				panic("p")
			}
			switch tv(z) {
			default:
				tr += "A"
				fallthrough
			case k4, lv(9, "a"):
				tr += "B"
				tr += "+"
				fallthrough
			case 5:
				tr += "C"
			case lv(1, "b"):
				tr += "D"
				if x%3 == 2 {
					break
				}
				tr += "+"
			}
			fallthrough
		case "g", "k":
			tr += "2"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0071() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0071(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0071(x int) (r string) {
sw:
	switch pv(x) {
	case av(int64(1), "a"):
		tr += "0"
		if x%3 == 0 {
			break sw
		}
		fallthrough
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0072() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0072(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0072(x int) (r string) {
	switch tv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case 4, 8:
		tr += "1"
		tr += "+"
		fallthrough
	case 6:
		tr += "2"
		tr += "+"
		return "2"
	case 3, 10:
		tr += "3"
		return "3"
	}
}

func u0073() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0073(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0073(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 5) > 0:
		tr += "0"
		if x%3 == 1 {
			break
		}
		fallthrough
	case x > 4:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0074() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0074(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0074(x int) (r string) {
sw:
	switch pv(x) {
	case "t":
		tr += "0"
		tr += "+"
	case 0:
		tr += "1"
	default:
		tr += "2"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0075() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0075(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0075(x int) (r string) {
	switch {
	case c(x < 10, "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case anyOf(x, []int{7}...):
		tr += "1"
		fallthrough
	case x < 3:
		tr += "2"
		fallthrough
	default:
		tr += "3"
		return "3"
	case x < 0:
		tr += "4"
		tr += "+"
		fallthrough
	case c(x >= 7, "b") && c(x < 10, "c"):
		tr += "5"
		return "5"
	}
}

func u0076() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0076(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0076(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x > 2:
		tr += "0"
		tr += "+"
		fallthrough
	case anyOf(x, []int{0, 6, 6}...), x%2 == 0:
		tr += "1"
		tr += "+"
		fallthrough
	case x > 4:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		case k2:
			tr += "A"
			if x%3 == 1 {
				break sw
			}
		case 2:
			tr += "B"
			if x == 9 {
				panic("p")
			}
			tr += "+"
		default:
			tr += "C"
			tr += "+"
		}
		tr += "+"
	default:
		tr += "3"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0077() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0077(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0077(x int) (r string) {
	switch tv(x) {
	case 13:
		tr += "0"
		tr += "+"
	case lv(0, "a"):
		tr += "1"
		tr += "+"
		fallthrough
	case k5, k4:
		tr += "2"
		tr += "+"
		fallthrough
	case 2:
		tr += "3"
		if x%3 == 2 {
			break
		}
	case lv(7, "b"):
		tr += "4"
		if x == 4 {
			return "r4"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0078() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0078(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0078(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case ls("c", "a"):
			tr += "0"
			switch z {
			case 8, 5:
				tr += "A"
				tr += "+"
				fallthrough
			case 10, 11:
				tr += "B"
				tr += "+"
				fallthrough
			case 4:
				tr += "C"
				if x%3 == 0 {
					continue
				}
				tr += "+"
			default:
				tr += "D"
				tr += "+"
				fallthrough
			case 9:
				tr += "E"
				tr += "+"
				fallthrough
			case 2, 13:
				tr += "F"
				tr += "+"
			}
			tr += "+"
		case ls("c", "b"):
			tr += "1"
			if x%3 == 0 {
				break
			}
		case "i":
			tr += "2"
			switch {
			case anyOf(z, []int{8, 0}...), z < 5:
				tr += "A"
				if x%3 == 1 {
					break
				}
				fallthrough
			case anyOf(z, []int{9, 8, 0}...):
				tr += "B"
				tr += "+"
				fallthrough
			case dv(z, 10) > 3, anyOf(z, []int{5, 4, 5}...):
				tr += "C"
				tr += "+"
				fallthrough
			case c(z < 7, "c"):
				tr += "D"
				tr += "+"
			case z < 10, z%2 == 1:
				tr += "E"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				fallthrough
			case z%2 == 0:
				tr += "F"
			}
			tr += "+"
		case ls("c", "d"):
			tr += "3"
		case "e":
			tr += "4"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0079() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0079(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0079(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case k9:
			tr += "0"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case k0:
			tr += "1"
			if i == 1 {
				break loop
			}
			tr += "+"
		case 10, lv(3, "a"):
			tr += "2"
			tr += "+"
		default:
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0080() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0080(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0080(x int) (r string) {
	switch sv(x) {
	case "e":
		tr += "0"
	case "b":
		tr += "1"
		if x == 4 {
			return "r1"
		}
	case "c", "g":
		tr += "2"
		switch tv(x) {
		default:
			tr += "A"
			if x%4 == 1 {
				goto done
			}
			tr += "+"
			fallthrough
		case 8, 10:
			tr += "B"
			tr += "+"
			fallthrough
		case 11, 12:
			tr += "C"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case 4:
			tr += "D"
			if x == 7 {
				return "rD"
			}
		case 0:
			tr += "E"
		}
		tr += "+"
	case "n", "i":
		tr += "3"
		if x%4 == 2 {
			goto done
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0081() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0081(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0081(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		fallthrough
	case x%2 == 1, c(x < 1, "a"):
		tr += "1"
		switch y1 := x + 1; {
		case y1%2 == 1:
			tr += "A"
			if x%3 == 0 {
				break
			}
			fallthrough
		case dv(y1, 3) > 1, y1 < 7:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
	case x > 3:
		tr += "2"
		if x%3 == 1 {
			break
		}
		fallthrough
	case anyOf(x, []int{5, 7, 8}...), x < 9:
		tr += "3"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0082() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0082(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0082(x int) (r string) {
	switch tv(x) {
	case lv(3, "a"), k6:
		tr += "0"
		switch pv(x) {
		case false:
			tr += "A"
			tr += "+"
			fallthrough
		case "s":
			tr += "B"
		case 1.5:
			tr += "C"
		case 1:
			tr += "D"
		case nil:
			tr += "E"
			tr += "+"
		}
		tr += "+"
	case 8:
		tr += "1"
		if x == 0 {
			return "r1"
		}
		tr += "+"
	case lv(2, "b"):
		tr += "2"
		if x == 8 {
			return "r2"
		}
		fallthrough
	default:
		tr += "3"
		fallthrough
	case lv(7, "c"):
		tr += "4"
	case 0:
		tr += "5"
		if x == 9 {
			return "r5"
		}
	}
	tr += "."
	return "v"
}

func u0083() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0083(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0083(x int) (r string) {
	defer rec(&r)
	switch x {
	case k7:
		tr += "0"
		fallthrough
	case k6:
		tr += "1"
		fallthrough
	case k1:
		tr += "2"
		switch {
		case x < 0:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case c(x < 5, "a"):
			tr += "B"
			if x%3 == 2 {
				break
			}
			fallthrough
		case c(x < 3, "b"), c(x < 1, "c"):
			tr += "C"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case x < 7:
			tr += "D"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
	case lv(6, "d"), k4:
		tr += "3"
		if x == 2 {
			panic("p")
		}
	case lv(6, "e"):
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0084() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0084(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0084(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case y0 < 10, anyOf(y0, []int{9}...):
		tr += "0"
		tr += "+"
		fallthrough
	case c(y0 < 3, "a"), y0 < 0:
		tr += "1"
		fallthrough
	case y0%2 == 0, y0 < 7:
		tr += "2"
	case y0 < 4:
		tr += "3"
		tr += "+"
	case c(y0 >= 6, "b") && c(y0 < 9, "c"), anyOf(y0, []int{8}...):
		tr += "4"
		tr += "+"
	case func() bool { tr += "d"; return y0 > 4 }(), dv(y0, 10) > 1:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0085() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0085(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0085(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case "t", uint8(1):
		tr += "0"
		if x%3 == 2 {
			break
		}
	case true:
		tr += "1"
		if x == 8 {
			panic("p")
		}
		fallthrough
	case 2:
		tr += "2"
		if x%3 == 1 {
			break
		}
	case "s":
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0086() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0086(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0086(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case int64(1):
			tr += "0"
			switch pv(z) {
			case int32(1):
				tr += "A"
				fallthrough
			case 1:
				tr += "B"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
				fallthrough
			case 1.5:
				tr += "C"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
			}
			fallthrough
		case 'r':
			tr += "1"
			tr += "+"
			fallthrough
		case true, "s":
			tr += "2"
		case uint8(1):
			tr += "3"
			if x == 2 {
				panic("p")
			}
			switch z {
			default:
				tr += "A"
				tr += "+"
				fallthrough
			case 0, 12:
				tr += "B"
				if x%3 == 2 {
					continue loop
				}
				tr += "+"
			}
			tr += "+"
			fallthrough
		case nil:
			tr += "4"
			switch {
			case z > 0, z < 1:
				tr += "A"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
			case z < 2:
				tr += "B"
				if x%3 == 2 {
					continue loop
				}
				tr += "+"
			case z < 0, z < 7:
				tr += "C"
				if x%3 == 0 {
					continue loop
				}
			default:
				tr += "D"
			}
		case "t", 1.5:
			tr += "5"
			if x == 0 {
				return "r5"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0087() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0087(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0087(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		default:
			tr += "0"
			switch sv(z) {
			case "f":
				tr += "A"
				if x == 3 {
					return "rA"
				}
			case ls("a", "a"):
				tr += "B"
				if x%3 == 2 {
					break
				}
				tr += "+"
			case "d", ls("e", "b"):
				tr += "C"
				fallthrough
			case ls("d", "c"):
				tr += "D"
				fallthrough
			case "l":
				tr += "E"
				if i == 1 {
					break loop
				}
			}
		case 2.5:
			tr += "1"
			if x%3 == 2 {
				break
			}
		case false, 1:
			tr += "2"
			if x%3 == 1 {
				break
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0088() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0088(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0088(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x + 1; {
	case dv(y0, 5) > 1:
		tr += "0"
		if x%3 == 2 {
			break sw
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case true:
			tr += "B"
			if x == 9 {
				panic("p")
			}
		case nil, av(1, "a"):
			tr += "C"
		}
	case y0%2 == 1:
		tr += "1"
		fallthrough
	default:
		tr += "2"
		if x%3 == 1 {
			break sw
		}
		fallthrough
	case y0 > 6:
		tr += "3"
		fallthrough
	case y0 < 8, y0 < 8:
		tr += "4"
		if x%3 == 2 {
			break
		}
		switch sv(x) {
		default:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case "d":
			tr += "B"
			fallthrough
		case "a":
			tr += "C"
			tr += "+"
		}
	case y0 > 2:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0089() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0089(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0089(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x + 1; {
	case y0 > 8:
		tr += "0"
		if x == 7 {
			return "r0"
		}
	case dv(y0, 2) > 0:
		tr += "1"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
		fallthrough
	case c(y0 < 10, "a"), func() bool { tr += "b"; return y0 > 2 }():
		tr += "2"
		if x%3 == 2 {
			break
		}
	case func() bool { tr += "c"; return y0 > 7 }(), y0%2 == 1:
		tr += "3"
		tr += "+"
	case c(y0 < 9, "d"), c(y0 < 7, "e"):
		tr += "4"
		if x%3 == 1 {
			break sw
		}
	}
	tr += "."
	return "v"
}

func u0090() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0090(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0090(x int) (r string) {
	switch x {
	case lv(0, "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case k2:
		tr += "1"
		fallthrough
	default:
		tr += "2"
		if x%3 == 0 {
			break
		}
		fallthrough
	case lv(9, "b"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0091() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0091(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0091(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		if x == 8 {
			panic("p")
		}
		tr += "+"
		return "0"
	case 1, av("s", "a"):
		tr += "1"
		fallthrough
	case av("s", "b"), false:
		tr += "2"
		return "2"
	case av("s", "c"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case av(true, "d"):
		tr += "4"
		tr += "+"
		return "4"
	}
}

func u0092() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0092(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0092(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		switch pv(x) {
		case 2.5, 2:
			tr += "A"
			fallthrough
		case true, false:
			tr += "B"
			if x%3 == 0 {
				break
			}
		case uint8(1), 1.5:
			tr += "C"
			if x == 9 {
				panic("p")
			}
			fallthrough
		case 1:
			tr += "D"
			tr += "+"
		case nil, 0:
			tr += "E"
			if x%3 == 1 {
				break
			}
		case int32(1):
			tr += "F"
			if x%3 == 0 {
				break
			}
		}
		return "0"
	case lv(4, "a"), lv(5, "b"):
		tr += "1"
		if x == 6 {
			panic("p")
		}
		return "1"
	}
}

func u0093() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0093(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0093(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case lv(5, "a"):
			tr += "0"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case lv(1, "b"), 8:
			tr += "1"
			fallthrough
		case k1:
			tr += "2"
		case lv(5, "c"):
			tr += "3"
			switch {
			case anyOf(z, []int{0, 5, 8}...):
				tr += "A"
				fallthrough
			case z%2 == 1:
				tr += "B"
				if x%3 == 0 {
					continue
				}
			default:
				tr += "C"
				if x%3 == 1 {
					break
				}
				tr += "+"
			case c(z < 4, "d"):
				tr += "D"
				fallthrough
			case c(z < 10, "e"):
				tr += "E"
			case c(z >= 7, "f") && c(z < 10, "g"):
				tr += "F"
				if x%3 == 0 {
					continue loop
				}
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0094() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0094(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0094(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z < 10, "a"):
			tr += "0"
		case z > 0:
			tr += "1"
			tr += "+"
			fallthrough
		default:
			tr += "2"
		case c(z >= 10, "b") && c(z < 13, "c"):
			tr += "3"
			if x%3 == 0 {
				break
			}
		case c(z < 2, "d"):
			tr += "4"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0095() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0095(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0095(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(9, "a"):
		tr += "0"
		fallthrough
	default:
		tr += "1"
		if x == 7 {
			panic("p")
		}
		fallthrough
	case k6:
		tr += "2"
		tr += "+"
		return "2"
	case lv(2, "b"), k7:
		tr += "3"
		switch sv(x) {
		case "k", "b":
			tr += "A"
			if x == 5 {
				panic("p")
			}
			fallthrough
		case "n":
			tr += "B"
			tr += "+"
			fallthrough
		case "i":
			tr += "C"
			tr += "+"
			fallthrough
		case "j":
			tr += "D"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case "m":
			tr += "E"
			if x == 9 {
				return "rE"
			}
		}
		tr += "+"
		fallthrough
	case 5, lv(4, "c"):
		tr += "4"
		if x == 6 {
			panic("p")
		}
		return "4"
	case 12, lv(7, "d"):
		tr += "5"
		return "5"
	}
}

func u0096() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0096(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0096(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
	case av(1, "a"):
		tr += "1"
	case av(int64(1), "b"):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case av(int64(1), "c"):
		tr += "3"
	case av(int64(1), "d"):
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0097() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0097(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0097(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case "d":
		tr += "0"
		tr += "+"
	case "a", "l":
		tr += "1"
		if x%3 == 0 {
			break sw
		}
	case "b", "e":
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0098() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0098(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0098(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k7:
		tr += "0"
	case lv(0, "a"):
		tr += "1"
		if x == 4 {
			panic("p")
		}
		tr += "+"
	case lv(5, "b"):
		tr += "2"
		switch pv(x) {
		case 1:
			tr += "A"
			if x%3 == 1 {
				break
			}
			fallthrough
		case true:
			tr += "B"
			if x%3 == 2 {
				break
			}
		case uint8(1), int32(1):
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		default:
			tr += "D"
			tr += "+"
			fallthrough
		case false:
			tr += "E"
		}
	case lv(3, "c"):
		tr += "3"
		fallthrough
	case lv(9, "d"):
		tr += "4"
		switch {
		case dv(x, 3) > 1:
			tr += "A"
		case dv(x, 10) > 3:
			tr += "B"
		default:
			tr += "C"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0099() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0099(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0099(x int) (r string) {
sw:
	switch x {
	case lv(9, "a"):
		tr += "0"
		if x%3 == 1 {
			break sw
		}
	default:
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
	case k6:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0100() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0100(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0100(x int) (r string) {
	switch tv(x) {
	case 6:
		tr += "0"
		if x == 6 {
			return "r0"
		}
		tr += "+"
		fallthrough
	case k9:
		tr += "1"
	case lv(2, "a"):
		tr += "2"
		tr += "+"
		fallthrough
	case 12:
		tr += "3"
		tr += "+"
		fallthrough
	case lv(3, "b"), 8:
		tr += "4"
		if x%3 == 0 {
			break
		}
	case lv(4, "c"):
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0101() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0101(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0101(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 8:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	default:
		tr += "1"
		if x%3 == 0 {
			break
		}
	case anyOf(x, []int{4, 7, 0}...):
		tr += "2"
	case dv(x, 1) > 0, x%2 == 1:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0102() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0102(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0102(x int) (r string) {
sw:
	switch x {
	case 11:
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	case 12:
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
		fallthrough
	case 10:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	default:
		tr += "3"
		if x == 5 {
			return "r3"
		}
		tr += "+"
	case 3:
		tr += "4"
		switch x {
		case k7:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case k4, lv(2, "a"):
			tr += "B"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case k1:
			tr += "C"
			fallthrough
		case lv(3, "b"):
			tr += "D"
			if x%3 == 2 {
				break
			}
		}
		tr += "+"
		fallthrough
	case 2, 9:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0103() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0103(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0103(x int) (r string) {
	switch pv(x) {
	case 1.5:
		tr += "0"
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0104() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0104(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0104(x int) (r string) {
	defer rec(&r)
sw:
	switch x {
	default:
		tr += "0"
		switch sv(x) {
		case "c", "a":
			tr += "A"
			if x == 2 {
				return "rA"
			}
			tr += "+"
			fallthrough
		case "k":
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case "m":
			tr += "C"
			fallthrough
		case "h":
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case "e", "f":
			tr += "E"
			tr += "+"
		}
	case k7:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case lv(6, "a"):
		tr += "2"
		if x == 5 {
			panic("p")
		}
		tr += "+"
	case k6:
		tr += "3"
		tr += "+"
	case lv(2, "b"):
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0105() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0105(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0105(x int) (r string) {
	defer rec(&r)
sw:
	switch x {
	case 7, lv(9, "a"):
		tr += "0"
		if x%4 == 1 {
			goto done
		}
		switch pv(x) {
		case 'r', true:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case av(nil, "b"):
			tr += "B"
		}
	case lv(7, "c"):
		tr += "1"
		if x == 5 {
			panic("p")
		}
		tr += "+"
	case lv(3, "d"):
		tr += "2"
		if x%3 == 1 {
			break sw
		}
	default:
		tr += "3"
		if x%4 == 2 {
			goto done
		}
		fallthrough
	case k6, lv(7, "e"):
		tr += "4"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0106() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0106(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0106(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case k4:
			tr += "0"
			if x == 9 {
				panic("p")
			}
			tr += "+"
		case lv(5, "a"), 2:
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		default:
			tr += "2"
			switch sv(z) {
			default:
				tr += "A"
				tr += "+"
			case ls("a", "b"):
				tr += "B"
			case "f":
				tr += "C"
			case "i":
				tr += "D"
				if x%3 == 2 {
					break
				}
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0107() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0107(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0107(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 3:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case k8:
		tr += "1"
		switch {
		case c(x < 4, "a"):
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			fallthrough
		case x < 1, c(x < 5, "b"):
			tr += "C"
			if x == 0 {
				panic("p")
			}
		}
		tr += "+"
	case lv(8, "c"), lv(0, "d"):
		tr += "2"
		switch sv(x) {
		case "l":
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case "e":
			tr += "B"
			fallthrough
		default:
			tr += "C"
			tr += "+"
		}
	case k0:
		tr += "3"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case lv(4, "e"):
		tr += "4"
		if x == 1 {
			panic("p")
		}
		tr += "+"
		fallthrough
	default:
		tr += "5"
		if x == 3 {
			return "r5"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0108() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0108(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0108(x int) (r string) {
	switch y0 := x + 1; {
	case y0 < 8:
		tr += "0"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case c(y0 < 9, "a"):
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0109() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0109(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0109(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch y0 := z + 1; {
		case dv(y0, 1) > 0:
			tr += "0"
			if x == 4 {
				panic("p")
			}
			fallthrough
		case dv(y0, 8) > 1, c(y0 >= 5, "a") && c(y0 < 8, "b"):
			tr += "1"
			switch pv(z) {
			case 2.5:
				tr += "A"
				if x%3 == 0 {
					break
				}
				tr += "+"
				fallthrough
			case nil, 1:
				tr += "B"
				fallthrough
			case uint8(1):
				tr += "C"
			case 1.5, 0:
				tr += "D"
			}
			tr += "+"
			fallthrough
		case y0 < 2:
			tr += "2"
			fallthrough
		case y0 > 8, c(y0 < 3, "c"):
			tr += "3"
			if x%3 == 2 {
				break sw
			}
		default:
			tr += "4"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0110() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0110(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0110(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case 13, 8:
			tr += "0"
			if x == 9 {
				return "r0"
			}
			tr += "+"
			fallthrough
		case 5:
			tr += "1"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0111() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0111(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0111(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 1:
		tr += "0"
		switch {
		case x > 10, c(x < 7, "a"):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case c(x < 6, "b"):
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		switch tv(x) {
		case k1:
			tr += "A"
			tr += "+"
			fallthrough
		case lv(9, "c"):
			tr += "B"
			tr += "+"
			fallthrough
		case 10, lv(6, "d"):
			tr += "C"
			fallthrough
		case 13:
			tr += "D"
			if x == 2 {
				return "rD"
			}
		}
		tr += "+"
		fallthrough
	case 'r', 1.5:
		tr += "2"
		tr += "+"
		fallthrough
	case "s":
		tr += "3"
		switch tv(x) {
		case 5, 9:
			tr += "A"
			fallthrough
		default:
			tr += "B"
		}
		tr += "+"
		fallthrough
	case "t", false:
		tr += "4"
		tr += "+"
		fallthrough
	case nil:
		tr += "5"
		switch {
		case c(x < 0, "e"):
			tr += "A"
			tr += "+"
		case x%2 == 1:
			tr += "B"
			tr += "+"
			fallthrough
		case x < 0:
			tr += "C"
			if x == 7 {
				return "rC"
			}
			tr += "+"
			fallthrough
		case c(x < 3, "f"):
			tr += "D"
			tr += "+"
			fallthrough
		case dv(x, 8) > 1:
			tr += "E"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0112() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0112(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0112(x int) (r string) {
	switch x {
	case 6:
		tr += "0"
		fallthrough
	case 7:
		tr += "1"
	case 8, 0:
		tr += "2"
	case 10:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0113() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0113(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0113(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		return "0"
	case x < 9:
		tr += "1"
		tr += "+"
		fallthrough
	case func() bool { tr += "a"; return x > 10 }():
		tr += "2"
		switch y1 := x % 7; y1 {
		case k0:
			tr += "A"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		case k4, k5:
			tr += "B"
		default:
			tr += "C"
		case lv(9, "b"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case lv(1, "c"):
			tr += "E"
		}
		tr += "+"
		return "2"
	}
}

func u0114() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0114(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0114(x int) (r string) {
	defer rec(&r)
	switch {
	case func() bool { tr += "a"; return x > 5 }(), c(x < 4, "b"):
		tr += "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		case 4, lv(5, "c"):
			tr += "A"
		case lv(4, "d"):
			tr += "B"
			if x%3 == 0 {
				break
			}
		case 3, lv(9, "e"):
			tr += "C"
		}
		tr += "+"
		fallthrough
	case c(x < 8, "f"):
		tr += "2"
		fallthrough
	case anyOf(x, []int{2, 1, 0}...):
		tr += "3"
		tr += "+"
	case c(x < 3, "g"), c(x >= 10, "h") && c(x < 13, "i"):
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0115() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0115(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0115(x int) (r string) {
	switch sv(x) {
	case "k":
		tr += "0"
		tr += "+"
	case "m":
		tr += "1"
		if x == 2 {
			return "r1"
		}
		tr += "+"
		fallthrough
	case "f", "l":
		tr += "2"
		fallthrough
	case "a", "d":
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0116() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0116(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0116(x int) (r string) {
	switch tv(x) {
	case k7:
		tr += "0"
		tr += "+"
		fallthrough
	case lv(3, "a"), lv(8, "b"):
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0117() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0117(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0117(x int) (r string) {
sw:
	switch {
	case x > 3:
		tr += "0"
		tr += "+"
	case c(x < 1, "a"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case anyOf(x, []int{8, 0}...):
		tr += "2"
		tr += "+"
	default:
		tr += "3"
		if x == 6 {
			return "r3"
		}
		fallthrough
	case c(x < 5, "b"), x < 4:
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		fallthrough
	case c(x >= 10, "c") && c(x < 13, "d"), c(x < 3, "e"):
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0118() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0118(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0118(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 4, anyOf(x, []int{1, 8}...):
		tr += "0"
	case x < 7, dv(x, 8) > 0:
		tr += "1"
		if x%3 == 2 {
			break
		}
	case c(x < 6, "a"), dv(x, 7) > 0:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case c(x >= 10, "b") && c(x < 13, "c"):
		tr += "3"
		if x == 1 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0119() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0119(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0119(x int) (r string) {
	switch y0 := x + 1; {
	case y0 < 0:
		tr += "0"
		if x == 0 {
			return "r0"
		}
		tr += "+"
		fallthrough
	case y0 < 2:
		tr += "1"
		tr += "+"
		return "1"
	case c(y0 < 9, "a"):
		tr += "2"
		return "2"
	default:
		tr += "3"
		switch {
		case x < 7:
			tr += "A"
			tr += "+"
		case x < 3:
			tr += "B"
			if x%3 == 0 {
				break
			}
		default:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case x > 2:
			tr += "D"
			tr += "+"
		case x > 4:
			tr += "E"
		case c(x < 6, "b"):
			tr += "F"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += "+"
		return "3"
	}
}

func u0120() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0120(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0120(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case anyOf(y0, []int{3, 1}...), c(y0 < 10, "a"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case dv(y0, 8) > 2, c(y0 < 1, "b"):
		tr += "1"
		if x%3 == 0 {
			break
		}
	case y0 < 9:
		tr += "2"
		fallthrough
	case c(y0 >= 9, "c") && c(y0 < 12, "d"), y0%2 == 1:
		tr += "3"
		if x%3 == 0 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0121() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0121(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0121(x int) (r string) {
	switch y0 := x % 7; y0 {
	case 9:
		tr += "0"
		if x == 1 {
			return "r0"
		}
	case lv(1, "a"):
		tr += "1"
		if x%3 == 1 {
			break
		}
	case 8:
		tr += "2"
		fallthrough
	case k5, k1:
		tr += "3"
		switch x {
		case k9:
			tr += "A"
			tr += "+"
		case lv(0, "b"), k2:
			tr += "B"
		case 7:
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case lv(8, "c"):
			tr += "D"
			tr += "+"
		}
		tr += "+"
	case k3:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0122() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0122(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0122(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 0, c(z < 4, "a"):
			tr += "0"
			if x%3 == 2 {
				continue
			}
		default:
			tr += "1"
			tr += "+"
			fallthrough
		case func() bool { tr += "b"; return z > 1 }(), z > 10:
			tr += "2"
			if x%3 == 1 {
				continue loop
			}
		case z < 10:
			tr += "3"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case anyOf(z, []int{6}...):
			tr += "4"
			switch pv(z) {
			case false:
				tr += "A"
			case av(2.5, "c"), int64(1):
				tr += "B"
				tr += "+"
			case true:
				tr += "C"
				if x%3 == 1 {
					continue loop
				}
			case av(nil, "d"):
				tr += "D"
				if x%3 == 0 {
					break
				}
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0123() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0123(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0123(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 0, "a"):
		tr += "0"
		if x%4 == 0 {
			goto done
		}
	case dv(x, 2) > 3:
		tr += "1"
	default:
		tr += "2"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0124() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0124(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0124(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 0, 5:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case 9:
		tr += "1"
		if x == 0 {
			panic("p")
		}
	case 12:
		tr += "2"
		if x%3 == 2 {
			break
		}
	case 1, 6:
		tr += "3"
	case 11, 13:
		tr += "4"
		switch sv(x) {
		default:
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case "i", "g":
			tr += "B"
			tr += "+"
		}
	case 7:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0125() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0125(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0125(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case lv(5, "a"):
		tr += "0"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case lv(9, "b"), k8:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case 4, k3:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0126() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0126(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0126(x int) (r string) {
	switch x {
	case 12:
		tr += "0"
		if x == 7 {
			return "r0"
		}
		tr += "+"
	case 0, 1:
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case 6:
		tr += "2"
	case 3:
		tr += "3"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case 2, 11:
		tr += "4"
		if x == 3 {
			return "r4"
		}
		tr += "+"
		fallthrough
	case 9:
		tr += "5"
		if x == 9 {
			return "r5"
		}
		switch y1 := x + 1; {
		case c(y1 < 6, "a"):
			tr += "A"
			tr += "+"
		case func() bool { tr += "b"; return y1 > 2 }():
			tr += "B"
			fallthrough
		case c(y1 < 1, "c"), c(y1 >= 7, "d") && c(y1 < 10, "e"):
			tr += "C"
		case anyOf(y1, []int{9, 3, 7}...):
			tr += "D"
		}
	}
	tr += "."
	return "v"
}

func u0127() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0127(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0127(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "i", "n":
			tr += "0"
			tr += "+"
			fallthrough
		default:
			tr += "1"
			if x%4 == 2 {
				goto done
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0128() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0128(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0128(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case uint8(1), av(1, "a"):
		tr += "0"
		if x%4 == 0 {
			goto done
		}
	case 0, av(true, "b"):
		tr += "1"
		if x == 3 {
			return "r1"
		}
		tr += "+"
	case int64(1), 1:
		tr += "2"
		switch tv(x) {
		default:
			tr += "A"
			fallthrough
		case 13:
			tr += "B"
			tr += "+"
		}
		tr += "+"
	case 'r':
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		case 7:
			tr += "A"
			if x == 0 {
				return "rA"
			}
		case 9, 10:
			tr += "B"
			if x%3 == 2 {
				break
			}
		case 8:
			tr += "C"
		case 4, 13:
			tr += "D"
			tr += "+"
		case 0, 2:
			tr += "E"
			if x == 5 {
				panic("p")
			}
		case 11, 5:
			tr += "F"
			tr += "+"
		}
	case 2.5:
		tr += "4"
		tr += "+"
	case av(int64(1), "c"):
		tr += "5"
		if x%3 == 2 {
			break
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0129() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0129(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0129(x int) (r string) {
sw:
	switch pv(x) {
	case 2.5:
		tr += "0"
	case 0, int32(1):
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		switch sv(x) {
		default:
			tr += "A"
			tr += "+"
		case "i":
			tr += "B"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0130() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0130(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0130(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(4, "a"), lv(4, "b"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case lv(7, "c"), lv(8, "d"):
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case 2:
		tr += "2"
		switch {
		case c(x < 0, "e"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case c(x < 1, "f"):
			tr += "B"
		default:
			tr += "C"
		case x > 4, dv(x, 4) > 3:
			tr += "D"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case c(x < 1, "g"):
			tr += "E"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
	case lv(2, "h"):
		tr += "3"
		switch {
		case x < 2:
			tr += "A"
			tr += "+"
		case func() bool { tr += "i"; return x > 10 }():
			tr += "B"
			tr += "+"
			fallthrough
		case x < 0:
			tr += "C"
			tr += "+"
		}
	case k8:
		tr += "4"
		if x%3 == 1 {
			break
		}
	case k7:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0131() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0131(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0131(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	default:
		tr += "0"
		tr += "+"
		return "0"
	case c(y0 < 4, "a"):
		tr += "1"
		if x == 9 {
			panic("p")
		}
		tr += "+"
		return "1"
	case y0 < 9, y0 < 7:
		tr += "2"
		switch {
		case x > 5:
			tr += "A"
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += "+"
		return "2"
	case y0 < 7, c(y0 < 7, "b"):
		tr += "3"
		tr += "+"
		return "3"
	case dv(y0, 5) > 2:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch y1 := x + 1; {
		case c(y1 < 7, "c"), c(y1 >= 8, "d") && c(y1 < 11, "e"):
			tr += "A"
			tr += "+"
		case y1 < 7, y1%2 == 0:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		default:
			tr += "C"
			if x == 6 {
				panic("p")
			}
		}
		return "4"
	case y0 < 10:
		tr += "5"
		if x == 4 {
			return "r5"
		}
		tr += "+"
		return "5"
	}
}

func u0132() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0132(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0132(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case ls("c", "a"):
			tr += "0"
			if x == 0 {
				return "r0"
			}
			fallthrough
		default:
			tr += "1"
			tr += "+"
			fallthrough
		case "d", "a":
			tr += "2"
			tr += "+"
			fallthrough
		case "j", "n":
			tr += "3"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0133() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0133(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0133(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case int32(1), uint8(1):
		tr += "0"
		return "0"
	case 1:
		tr += "1"
		switch sv(x) {
		default:
			tr += "A"
			fallthrough
		case "a":
			tr += "B"
			fallthrough
		case "k":
			tr += "C"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		return "1"
	case nil:
		tr += "2"
		if x == 5 {
			return "r2"
		}
		switch sv(x) {
		case "h":
			tr += "A"
			tr += "+"
		case "i":
			tr += "B"
			tr += "+"
		case "a", "f":
			tr += "C"
			tr += "+"
		case "m":
			tr += "D"
			tr += "+"
		case "l":
			tr += "E"
		}
		return "2"
	default:
		tr += "3"
		tr += "+"
		return "3"
	case 'r':
		tr += "4"
		switch {
		default:
			tr += "A"
			if x == 3 {
				return "rA"
			}
		case x%2 == 1:
			tr += "B"
		case c(x >= 1, "a") && c(x < 4, "b"):
			tr += "C"
			if x == 5 {
				return "rC"
			}
			tr += "+"
		case x < 3, anyOf(x, []int{0, 1}...):
			tr += "D"
			tr += "+"
		case x%2 == 0:
			tr += "E"
			tr += "+"
		case c(x >= 9, "c") && c(x < 12, "d"):
			tr += "F"
			tr += "+"
		}
		return "4"
	case 0:
		tr += "5"
		return "5"
	}
}

func u0134() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0134(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0134(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case lv(4, "a"), 9:
			tr += "0"
			if x%3 == 2 {
				break
			}
			tr += "+"
		default:
			tr += "1"
			if i == 1 {
				break loop
			}
			switch {
			case z%2 == 0:
				tr += "A"
				if x%3 == 2 {
					continue loop
				}
				tr += "+"
			default:
				tr += "B"
				tr += "+"
			}
			fallthrough
		case lv(0, "b"):
			tr += "2"
			if x%3 == 2 {
				break
			}
			switch {
			case z < 4:
				tr += "A"
				tr += "+"
			default:
				tr += "B"
				if x%3 == 2 {
					break
				}
				tr += "+"
				fallthrough
			case dv(z, 4) > 2:
				tr += "C"
				tr += "+"
			}
		case 6, lv(0, "c"):
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0135() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0135(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0135(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case dv(z, 10) > 2, z%2 == 0:
			tr += "0"
			if x == 7 {
				return "r0"
			}
			tr += "+"
			fallthrough
		case func() bool { tr += "a"; return z > 1 }():
			tr += "1"
			tr += "+"
			fallthrough
		case c(z < 8, "b"), z > 2:
			tr += "2"
			tr += "+"
		default:
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0136() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0136(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0136(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch {
		case func() bool { tr += "a"; return z > 6 }():
			tr += "0"
			if x%3 == 0 {
				break sw
			}
			fallthrough
		case z > 3:
			tr += "1"
			switch tv(z) {
			case k0, lv(9, "b"):
				tr += "A"
				fallthrough
			case 1, k3:
				tr += "B"
				if x%3 == 0 {
					continue
				}
				tr += "+"
				fallthrough
			case 12, lv(6, "c"):
				tr += "C"
				if x%3 == 2 {
					break
				}
			case lv(7, "d"):
				tr += "D"
			case lv(3, "e"):
				tr += "E"
				if x%3 == 0 {
					break sw
				}
				fallthrough
			case lv(2, "f"), lv(1, "g"):
				tr += "F"
				if x%3 == 1 {
					break sw
				}
				tr += "+"
			}
			fallthrough
		default:
			tr += "2"
			tr += "+"
			fallthrough
		case z%2 == 0:
			tr += "3"
			if x%3 == 2 {
				break sw
			}
			fallthrough
		case anyOf(z, []int{8}...):
			tr += "4"
			if x%3 == 0 {
				continue loop
			}
			tr += "+"
			fallthrough
		case z < 2:
			tr += "5"
			if i == 1 {
				break loop
			}
			switch {
			case z < 8, z > 10:
				tr += "A"
				fallthrough
			default:
				tr += "B"
				fallthrough
			case c(z < 7, "h"):
				tr += "C"
				if x == 0 {
					panic("p")
				}
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0137() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0137(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0137(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		default:
			tr += "0"
			switch {
			default:
				tr += "A"
				tr += "+"
			case dv(z, 4) > 2:
				tr += "B"
			}
			fallthrough
		case "n", "l":
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "b", "a":
			tr += "2"
			tr += "+"
			fallthrough
		case "e":
			tr += "3"
			if x%3 == 1 {
				continue loop
			}
			tr += "+"
			fallthrough
		case "i":
			tr += "4"
			if i == 1 {
				break loop
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0138() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0138(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0138(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch {
		case z > 5:
			tr += "0"
			tr += "+"
			fallthrough
		case c(z < 8, "a"):
			tr += "1"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
			fallthrough
		case dv(z, 9) > 0:
			tr += "2"
			if i == 1 {
				break loop
			}
		case func() bool { tr += "b"; return z > 5 }():
			tr += "3"
			if x == 4 {
				return "r3"
			}
			fallthrough
		case z%2 == 0, anyOf(z, []int{7, 9, 3}...):
			tr += "4"
			tr += "+"
			fallthrough
		case z > 0, z%2 == 1:
			tr += "5"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0139() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0139(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0139(x int) (r string) {
	switch sv(x) {
	case ls("b", "a"):
		tr += "0"
		switch y1 := x + 1; {
		case y1 > 10, y1 > 9:
			tr += "A"
			if x == 4 {
				return "rA"
			}
			tr += "+"
		default:
			tr += "B"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case y1%2 == 0, y1 < 4:
			tr += "C"
		case y1%2 == 1, anyOf(y1, []int{5}...):
			tr += "D"
			tr += "+"
		case c(y1 < 8, "b"):
			tr += "E"
			tr += "+"
			fallthrough
		case y1%2 == 1:
			tr += "F"
			tr += "+"
		}
		tr += "+"
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0140() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0140(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0140(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case lv(7, "a"), lv(5, "b"):
			tr += "0"
			fallthrough
		case 3, 7:
			tr += "1"
		case k3, k4:
			tr += "2"
			if x%4 == 0 {
				goto done
			}
			fallthrough
		case k1, lv(3, "c"):
			tr += "3"
			if x == 1 {
				return "r3"
			}
			tr += "+"
		case lv(1, "d"):
			tr += "4"
			switch z {
			case lv(3, "e"):
				tr += "A"
				fallthrough
			case lv(7, "f"), lv(5, "g"):
				tr += "B"
				if x%4 == 1 {
					goto done
				}
				fallthrough
			case lv(1, "h"):
				tr += "C"
				tr += "+"
				fallthrough
			case lv(8, "i"):
				tr += "D"
				if x == 7 {
					return "rD"
				}
				fallthrough
			case lv(7, "j"), lv(7, "k"):
				tr += "E"
				if x%3 == 0 {
					continue loop
				}
				fallthrough
			case k8:
				tr += "F"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0141() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0141(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0141(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case k2:
		tr += "0"
		if x == 6 {
			panic("p")
		}
		switch {
		case x > 8:
			tr += "A"
			fallthrough
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case anyOf(x, []int{8}...), c(x < 4, "a"):
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
		return "0"
	case lv(4, "b"), lv(4, "c"):
		tr += "1"
		if x == 9 {
			return "r1"
		}
		return "1"
	case lv(1, "d"), k9:
		tr += "2"
		if x == 4 {
			return "r2"
		}
		return "2"
	default:
		tr += "3"
		return "3"
	}
}

func u0142() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0142(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0142(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 2:
			tr += "0"
			tr += "+"
		case z < 4, c(z < 9, "a"):
			tr += "1"
			tr += "+"
			fallthrough
		default:
			tr += "2"
			if x == 5 {
				panic("p")
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0143() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0143(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0143(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	case c(x < 3, "a"):
		tr += "1"
		if x == 6 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case x < 7:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0144() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0144(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0144(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case 2:
			tr += "0"
		case false:
			tr += "1"
		case "s", int64(1):
			tr += "2"
			if x == 6 {
				panic("p")
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0145() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0145(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0145(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		default:
			tr += "0"
			if x%4 == 0 {
				goto done
			}
		case 9:
			tr += "1"
			switch sv(z) {
			case "n", "m":
				tr += "A"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				fallthrough
			case "l", "e":
				tr += "B"
				tr += "+"
				fallthrough
			case "a":
				tr += "C"
				if x == 9 {
					panic("p")
				}
				tr += "+"
				fallthrough
			case "c":
				tr += "D"
				tr += "+"
			}
			fallthrough
		case 12:
			tr += "2"
			if x%3 == 0 {
				continue
			}
		case 4:
			tr += "3"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0146() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0146(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0146(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k1:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	default:
		tr += "1"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0147() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0147(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0147(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case false, "t":
			tr += "0"
			if x%3 == 2 {
				break
			}
			switch pv(z) {
			default:
				tr += "A"
				fallthrough
			case "t", 0:
				tr += "B"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
			case 'r', "s":
				tr += "C"
				if x == 9 {
					return "rC"
				}
				tr += "+"
				fallthrough
			case int32(1):
				tr += "D"
				if x%3 == 2 {
					continue loop
				}
			case nil, true:
				tr += "E"
				if x == 8 {
					panic("p")
				}
			}
		default:
			tr += "1"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case 2:
			tr += "2"
			fallthrough
		case "s":
			tr += "3"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case 'r':
			tr += "4"
			if x == 2 {
				panic("p")
			}
			tr += "+"
		case int32(1):
			tr += "5"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0148() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0148(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0148(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch sv(z) {
		case ls("c", "a"), "d":
			tr += "0"
			tr += "+"
		case "e":
			tr += "1"
			if x%3 == 2 {
				break sw
			}
			fallthrough
		case ls("e", "b"):
			tr += "2"
			tr += "+"
			fallthrough
		case "g":
			tr += "3"
			if x%4 == 1 {
				goto done
			}
		case "l":
			tr += "4"
			tr += "+"
			fallthrough
		case ls("a", "c"), ls("a", "d"):
			tr += "5"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0149() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0149(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0149(x int) (r string) {
sw:
	switch y0 := x % 7; y0 {
	case 9:
		tr += "0"
	case 5:
		tr += "1"
		switch y1 := x % 7; y1 {
		case 0:
			tr += "A"
			tr += "+"
		case 11:
			tr += "B"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
			fallthrough
		case 6, 4:
			tr += "C"
		case 10:
			tr += "D"
			fallthrough
		case 3, 7:
			tr += "E"
			tr += "+"
		}
	case 7:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case 4:
		tr += "3"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0150() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0150(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0150(x int) (r string) {
	switch tv(x) {
	case 13:
		tr += "0"
		if x == 0 {
			return "r0"
		}
		fallthrough
	default:
		tr += "1"
		tr += "+"
	case 5:
		tr += "2"
		fallthrough
	case lv(8, "a"):
		tr += "3"
		switch pv(x) {
		case uint8(1):
			tr += "A"
			tr += "+"
		case av(nil, "b"), 2:
			tr += "B"
		case av(1, "c"), "s":
			tr += "C"
			tr += "+"
		case true:
			tr += "D"
			tr += "+"
			fallthrough
		default:
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0151() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0151(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0151(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 6:
			tr += "0"
			switch z {
			case lv(1, "a"), 10:
				tr += "A"
				if x%3 == 1 {
					continue loop
				}
				tr += "+"
			case lv(7, "b"):
				tr += "B"
			default:
				tr += "C"
				tr += "+"
			}
			fallthrough
		case z < 9:
			tr += "1"
			fallthrough
		case z < 4:
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch pv(z) {
			case int64(1):
				tr += "A"
				tr += "+"
			case false, 1.5:
				tr += "B"
				tr += "+"
				fallthrough
			case nil:
				tr += "C"
			case true, 0:
				tr += "D"
			}
			fallthrough
		case anyOf(z, []int{8, 4}...), dv(z, 8) > 0:
			tr += "3"
			tr += "+"
		default:
			tr += "4"
			if x == 0 {
				panic("p")
			}
			fallthrough
		case c(z < 6, "c"), z < 0:
			tr += "5"
			if x%3 == 2 {
				break
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0152() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0152(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0152(x int) (r string) {
	switch {
	default:
		tr += "0"
		if x%4 == 0 {
			goto done
		}
	case c(x < 0, "a"), x < 6:
		tr += "1"
	case anyOf(x, []int{6}...):
		tr += "2"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0153() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0153(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0153(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case anyOf(y0, []int{3, 7, 3}...):
			tr += "0"
			if x%3 == 0 {
				continue
			}
		case c(y0 < 10, "a"), y0 < 5:
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case c(y0 >= 8, "b") && c(y0 < 11, "c"):
			tr += "2"
		case func() bool { tr += "d"; return y0 > 8 }():
			tr += "3"
			switch y1 := z + 1; {
			default:
				tr += "A"
				if x%3 == 2 {
					continue loop
				}
				fallthrough
			case anyOf(y1, []int{7}...):
				tr += "B"
				if x%3 == 0 {
					break
				}
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0154() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0154(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0154(x int) (r string) {
	switch sv(x) {
	default:
		tr += "0"
		if x%3 == 0 {
			break
		}
	case "f":
		tr += "1"
	case "l", "i":
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0155() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0155(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0155(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		switch {
		case x < 2, x < 4:
			tr += "A"
			if x == 7 {
				return "rA"
			}
		case x < 9:
			tr += "B"
		case x > 1:
			tr += "C"
			tr += "+"
		case func() bool { tr += "a"; return x > 3 }():
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += "+"
	case 10:
		tr += "1"
	case 9, 2:
		tr += "2"
		tr += "+"
		fallthrough
	case 4, 7:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0156() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0156(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0156(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "a", "k":
			tr += "0"
			if x == 2 {
				panic("p")
			}
			switch y1 := z % 7; y1 {
			case lv(5, "a"):
				tr += "A"
				if x == 8 {
					panic("p")
				}
			case k9, lv(2, "b"):
				tr += "B"
				if x%3 == 2 {
					break
				}
			case k5:
				tr += "C"
				tr += "+"
			case lv(4, "c"), lv(2, "d"):
				tr += "D"
				tr += "+"
			}
		case "f", "j":
			tr += "1"
			tr += "+"
		case "i":
			tr += "2"
			switch y1 := z % 7; y1 {
			case k7:
				tr += "A"
				tr += "+"
				fallthrough
			case lv(9, "e"):
				tr += "B"
				if x%3 == 2 {
					continue loop
				}
				fallthrough
			case lv(3, "f"):
				tr += "C"
				tr += "+"
				fallthrough
			case 13:
				tr += "D"
			}
			tr += "+"
		case "c":
			tr += "3"
			if i == 1 {
				break loop
			}
			fallthrough
		case "n", "m":
			tr += "4"
			if x == 1 {
				panic("p")
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0157() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0157(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0157(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case int64(1):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	case "s":
		tr += "1"
		fallthrough
	default:
		tr += "2"
		tr += "+"
		return "2"
	case true:
		tr += "3"
		tr += "+"
		fallthrough
	case 0:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case uint8(1):
		tr += "5"
		if x == 8 {
			panic("p")
		}
		tr += "+"
		return "5"
	}
}

func u0158() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0158(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0158(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case 10:
		tr += "0"
		if x == 3 {
			panic("p")
		}
		fallthrough
	case 12, 13:
		tr += "1"
		if x == 4 {
			panic("p")
		}
		tr += "+"
	case 4, 0:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	default:
		tr += "3"
		tr += "+"
	case 8, 1:
		tr += "4"
	case 11:
		tr += "5"
		switch pv(x) {
		case av("s", "a"):
			tr += "A"
		case 2.5:
			tr += "B"
			if x%3 == 0 {
				break
			}
		case int64(1):
			tr += "C"
			fallthrough
		default:
			tr += "D"
			tr += "+"
			fallthrough
		case "t":
			tr += "E"
			if x%4 == 0 {
				goto done
			}
			fallthrough
		case 0:
			tr += "F"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0159() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0159(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0159(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		fallthrough
	case c(x < 9, "a"):
		tr += "1"
		if x%4 == 0 {
			goto done
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0160() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0160(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0160(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		default:
			tr += "0"
			if i == 1 {
				break loop
			}
			tr += "+"
		case c(y0 >= 9, "a") && c(y0 < 12, "b"):
			tr += "1"
			tr += "+"
			fallthrough
		case dv(y0, 8) > 1:
			tr += "2"
			switch z {
			default:
				tr += "A"
			case lv(3, "c"):
				tr += "B"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0161() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0161(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0161(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case c(x >= 3, "a") && c(x < 6, "b"):
		tr += "0"
		switch y1 := x + 1; {
		case y1%2 == 1, y1%2 == 1:
			tr += "A"
			tr += "+"
		case y1 < 6:
			tr += "B"
			if x%3 == 1 {
				break
			}
		case dv(y1, 8) > 3:
			tr += "C"
		}
	case x < 1, c(x < 2, "c"):
		tr += "1"
		tr += "+"
	case c(x < 7, "d"):
		tr += "2"
		if x%3 == 2 {
			break sw
		}
		fallthrough
	case x < 10, c(x >= 4, "e") && c(x < 7, "f"):
		tr += "3"
		if x%3 == 1 {
			break
		}
	case x < 1, dv(x, 9) > 0:
		tr += "4"
		switch pv(x) {
		case 2, int64(1):
			tr += "A"
		case 0, true:
			tr += "B"
			tr += "+"
		case int32(1), "t":
			tr += "C"
			if x == 4 {
				return "rC"
			}
		case false:
			tr += "D"
			if x%3 == 1 {
				break
			}
		default:
			tr += "E"
			if x%4 == 1 {
				goto done
			}
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0162() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0162(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0162(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 7:
		tr += "0"
		tr += "+"
		return "0"
	default:
		tr += "1"
		if x == 4 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case dv(x, 6) > 3, c(x < 8, "a"):
		tr += "2"
		if x == 7 {
			panic("p")
		}
		return "2"
	}
}

func u0163() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0163(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0163(x int) (r string) {
	defer rec(&r)
	switch {
	case func() bool { tr += "a"; return x > 9 }():
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case anyOf(x, []int{6}...):
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case x < 1:
		tr += "2"
		tr += "+"
		fallthrough
	case x < 3:
		tr += "3"
		if x == 5 {
			panic("p")
		}
	case x%2 == 0:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0164() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0164(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0164(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case y0 > 8:
		tr += "0"
		if x%4 == 2 {
			goto done
		}
		tr += "+"
	case dv(y0, 3) > 2:
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0165() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0165(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0165(x int) (r string) {
	switch x {
	case 3, 2:
		tr += "0"
	case 0:
		tr += "1"
	default:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0166() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0166(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0166(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
	case "s":
		tr += "1"
		fallthrough
	case 2.5:
		tr += "2"
		if x%4 == 0 {
			goto done
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0167() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0167(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0167(x int) (r string) {
	switch {
	default:
		tr += "0"
	case func() bool { tr += "a"; return x > 4 }():
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case x < 10:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0168() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0168(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0168(x int) (r string) {
	switch {
	case anyOf(x, []int{7}...), c(x < 10, "a"):
		tr += "0"
		if x == 2 {
			return "r0"
		}
		fallthrough
	case c(x < 0, "b"):
		tr += "1"
		return "1"
	default:
		tr += "2"
		return "2"
	}
}

func u0169() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0169(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0169(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case lv(7, "a"):
			tr += "0"
			switch tv(z) {
			case 7:
				tr += "A"
				if i == 1 {
					break loop
				}
				fallthrough
			case 6:
				tr += "B"
			case 12:
				tr += "C"
				tr += "+"
				fallthrough
			default:
				tr += "D"
			}
			tr += "+"
			fallthrough
		default:
			tr += "1"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0170() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0170(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0170(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 10) > 0:
		tr += "0"
	case c(x >= 7, "a") && c(x < 10, "b"):
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case x%2 == 0:
		tr += "2"
		if x == 1 {
			return "r2"
		}
		tr += "+"
	case anyOf(x, []int{2, 7, 0}...):
		tr += "3"
	case x < 9:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0171() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0171(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0171(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 2:
			tr += "0"
			tr += "+"
		default:
			tr += "1"
			switch {
			case z < 6:
				tr += "A"
				if x%3 == 0 {
					continue loop
				}
				tr += "+"
			case dv(z, 0) > 3:
				tr += "B"
			case c(z < 5, "a"):
				tr += "C"
				if x%3 == 1 {
					continue loop
				}
			case c(z < 5, "b"), anyOf(z, []int{5, 5, 9}...):
				tr += "D"
				tr += "+"
			case anyOf(z, []int{5, 8}...):
				tr += "E"
			case dv(z, 3) > 2:
				tr += "F"
				tr += "+"
			}
			tr += "+"
		case c(z >= 9, "c") && c(z < 12, "d"), c(z < 4, "e"):
			tr += "2"
			tr += "+"
		case z%2 == 0:
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case z < 10, z > 2:
			tr += "4"
			if i == 1 {
				break loop
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0172() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0172(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0172(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "n":
		tr += "0"
		if x == 4 {
			panic("p")
		}
	default:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0173() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0173(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0173(x int) (r string) {
	switch sv(x) {
	case "k", "n":
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
	default:
		tr += "1"
	case "c":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0174() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0174(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0174(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x < 9:
		tr += "0"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
	case c(x < 1, "a"):
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		if x == 7 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0175() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0175(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0175(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case y0 < 0:
			tr += "0"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case c(y0 >= 5, "a") && c(y0 < 8, "b"):
			tr += "1"
			tr += "+"
			fallthrough
		case c(y0 < 0, "c"):
			tr += "2"
			if x == 0 {
				return "r2"
			}
		case y0 < 6:
			tr += "3"
			tr += "+"
		case c(y0 < 4, "d"), y0 < 6:
			tr += "4"
			switch tv(z) {
			default:
				tr += "A"
				tr += "+"
				fallthrough
			case k3:
				tr += "B"
				tr += "+"
			}
			tr += "+"
		default:
			tr += "5"
			if x%3 == 2 {
				continue loop
			}
			switch tv(z) {
			case k3, lv(7, "e"):
				tr += "A"
				if x%3 == 0 {
					continue
				}
				tr += "+"
				fallthrough
			case lv(3, "f"), lv(1, "g"):
				tr += "B"
				fallthrough
			case k9:
				tr += "C"
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0176() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0176(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0176(x int) (r string) {
	switch {
	case x < 2, c(x < 8, "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case c(x < 7, "b"):
		tr += "1"
		if x%3 == 0 {
			break
		}
		switch tv(x) {
		default:
			tr += "A"
			tr += "+"
			fallthrough
		case k5, 2:
			tr += "B"
			tr += "+"
		}
	default:
		tr += "2"
		if x%3 == 1 {
			break
		}
		fallthrough
	case x%2 == 0:
		tr += "3"
		tr += "+"
		fallthrough
	case c(x < 1, "c"):
		tr += "4"
		if x%3 == 2 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0177() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0177(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0177(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch tv(z) {
		case 7:
			tr += "0"
			tr += "+"
			fallthrough
		case 1:
			tr += "1"
			if x == 3 {
				return "r1"
			}
			tr += "+"
		case 5:
			tr += "2"
			if x%3 == 1 {
				break sw
			}
			fallthrough
		case 0:
			tr += "3"
		default:
			tr += "4"
			switch y1 := z % 7; y1 {
			default:
				tr += "A"
			case lv(7, "a"):
				tr += "B"
				if x%3 == 0 {
					break sw
				}
				tr += "+"
			}
			tr += "+"
			fallthrough
		case 11:
			tr += "5"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0178() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0178(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0178(x int) (r string) {
	defer rec(&r)
sw:
	switch pv(x) {
	case int32(1):
		tr += "0"
		fallthrough
	case 2.5, "t":
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		fallthrough
	default:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case av(nil, "a"), av(true, "b"):
		tr += "3"
		if x == 1 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0179() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0179(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0179(x int) (r string) {
	switch pv(x) {
	case int64(1), true:
		tr += "0"
	case "s", 1:
		tr += "1"
	case uint8(1):
		tr += "2"
		tr += "+"
		fallthrough
	case 2.5, false:
		tr += "3"
		fallthrough
	case int32(1):
		tr += "4"
		switch pv(x) {
		case 2.5:
			tr += "A"
			tr += "+"
		case 1:
			tr += "B"
			tr += "+"
			fallthrough
		case 2:
			tr += "C"
			if x%3 == 1 {
				break
			}
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0180() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0180(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0180(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case 0:
			tr += "0"
			if x == 7 {
				return "r0"
			}
			tr += "+"
		default:
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0181() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0181(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0181(x int) (r string) {
sw:
	switch {
	case c(x < 6, "a"):
		tr += "0"
		fallthrough
	default:
		tr += "1"
		if x == 1 {
			return "r1"
		}
		tr += "+"
	case c(x < 6, "b"):
		tr += "2"
		tr += "+"
		fallthrough
	case func() bool { tr += "c"; return x > 6 }(), anyOf(x, []int{5, 0, 7}...):
		tr += "3"
		switch pv(x) {
		case int32(1):
			tr += "A"
			tr += "+"
			fallthrough
		case av(nil, "d"):
			tr += "B"
		case uint8(1):
			tr += "C"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
			fallthrough
		case 1:
			tr += "D"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
	case c(x < 10, "e"):
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0182() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0182(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0182(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "b", "h":
			tr += "0"
			tr += "+"
			fallthrough
		case "e":
			tr += "1"
			tr += "+"
			fallthrough
		case "f":
			tr += "2"
			tr += "+"
			fallthrough
		case "k":
			tr += "3"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0183() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0183(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0183(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
	case av(1, "a"):
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case 2.5:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0184() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0184(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0184(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case dv(z, 2) > 3, z < 5:
			tr += "0"
			switch sv(z) {
			case "l":
				tr += "A"
				if x == 0 {
					panic("p")
				}
				tr += "+"
				fallthrough
			case "g":
				tr += "B"
				tr += "+"
				fallthrough
			case "j":
				tr += "C"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
				fallthrough
			default:
				tr += "D"
				tr += "+"
				fallthrough
			case "d":
				tr += "E"
				fallthrough
			case "a":
				tr += "F"
				tr += "+"
			}
		case c(z >= 9, "a") && c(z < 12, "b"):
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0185() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0185(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0185(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case k3, lv(7, "a"):
			tr += "0"
			tr += "+"
			fallthrough
		case k8:
			tr += "1"
			tr += "+"
			fallthrough
		case lv(0, "b"), k0:
			tr += "2"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
			fallthrough
		case lv(0, "c"), lv(6, "d"):
			tr += "3"
			switch pv(z) {
			case 1.5:
				tr += "A"
				tr += "+"
				fallthrough
			case 1:
				tr += "B"
				if x%4 == 2 {
					goto done
				}
				tr += "+"
			case "t", int32(1):
				tr += "C"
				if x == 2 {
					panic("p")
				}
			default:
				tr += "D"
				if i == 1 {
					break loop
				}
				fallthrough
			case false:
				tr += "E"
			}
		case 8:
			tr += "4"
			if i == 1 {
				break loop
			}
			switch z {
			case k1:
				tr += "A"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
				fallthrough
			case k2:
				tr += "B"
			case k9:
				tr += "C"
				if x == 1 {
					panic("p")
				}
				tr += "+"
				fallthrough
			case lv(0, "e"):
				tr += "D"
				fallthrough
			case 9:
				tr += "E"
				if x%3 == 2 {
					continue
				}
			case k6:
				tr += "F"
				if x%3 == 1 {
					continue loop
				}
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0186() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0186(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0186(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case lv(5, "a"):
			tr += "0"
		case lv(5, "b"):
			tr += "1"
			fallthrough
		case k0:
			tr += "2"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0187() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0187(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0187(x int) (r string) {
	switch pv(x) {
	case "s", "t":
		tr += "0"
		tr += "+"
		return "0"
	case true:
		tr += "1"
		tr += "+"
		return "1"
	case av(1, "a"), 2:
		tr += "2"
		fallthrough
	default:
		tr += "3"
		if x == 4 {
			return "r3"
		}
		return "3"
	}
}

func u0188() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0188(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0188(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		if x == 7 {
			return "r0"
		}
		return "0"
	case 2, 1:
		tr += "1"
		tr += "+"
		return "1"
	}
}

func u0189() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0189(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0189(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 10, "a"):
		tr += "0"
	case func() bool { tr += "b"; return x > 2 }():
		tr += "1"
		tr += "+"
	default:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0190() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0190(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0190(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case int32(1):
		tr += "1"
		if x == 9 {
			panic("p")
		}
		switch pv(x) {
		case false:
			tr += "A"
			tr += "+"
		case int64(1):
			tr += "B"
			if x%3 == 0 {
				break
			}
		}
		tr += "+"
		fallthrough
	case true:
		tr += "2"
		if x == 1 {
			panic("p")
		}
		return "2"
	}
}

func u0191() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0191(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0191(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case 1, 13:
		tr += "0"
		if x%3 == 0 {
			break
		}
		tr += "+"
	default:
		tr += "1"
		switch tv(x) {
		default:
			tr += "A"
			if x == 1 {
				panic("p")
			}
		case 9:
			tr += "B"
			tr += "+"
		case k8:
			tr += "C"
			fallthrough
		case k1:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case lv(3, "a"), lv(7, "b"):
			tr += "E"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case k9, lv(2, "c"):
			tr += "F"
		}
		fallthrough
	case 11:
		tr += "2"
		fallthrough
	case 8:
		tr += "3"
		if x == 5 {
			return "r3"
		}
	}
	tr += "."
	return "v"
}

func u0192() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0192(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0192(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 1:
		tr += "0"
		fallthrough
	case 2:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0193() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0193(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0193(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch tv(z) {
		case 8, 10:
			tr += "0"
			tr += "+"
		case 5, 0:
			tr += "1"
			if x%3 == 2 {
				break sw
			}
			fallthrough
		case 13:
			tr += "2"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case 2, 7:
			tr += "3"
		case 1:
			tr += "4"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0194() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0194(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0194(x int) (r string) {
	switch sv(x) {
	case "b":
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	default:
		tr += "1"
		return "1"
	}
}

func u0195() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0195(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0195(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z % 7; y0 {
		case lv(5, "a"), k5:
			tr += "0"
		case 8:
			tr += "1"
			if x%3 == 1 {
				continue loop
			}
			tr += "+"
			fallthrough
		case k4:
			tr += "2"
			if x%3 == 1 {
				continue loop
			}
		case lv(6, "b"):
			tr += "3"
			if x == 4 {
				return "r3"
			}
		case lv(6, "c"):
			tr += "4"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0196() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0196(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0196(x int) (r string) {
	switch {
	case c(x < 6, "a"):
		tr += "0"
		fallthrough
	default:
		tr += "1"
		switch y1 := x + 1; {
		case y1%2 == 1:
			tr += "A"
			tr += "+"
		case c(y1 < 10, "b"), y1 < 0:
			tr += "B"
		case c(y1 < 5, "c"):
			tr += "C"
			tr += "+"
			fallthrough
		case y1 < 6:
			tr += "D"
		}
		tr += "+"
		return "1"
	}
}

func u0197() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0197(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0197(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	case 11:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "1"
	case k5:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "2"
	case lv(3, "a"):
		tr += "3"
		switch y1 := x % 7; y1 {
		case k7, k9:
			tr += "A"
			tr += "+"
		case k9:
			tr += "B"
			tr += "+"
		case lv(4, "b"), lv(4, "c"):
			tr += "C"
			if x == 0 {
				panic("p")
			}
		case k1, lv(1, "d"):
			tr += "D"
		case k7:
			tr += "E"
			if x%3 == 2 {
				break
			}
		}
		return "3"
	}
}

func u0198() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0198(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0198(x int) (r string) {
	switch y0 := x % 7; y0 {
	case k7, k2:
		tr += "0"
		fallthrough
	case k4, lv(0, "a"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	default:
		tr += "2"
		switch pv(x) {
		case 2.5:
			tr += "A"
			if x%4 == 1 {
				goto done
			}
		case true:
			tr += "B"
			tr += "+"
		default:
			tr += "C"
			tr += "+"
		case 'r':
			tr += "D"
			if x%4 == 2 {
				goto done
			}
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0199() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0199(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0199(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case lv(8, "a"):
			tr += "0"
			tr += "+"
		default:
			tr += "1"
			tr += "+"
		case lv(0, "b"):
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0200() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0200(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0200(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k9:
		tr += "0"
		if x == 7 {
			panic("p")
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 0 {
			panic("p")
		}
		fallthrough
	case lv(5, "a"), 4:
		tr += "2"
		return "2"
	case lv(6, "b"):
		tr += "3"
		switch sv(x) {
		case ls("c", "c"):
			tr += "A"
			tr += "+"
		default:
			tr += "B"
			if x == 9 {
				panic("p")
			}
		case ls("b", "d"):
			tr += "C"
			if x == 7 {
				panic("p")
			}
		}
		return "3"
	}
}

func u0201() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0201(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0201(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case true:
		tr += "0"
		fallthrough
	case av(2, "a"), 'r':
		tr += "1"
	case av(1, "b"):
		tr += "2"
		if x == 6 {
			panic("p")
		}
		fallthrough
	case av(2.5, "c"):
		tr += "3"
		tr += "+"
		fallthrough
	case av(true, "d"):
		tr += "4"
		tr += "+"
		fallthrough
	default:
		tr += "5"
		if x == 5 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0202() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0202(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0202(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case "b":
		tr += "0"
		switch tv(x) {
		case 13:
			tr += "A"
			tr += "+"
		case 4, 1:
			tr += "B"
			if x == 4 {
				return "rB"
			}
			fallthrough
		case 0:
			tr += "C"
			if x == 8 {
				panic("p")
			}
			fallthrough
		case 12:
			tr += "D"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
		}
		fallthrough
	default:
		tr += "1"
		fallthrough
	case "e":
		tr += "2"
		if x%3 == 2 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0203() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0203(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0203(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case ls("b", "a"):
		tr += "0"
		switch y1 := x % 7; y1 {
		case k1:
			tr += "A"
			if x%3 == 2 {
				break
			}
			fallthrough
		case k5:
			tr += "B"
			if x == 2 {
				panic("p")
			}
		case lv(6, "b"), lv(9, "c"):
			tr += "C"
			if x%3 == 1 {
				break
			}
			fallthrough
		case k0:
			tr += "D"
			if x%3 == 2 {
				break
			}
		case 0, lv(5, "d"):
			tr += "E"
			tr += "+"
		}
	case "g":
		tr += "1"
		if x == 3 {
			return "r1"
		}
		switch pv(x) {
		case av(2, "e"), av(true, "f"):
			tr += "A"
			tr += "+"
			fallthrough
		case uint8(1):
			tr += "B"
		case 1, int64(1):
			tr += "C"
			if x%3 == 2 {
				break
			}
			fallthrough
		case av(int64(1), "g"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case av(2, "h"):
			tr += "E"
			if x == 5 {
				return "rE"
			}
		}
	default:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0204() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0204(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0204(x int) (r string) {
	defer rec(&r)
	switch {
	case x%2 == 0:
		tr += "0"
	case func() bool { tr += "a"; return x > 7 }():
		tr += "1"
		tr += "+"
	case func() bool { tr += "b"; return x > 5 }(), x < 1:
		tr += "2"
		fallthrough
	case dv(x, 1) > 3:
		tr += "3"
		tr += "+"
		fallthrough
	case x%2 == 0:
		tr += "4"
		tr += "+"
	case x < 7, c(x >= 7, "c") && c(x < 10, "d"):
		tr += "5"
		switch {
		default:
			tr += "A"
			fallthrough
		case anyOf(x, []int{6, 8}...):
			tr += "B"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0205() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0205(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0205(x int) (r string) {
	switch {
	case func() bool { tr += "a"; return x > 6 }():
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
	case x < 4, x < 10:
		tr += "2"
		tr += "+"
		fallthrough
	case c(x >= 7, "b") && c(x < 10, "c"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch tv(x) {
		default:
			tr += "A"
			fallthrough
		case k6:
			tr += "B"
		}
	}
	tr += "."
	return "v"
}

func u0206() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0206(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0206(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x + 1; {
	case y0%2 == 0, y0%2 == 0:
		tr += "0"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
		fallthrough
	case y0%2 == 1:
		tr += "1"
		fallthrough
	case dv(y0, 1) > 1:
		tr += "2"
		if x%3 == 1 {
			break
		}
		switch x {
		case lv(5, "a"), lv(0, "b"):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case lv(9, "c"):
			tr += "B"
			tr += "+"
		case lv(6, "d"):
			tr += "C"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0207() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0207(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0207(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(2, "a"):
		tr += "0"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
	case lv(6, "b"):
		tr += "1"
		if x == 7 {
			panic("p")
		}
		tr += "+"
	case lv(5, "c"), lv(1, "d"):
		tr += "2"
		tr += "+"
	case k9, k8:
		tr += "3"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0208() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0208(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0208(x int) (r string) {
	switch sv(x) {
	case "e":
		tr += "0"
	case "m":
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0209() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0209(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0209(x int) (r string) {
	switch {
	case func() bool { tr += "a"; return x > 10 }():
		tr += "0"
		fallthrough
	case c(x < 8, "b"):
		tr += "1"
		if x == 9 {
			return "r1"
		}
		tr += "+"
		fallthrough
	case c(x < 2, "c"):
		tr += "2"
		tr += "+"
	case c(x >= 8, "d") && c(x < 11, "e"):
		tr += "3"
		if x == 7 {
			return "r3"
		}
		tr += "+"
		fallthrough
	default:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		case k5, lv(8, "f"):
			tr += "A"
			if x%4 == 1 {
				goto done
			}
			fallthrough
		default:
			tr += "B"
			fallthrough
		case lv(6, "g"), 4:
			tr += "C"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0210() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0210(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0210(x int) (r string) {
sw:
	switch x {
	case k0:
		tr += "0"
	case lv(2, "a"):
		tr += "1"
		tr += "+"
	case k0:
		tr += "2"
		tr += "+"
	case lv(0, "b"):
		tr += "3"
		tr += "+"
		fallthrough
	case 0:
		tr += "4"
		tr += "+"
		fallthrough
	case lv(3, "c"):
		tr += "5"
		switch pv(x) {
		case nil, av(2.5, "d"):
			tr += "A"
			tr += "+"
		case av(1, "e"), int32(1):
			tr += "B"
			tr += "+"
			fallthrough
		default:
			tr += "C"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
			fallthrough
		case av(1, "f"), av(int64(1), "g"):
			tr += "D"
		case uint8(1):
			tr += "E"
			if x%3 == 1 {
				break
			}
		}
	}
	tr += "."
	return "v"
}

func u0211() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0211(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0211(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case lv(0, "a"):
			tr += "0"
			if x%3 == 0 {
				break
			}
		default:
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0212() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0212(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0212(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case ls("b", "a"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	default:
		tr += "1"
		tr += "+"
		return "1"
	case "k", ls("c", "b"):
		tr += "2"
		if x == 2 {
			panic("p")
		}
		return "2"
	case "l":
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "3"
	case "f":
		tr += "4"
		tr += "+"
		return "4"
	}
}

func u0213() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0213(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0213(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "m", "l":
		tr += "0"
		return "0"
	default:
		tr += "1"
		if x == 1 {
			panic("p")
		}
		switch y1 := x + 1; {
		case y1 > 8:
			tr += "A"
			if x == 1 {
				panic("p")
			}
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case c(y1 < 7, "a"), c(y1 >= 0, "b") && c(y1 < 3, "c"):
			tr += "C"
		case anyOf(y1, []int{8, 0}...):
			tr += "D"
			fallthrough
		case anyOf(y1, []int{6}...):
			tr += "E"
			if x%3 == 0 {
				break
			}
			fallthrough
		case y1 < 3:
			tr += "F"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case "j":
		tr += "2"
		if x == 3 {
			return "r2"
		}
		tr += "+"
		return "2"
	}
}

func u0214() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0214(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0214(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		tr += "+"
	case "s":
		tr += "1"
		if x == 3 {
			return "r1"
		}
		tr += "+"
	case av(2, "a"):
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0215() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0215(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0215(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "m":
			tr += "0"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case "c":
			tr += "1"
			if x%3 == 1 {
				break
			}
		case "n", "g":
			tr += "2"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0216() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0216(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0216(x int) (r string) {
	switch sv(x) {
	case "g":
		tr += "0"
		if x%3 == 0 {
			break
		}
	default:
		tr += "1"
		tr += "+"
	case "h":
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0217() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0217(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0217(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case lv(9, "a"), 13:
		tr += "0"
		tr += "+"
		return "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		default:
			tr += "A"
			tr += "+"
			fallthrough
		case lv(6, "b"):
			tr += "B"
			if x == 5 {
				panic("p")
			}
			fallthrough
		case k8:
			tr += "C"
			tr += "+"
		}
		tr += "+"
		return "1"
	}
}

func u0218() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0218(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0218(x int) (r string) {
	defer rec(&r)
	switch {
	case x%2 == 1:
		tr += "0"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	case x < 10:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0219() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0219(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0219(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "e", "h":
			tr += "0"
		case "b":
			tr += "1"
			if x%3 == 0 {
				break
			}
			switch y1 := z + 1; {
			case c(y1 < 1, "a"):
				tr += "A"
				if x == 0 {
					return "rA"
				}
				tr += "+"
			case dv(y1, 3) > 2:
				tr += "B"
			case dv(y1, 2) > 1:
				tr += "C"
				tr += "+"
				fallthrough
			case dv(y1, 1) > 2:
				tr += "D"
				tr += "+"
			}
			tr += "+"
		case "d":
			tr += "2"
		case "l", "g":
			tr += "3"
			if x%3 == 1 {
				continue
			}
			switch z {
			case k1:
				tr += "A"
				if x%3 == 0 {
					continue
				}
				fallthrough
			case lv(4, "b"):
				tr += "B"
				if x%4 == 1 {
					goto done
				}
				tr += "+"
			case k6, k5:
				tr += "C"
				if x == 1 {
					return "rC"
				}
			case 0:
				tr += "D"
				if x%3 == 0 {
					continue
				}
			case lv(2, "c"):
				tr += "E"
				tr += "+"
			case k6:
				tr += "F"
				if x == 6 {
					panic("p")
				}
			}
		case "k":
			tr += "4"
			switch {
			case c(z >= 0, "d") && c(z < 3, "e"):
				tr += "A"
				if i == 1 {
					break loop
				}
				tr += "+"
			case c(z >= 5, "f") && c(z < 8, "g"):
				tr += "B"
				fallthrough
			case c(z >= 6, "h") && c(z < 9, "i"):
				tr += "C"
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0220() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0220(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0220(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 6, x%2 == 1:
		tr += "0"
		if x == 0 {
			panic("p")
		}
	default:
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
	case func() bool { tr += "a"; return x > 4 }():
		tr += "2"
		if x == 9 {
			return "r2"
		}
		switch y1 := x % 7; y1 {
		case 2:
			tr += "A"
			tr += "+"
		case lv(3, "b"):
			tr += "B"
		case k3:
			tr += "C"
			tr += "+"
			fallthrough
		case lv(2, "c"):
			tr += "D"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0221() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0221(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0221(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch y0 := z + 1; {
		default:
			tr += "0"
			switch z {
			case k6, k3:
				tr += "A"
				if i == 1 {
					break loop
				}
				tr += "+"
			case lv(9, "a"), lv(0, "b"):
				tr += "B"
				if x%3 == 0 {
					break sw
				}
				tr += "+"
				fallthrough
			default:
				tr += "C"
				if i == 1 {
					break loop
				}
			}
			fallthrough
		case c(y0 < 0, "c"), c(y0 >= 10, "d") && c(y0 < 13, "e"):
			tr += "1"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0222() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0222(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0222(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z >= 6, "a") && c(z < 9, "b"):
			tr += "0"
			if x%3 == 1 {
				continue loop
			}
			tr += "+"
			fallthrough
		case c(z < 6, "c"):
			tr += "1"
			if x == 8 {
				return "r1"
			}
		default:
			tr += "2"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0223() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0223(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0223(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 9:
		tr += "0"
		fallthrough
	default:
		tr += "1"
		if x == 4 {
			return "r1"
		}
		tr += "+"
		return "1"
	case lv(9, "a"):
		tr += "2"
		tr += "+"
		fallthrough
	case k5, 11:
		tr += "3"
		tr += "+"
		fallthrough
	case lv(2, "b"):
		tr += "4"
		tr += "+"
		return "4"
	}
}

func u0224() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0224(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0224(x int) (r string) {
	switch tv(x) {
	case 5:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case 4:
		tr += "1"
		tr += "+"
	case 0:
		tr += "2"
		tr += "+"
	default:
		tr += "3"
		fallthrough
	case 6:
		tr += "4"
	case 13:
		tr += "5"
		if x == 9 {
			return "r5"
		}
	}
	tr += "."
	return "v"
}

func u0225() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0225(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0225(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "m":
		tr += "0"
		tr += "+"
	case "d", "i":
		tr += "1"
		tr += "+"
	case "g":
		tr += "2"
		switch sv(x) {
		default:
			tr += "A"
			tr += "+"
			fallthrough
		case "k":
			tr += "B"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
	case "l":
		tr += "3"
		if x == 4 {
			panic("p")
		}
	case "b":
		tr += "4"
		if x == 9 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0226() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0226(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0226(x int) (r string) {
	defer rec(&r)
	switch x {
	case 2:
		tr += "0"
		if x%3 == 2 {
			break
		}
		fallthrough
	case 4:
		tr += "1"
		tr += "+"
		fallthrough
	case 5, 1:
		tr += "2"
		fallthrough
	case 10:
		tr += "3"
		if x%3 == 2 {
			break
		}
		switch tv(x) {
		default:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case k7, lv(7, "a"):
			tr += "B"
			if x == 9 {
				return "rB"
			}
			tr += "+"
		case 13:
			tr += "C"
			tr += "+"
		case lv(3, "b"), k2:
			tr += "D"
			if x == 1 {
				panic("p")
			}
		case lv(7, "c"), lv(6, "d"):
			tr += "E"
			fallthrough
		case k7:
			tr += "F"
		}
		fallthrough
	case 3:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0227() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0227(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0227(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		if x%4 == 1 {
			goto done
		}
	case 2.5:
		tr += "1"
		if x%4 == 0 {
			goto done
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0228() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0228(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0228(x int) (r string) {
	defer rec(&r)
sw:
	switch pv(x) {
	case av(int64(1), "a"):
		tr += "0"
		switch sv(x) {
		case ls("c", "b"):
			tr += "A"
			if x%3 == 2 {
				break sw
			}
		case "g":
			tr += "B"
		case "d":
			tr += "C"
			if x == 3 {
				panic("p")
			}
		case ls("a", "c"), ls("e", "d"):
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case "i":
			tr += "E"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		fallthrough
	case "t", av(2.5, "e"):
		tr += "1"
		tr += "+"
		fallthrough
	case 0:
		tr += "2"
		if x%3 == 0 {
			break sw
		}
		switch pv(x) {
		case nil, int32(1):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case 'r':
			tr += "B"
			tr += "+"
		case 2.5, true:
			tr += "C"
			tr += "+"
			fallthrough
		case int64(1), av(true, "f"):
			tr += "D"
			tr += "+"
			fallthrough
		case av(nil, "g"):
			tr += "E"
		}
		tr += "+"
	case av(true, "h"), av("s", "i"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case 1:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0229() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0229(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0229(x int) (r string) {
	defer rec(&r)
	switch x {
	case k0:
		tr += "0"
		switch {
		case x%2 == 0:
			tr += "A"
			if x == 2 {
				panic("p")
			}
		case c(x >= 7, "a") && c(x < 10, "b"), anyOf(x, []int{1, 9}...):
			tr += "B"
			tr += "+"
		case c(x < 4, "c"):
			tr += "C"
			tr += "+"
		case func() bool { tr += "d"; return x > 9 }():
			tr += "D"
			tr += "+"
		case c(x < 8, "e"), x < 2:
			tr += "E"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		default:
			tr += "F"
		}
		fallthrough
	case lv(0, "f"), 11:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case 6:
		tr += "2"
		if x == 8 {
			panic("p")
		}
	case lv(6, "g"):
		tr += "3"
		tr += "+"
		fallthrough
	default:
		tr += "4"
		tr += "+"
		fallthrough
	case lv(9, "h"), lv(5, "i"):
		tr += "5"
		if x == 7 {
			return "r5"
		}
	}
	tr += "."
	return "v"
}

func u0230() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0230(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0230(x int) (r string) {
	switch sv(x) {
	case ls("a", "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case ls("e", "b"):
		tr += "1"
		fallthrough
	case ls("a", "c"), ls("c", "d"):
		tr += "2"
		fallthrough
	case ls("c", "e"):
		tr += "3"
		tr += "+"
		fallthrough
	case "i":
		tr += "4"
		fallthrough
	case ls("d", "f"):
		tr += "5"
		if x%4 == 2 {
			goto done
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0231() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0231(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0231(x int) (r string) {
	switch {
	case func() bool { tr += "a"; return x > 4 }():
		tr += "0"
		fallthrough
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0232() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0232(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0232(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case k7, lv(2, "a"):
			tr += "0"
		case k7:
			tr += "1"
			if x == 2 {
				panic("p")
			}
			tr += "+"
		default:
			tr += "2"
			if x == 8 {
				return "r2"
			}
		case 11:
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0233() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0233(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0233(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 7, x > 9:
		tr += "0"
		return "0"
	case func() bool { tr += "a"; return x > 10 }():
		tr += "1"
		return "1"
	default:
		tr += "2"
		switch y1 := x + 1; {
		case dv(y1, 2) > 0, y1 > 9:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		default:
			tr += "B"
			tr += "+"
		}
		tr += "+"
		return "2"
	case x < 3:
		tr += "3"
		if x == 2 {
			panic("p")
		}
		return "3"
	}
}

func u0234() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0234(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0234(x int) (r string) {
sw:
	switch x {
	case lv(3, "a"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		case 2, 1:
			tr += "A"
			tr += "+"
			fallthrough
		case 9, 4:
			tr += "B"
			tr += "+"
			fallthrough
		case 5:
			tr += "C"
			if x%4 == 0 {
				goto done
			}
			fallthrough
		case 13:
			tr += "D"
			tr += "+"
		default:
			tr += "E"
			if x%3 == 1 {
				break sw
			}
		case 3:
			tr += "F"
		}
	case lv(1, "b"):
		tr += "1"
		tr += "+"
		fallthrough
	case 10:
		tr += "2"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
		fallthrough
	case lv(8, "c"), 7:
		tr += "3"
		tr += "+"
	case k0:
		tr += "4"
		tr += "+"
	case k2:
		tr += "5"
		if x%3 == 1 {
			break
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0235() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0235(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0235(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x > 2:
		tr += "0"
		if x%3 == 1 {
			break
		}
		switch sv(x) {
		case "f":
			tr += "A"
			tr += "+"
			fallthrough
		case "g":
			tr += "B"
			tr += "+"
		case "d":
			tr += "C"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
			fallthrough
		case "e":
			tr += "D"
			if x == 0 {
				panic("p")
			}
			tr += "+"
			fallthrough
		default:
			tr += "E"
		}
		fallthrough
	case c(x < 5, "a"):
		tr += "1"
		switch {
		default:
			tr += "A"
			if x == 8 {
				panic("p")
			}
		case c(x < 9, "b"), x%2 == 1:
			tr += "B"
			if x%3 == 1 {
				break sw
			}
			fallthrough
		case dv(x, 10) > 3, dv(x, 9) > 0:
			tr += "C"
			tr += "+"
		case x < 3:
			tr += "D"
			fallthrough
		case x < 0:
			tr += "E"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case x < 10, c(x >= 10, "c") && c(x < 13, "d"):
		tr += "2"
		if x == 0 {
			return "r2"
		}
		switch {
		case c(x < 0, "e"), x < 8:
			tr += "A"
			tr += "+"
		case anyOf(x, []int{0}...):
			tr += "B"
			tr += "+"
		default:
			tr += "C"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		fallthrough
	case c(x < 0, "f"), x < 4:
		tr += "3"
		if x == 3 {
			return "r3"
		}
		tr += "+"
		fallthrough
	default:
		tr += "4"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case c(x >= 0, "g") && c(x < 3, "h"):
		tr += "5"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0236() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0236(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0236(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z < 6, "a"):
			tr += "0"
			tr += "+"
		case c(z < 7, "b"), z < 8:
			tr += "1"
			switch sv(z) {
			case "n":
				tr += "A"
				tr += "+"
				fallthrough
			case "e":
				tr += "B"
			case "c":
				tr += "C"
				tr += "+"
			case "j":
				tr += "D"
			default:
				tr += "E"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0237() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0237(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0237(x int) (r string) {
	switch pv(x) {
	case int32(1):
		tr += "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0238() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0238(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0238(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "g":
		tr += "0"
		tr += "+"
	case ls("b", "a"), "m":
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0239() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0239(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0239(x int) (r string) {
	switch tv(x) {
	case 10:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "0"
	case 6:
		tr += "1"
		return "1"
	case 7:
		tr += "2"
		return "2"
	default:
		tr += "3"
		tr += "+"
		return "3"
	}
}

func u0240() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0240(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0240(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch sv(z) {
		case "f":
			tr += "0"
			if x%3 == 0 {
				break sw
			}
			switch z {
			case 4, 9:
				tr += "A"
				if x%3 == 2 {
					continue loop
				}
			case 2:
				tr += "B"
				tr += "+"
			}
		default:
			tr += "1"
			tr += "+"
		case "e":
			tr += "2"
			if x == 1 {
				return "r2"
			}
		case "h":
			tr += "3"
			tr += "+"
		case "k", "c":
			tr += "4"
			switch {
			case func() bool { tr += "a"; return z > 0 }():
				tr += "A"
				if x%3 == 2 {
					break sw
				}
				tr += "+"
				fallthrough
			case z < 6:
				tr += "B"
				fallthrough
			case anyOf(z, []int{9, 8, 1}...):
				tr += "C"
				if x%3 == 0 {
					break
				}
				tr += "+"
			}
			tr += "+"
		case "j":
			tr += "5"
			switch {
			case func() bool { tr += "b"; return z > 8 }():
				tr += "A"
				tr += "+"
				fallthrough
			case func() bool { tr += "c"; return z > 2 }(), z < 6:
				tr += "B"
				fallthrough
			case c(z < 6, "d"), c(z < 9, "e"):
				tr += "C"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0241() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0241(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0241(x int) (r string) {
	switch x {
	case lv(0, "a"):
		tr += "0"
		return "0"
	default:
		tr += "1"
		return "1"
	case 3, lv(3, "b"):
		tr += "2"
		switch tv(x) {
		case 2:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case 10:
			tr += "C"
			if x%3 == 1 {
				break
			}
		}
		tr += "+"
		return "2"
	}
}

func u0242() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0242(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0242(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case av("s", "a"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch sv(x) {
		case "j":
			tr += "A"
			if x%3 == 0 {
				break
			}
			fallthrough
		case "h", "b":
			tr += "B"
			if x%3 == 1 {
				break
			}
		case "d":
			tr += "C"
			if x == 3 {
				panic("p")
			}
		case "l", "f":
			tr += "D"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0243() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0243(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0243(x int) (r string) {
	switch pv(x) {
	case "t":
		tr += "0"
		tr += "+"
	case "s", 'r':
		tr += "1"
		if x == 3 {
			return "r1"
		}
		tr += "+"
	case false:
		tr += "2"
		tr += "+"
	case 0, true:
		tr += "3"
		tr += "+"
		fallthrough
	case int32(1):
		tr += "4"
		fallthrough
	case 2, int64(1):
		tr += "5"
		switch pv(x) {
		case int64(1), true:
			tr += "A"
			tr += "+"
			fallthrough
		case 2.5:
			tr += "B"
		case 0, false:
			tr += "C"
			tr += "+"
		case uint8(1):
			tr += "D"
			if x%3 == 1 {
				break
			}
		}
	}
	tr += "."
	return "v"
}

func u0244() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0244(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0244(x int) (r string) {
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case 12, 8:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0245() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0245(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0245(x int) (r string) {
	switch sv(x) {
	case "l", "c":
		tr += "0"
	case "k":
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0246() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0246(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0246(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 5, 7:
		tr += "0"
		if x%4 == 2 {
			goto done
		}
		tr += "+"
	case 11:
		tr += "1"
		if x%4 == 2 {
			goto done
		}
		fallthrough
	default:
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case 6:
		tr += "3"
		if x == 2 {
			return "r3"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0247() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0247(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0247(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case 12, 1:
			tr += "0"
			tr += "+"
			fallthrough
		case 2, 6:
			tr += "1"
			if i == 1 {
				break loop
			}
			switch pv(z) {
			default:
				tr += "A"
				tr += "+"
			case 1.5:
				tr += "B"
				tr += "+"
			case av("s", "a"), av(2, "b"):
				tr += "C"
				if i == 1 {
					break loop
				}
				tr += "+"
			case av("s", "c"):
				tr += "D"
				tr += "+"
			}
		case 8, 4:
			tr += "2"
			tr += "+"
		case 7, 5:
			tr += "3"
			switch y1 := z % 7; y1 {
			case lv(8, "d"), k9:
				tr += "A"
			case k3, 10:
				tr += "B"
				if x == 7 {
					return "rB"
				}
			case k2:
				tr += "C"
				if x%4 == 0 {
					goto done
				}
				tr += "+"
			case lv(8, "e"), lv(6, "f"):
				tr += "D"
				tr += "+"
			case lv(2, "g"):
				tr += "E"
			default:
				tr += "F"
			}
			tr += "+"
		case 10, 13:
			tr += "4"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0248() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0248(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0248(x int) (r string) {
	switch sv(x) {
	case "i":
		tr += "0"
	case "a", "n":
		tr += "1"
		if x%3 == 2 {
			break
		}
	case "j":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	default:
		tr += "3"
		fallthrough
	case "l":
		tr += "4"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
		fallthrough
	case "c":
		tr += "5"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0249() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0249(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0249(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 3:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case c(x < 0, "a"):
		tr += "1"
		fallthrough
	case dv(x, 1) > 0:
		tr += "2"
		if x%4 == 2 {
			goto done
		}
	default:
		tr += "3"
		fallthrough
	case x > 10:
		tr += "4"
		tr += "+"
		fallthrough
	case c(x < 4, "b"):
		tr += "5"
		if x%4 == 1 {
			goto done
		}
		switch x {
		case 5:
			tr += "A"
			if x == 8 {
				return "rA"
			}
		default:
			tr += "B"
			if x == 3 {
				return "rB"
			}
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0250() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0250(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0250(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z > 4:
			tr += "0"
			switch z {
			case lv(0, "a"):
				tr += "A"
			default:
				tr += "B"
			}
		default:
			tr += "1"
		case c(z < 5, "b"):
			tr += "2"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
		case c(z < 1, "c"):
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0251() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0251(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0251(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case c(y0 < 8, "a"):
			tr += "0"
			if x == 5 {
				panic("p")
			}
			fallthrough
		default:
			tr += "1"
		case y0 < 3, c(y0 < 5, "b"):
			tr += "2"
			if x == 9 {
				panic("p")
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0252() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0252(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0252(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case k1, k8:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	default:
		tr += "1"
		tr += "+"
		return "1"
	}
}

func u0253() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0253(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0253(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "d", "c":
		tr += "0"
		if x == 7 {
			panic("p")
		}
		fallthrough
	case "j":
		tr += "1"
		if x == 8 {
			return "r1"
		}
		tr += "+"
		return "1"
	case "k":
		tr += "2"
		if x == 3 {
			panic("p")
		}
		fallthrough
	default:
		tr += "3"
		return "3"
	case "a":
		tr += "4"
		if x == 7 {
			return "r4"
		}
		tr += "+"
		return "4"
	case "i", "e":
		tr += "5"
		tr += "+"
		return "5"
	}
}

func u0254() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0254(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0254(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 6:
		tr += "0"
		fallthrough
	case lv(1, "a"):
		tr += "1"
		switch {
		case x > 6, c(x < 10, "b"):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case x%2 == 1:
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case func() bool { tr += "c"; return x > 6 }():
			tr += "C"
		default:
			tr += "D"
		}
		tr += "+"
	case lv(5, "d"):
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
		fallthrough
	case k4, 0:
		tr += "3"
		tr += "+"
	case 9:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case lv(9, "e"):
		tr += "5"
		if x == 2 {
			panic("p")
		}
		switch pv(x) {
		case 0:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		default:
			tr += "B"
			tr += "+"
		case "t":
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case 2.5:
			tr += "D"
			tr += "+"
		case uint8(1):
			tr += "E"
		case 'r':
			tr += "F"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0255() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0255(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0255(x int) (r string) {
	switch sv(x) {
	case "l", "c":
		tr += "0"
	case "g":
		tr += "1"
	case "k":
		tr += "2"
		if x == 8 {
			return "r2"
		}
		switch pv(x) {
		case av(2.5, "a"):
			tr += "A"
			tr += "+"
		case 1:
			tr += "B"
			tr += "+"
		case av("s", "b"), 0:
			tr += "C"
			if x == 0 {
				return "rC"
			}
		}
	case "h", "m":
		tr += "3"
	case "f":
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0256() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0256(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0256(x int) (r string) {
	switch x {
	case 5:
		tr += "0"
	case 3:
		tr += "1"
		tr += "+"
		fallthrough
	case 13:
		tr += "2"
		if x%3 == 0 {
			break
		}
		fallthrough
	default:
		tr += "3"
		tr += "+"
		fallthrough
	case 12, 9:
		tr += "4"
		switch sv(x) {
		case "k":
			tr += "A"
			tr += "+"
			fallthrough
		case "c":
			tr += "B"
		case "m", "i":
			tr += "C"
			if x%3 == 2 {
				break
			}
			tr += "+"
		default:
			tr += "D"
			tr += "+"
			fallthrough
		case "a":
			tr += "E"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0257() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0257(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0257(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "d", ls("a", "a"):
			tr += "0"
			if x%3 == 0 {
				break
			}
			fallthrough
		case "c":
			tr += "1"
			if x%3 == 1 {
				continue
			}
			switch z {
			case lv(0, "b"):
				tr += "A"
				fallthrough
			case 2:
				tr += "B"
				if x%3 == 0 {
					break
				}
				tr += "+"
			default:
				tr += "C"
				tr += "+"
			}
			fallthrough
		default:
			tr += "2"
			if x%3 == 0 {
				continue
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0258() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0258(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0258(x int) (r string) {
sw:
	switch tv(x) {
	case 12:
		tr += "0"
		if x%4 == 2 {
			goto done
		}
		fallthrough
	case 10:
		tr += "1"
	case 0:
		tr += "2"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0259() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0259(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0259(x int) (r string) {
	switch {
	case x < 0, c(x >= 4, "a") && c(x < 7, "b"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	case x > 2:
		tr += "1"
		return "1"
	case c(x < 4, "c"):
		tr += "2"
		if x == 7 {
			return "r2"
		}
		return "2"
	case c(x >= 10, "d") && c(x < 13, "e"):
		tr += "3"
		tr += "+"
		return "3"
	case x > 1:
		tr += "4"
		return "4"
	default:
		tr += "5"
		switch x {
		default:
			tr += "A"
			tr += "+"
		case k3, lv(6, "f"):
			tr += "B"
			tr += "+"
		case lv(0, "g"):
			tr += "C"
			if x == 3 {
				return "rC"
			}
		case lv(7, "h"):
			tr += "D"
			tr += "+"
		case lv(1, "i"):
			tr += "E"
			tr += "+"
		}
		return "5"
	}
}

func u0260() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0260(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0260(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x + 1; {
	case c(y0 >= 7, "a") && c(y0 < 10, "b"):
		tr += "0"
		if x%3 == 1 {
			break
		}
		switch x {
		case 0, 6:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		default:
			tr += "B"
		}
		tr += "+"
	case dv(y0, 7) > 0:
		tr += "1"
		switch x {
		case k6:
			tr += "A"
			if x%3 == 2 {
				break
			}
		case lv(5, "c"):
			tr += "B"
			tr += "+"
		case lv(6, "d"):
			tr += "C"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		tr += "+"
	case c(y0 < 1, "e"):
		tr += "3"
		switch tv(x) {
		case k2:
			tr += "A"
			fallthrough
		case lv(6, "f"):
			tr += "B"
			tr += "+"
		case k1:
			tr += "C"
			tr += "+"
		case lv(1, "g"):
			tr += "D"
			tr += "+"
		}
		tr += "+"
	case y0 > 1:
		tr += "4"
		if x == 3 {
			panic("p")
		}
		switch {
		case x < 8:
			tr += "A"
			tr += "+"
			fallthrough
		case x < 1:
			tr += "B"
			fallthrough
		case x < 1:
			tr += "C"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0261() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0261(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0261(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch pv(z) {
		case av(2, "a"):
			tr += "0"
			switch y1 := z % 7; y1 {
			case lv(3, "b"), k7:
				tr += "A"
				if x%3 == 0 {
					continue loop
				}
			case lv(8, "c"):
				tr += "B"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
			case lv(3, "d"):
				tr += "C"
				if x%3 == 2 {
					continue
				}
			case lv(5, "e"), k2:
				tr += "D"
			}
			tr += "+"
		default:
			tr += "1"
			if x%3 == 0 {
				continue
			}
			tr += "+"
			fallthrough
		case av(int64(1), "f"):
			tr += "2"
			if x%3 == 0 {
				break sw
			}
		case 1:
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch y1 := z + 1; {
			case y1 < 4:
				tr += "A"
				if x%4 == 2 {
					goto done
				}
				tr += "+"
				fallthrough
			default:
				tr += "B"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0262() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0262(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0262(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "g", "f":
		tr += "0"
		if x == 3 {
			return "r0"
		}
		fallthrough
	case "j", "c":
		tr += "1"
		switch x {
		case 4, lv(0, "a"):
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		case lv(5, "b"), 3:
			tr += "B"
			tr += "+"
		case 5, 0:
			tr += "C"
			if x%3 == 0 {
				break
			}
		}
	case "m":
		tr += "2"
		fallthrough
	default:
		tr += "3"
		fallthrough
	case "d":
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0263() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0263(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0263(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case func() bool { tr += "a"; return x > 7 }():
		tr += "0"
		if x%3 == 2 {
			break
		}
	default:
		tr += "1"
		fallthrough
	case x%2 == 1:
		tr += "2"
		tr += "+"
	case x%2 == 1:
		tr += "3"
		if x%3 == 0 {
			break sw
		}
	case x < 1:
		tr += "4"
		switch y1 := x % 7; y1 {
		case 6:
			tr += "A"
			tr += "+"
			fallthrough
		case 11:
			tr += "B"
			tr += "+"
			fallthrough
		default:
			tr += "C"
			tr += "+"
			fallthrough
		case 10:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
	case dv(x, 0) > 0, c(x < 3, "b"):
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0264() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0264(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0264(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		if x == 1 {
			return "r0"
		}
	case 0:
		tr += "1"
	case "t":
		tr += "2"
		tr += "+"
		fallthrough
	case 1.5:
		tr += "3"
		if x%3 == 2 {
			break
		}
		switch sv(x) {
		case "j":
			tr += "A"
			tr += "+"
			fallthrough
		case "b":
			tr += "B"
			if x == 5 {
				panic("p")
			}
			tr += "+"
		case "g":
			tr += "C"
			fallthrough
		case "f", "i":
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		default:
			tr += "E"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case 1, int32(1):
		tr += "4"
		switch sv(x) {
		case "d":
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case "i":
			tr += "B"
			if x%3 == 0 {
				break
			}
			fallthrough
		case ls("c", "a"), ls("d", "b"):
			tr += "C"
			if x%3 == 2 {
				break
			}
			fallthrough
		case ls("a", "c"):
			tr += "D"
			fallthrough
		case "b":
			tr += "E"
			tr += "+"
			fallthrough
		default:
			tr += "F"
		}
	}
	tr += "."
	return "v"
}

func u0265() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0265(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0265(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case y0 < 0:
			tr += "0"
			tr += "+"
		case y0 < 10:
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0266() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0266(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0266(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case ls("d", "a"):
		tr += "0"
		switch sv(x) {
		case "n":
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += "+"
		return "0"
	case ls("a", "b"):
		tr += "1"
		switch pv(x) {
		case "t":
			tr += "A"
		case 'r':
			tr += "B"
			tr += "+"
		case "s", av(1, "c"):
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case true, 2.5:
			tr += "D"
			if x == 9 {
				return "rD"
			}
			tr += "+"
		case av(2.5, "d"), 2:
			tr += "E"
			if x%3 == 0 {
				break
			}
		}
		tr += "+"
		return "1"
	case "b":
		tr += "2"
		tr += "+"
		return "2"
	case ls("e", "e"):
		tr += "3"
		tr += "+"
		return "3"
	default:
		tr += "4"
		fallthrough
	case ls("d", "f"):
		tr += "5"
		if x == 1 {
			return "r5"
		}
		tr += "+"
		return "5"
	}
}

func u0267() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0267(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0267(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case k2:
		tr += "0"
		switch y1 := x + 1; {
		case dv(y1, 4) > 0, y1 > 0:
			tr += "A"
			fallthrough
		case c(y1 < 3, "a"):
			tr += "B"
		case dv(y1, 4) > 1:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case c(y1 < 10, "b"):
			tr += "D"
			fallthrough
		default:
			tr += "E"
			tr += "+"
		}
	case lv(1, "c"):
		tr += "1"
		tr += "+"
	case lv(3, "d"), k3:
		tr += "2"
		switch pv(x) {
		case av(true, "e"):
			tr += "A"
		case 2:
			tr += "B"
			if x == 0 {
				return "rB"
			}
			tr += "+"
			fallthrough
		case int64(1), 'r':
			tr += "C"
			tr += "+"
		case false, 0:
			tr += "D"
		case true:
			tr += "E"
			if x == 3 {
				return "rE"
			}
		}
	case k9:
		tr += "3"
	case 12, k6:
		tr += "4"
	case k6:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0268() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0268(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0268(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case c(x < 3, "a"):
		tr += "0"
		if x%3 == 0 {
			break
		}
	case x < 8, dv(x, 10) > 0:
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		switch {
		case x < 1, c(x < 3, "b"):
			tr += "A"
		case anyOf(x, []int{0, 1}...):
			tr += "B"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
			fallthrough
		default:
			tr += "C"
			if x%3 == 0 {
				break
			}
			fallthrough
		case x%2 == 0, func() bool { tr += "c"; return x > 2 }():
			tr += "D"
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0269() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0269(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0269(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case 1.5:
			tr += "0"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 'r', int64(1):
			tr += "1"
			if i == 1 {
				break loop
			}
		case nil:
			tr += "2"
			fallthrough
		case false:
			tr += "3"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case uint8(1), 2.5:
			tr += "4"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0270() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0270(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0270(x int) (r string) {
sw:
	switch x {
	case lv(7, "a"):
		tr += "0"
		fallthrough
	case 1:
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		fallthrough
	case lv(2, "b"), lv(7, "c"):
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0271() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0271(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0271(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case "s":
		tr += "0"
		fallthrough
	case 2:
		tr += "1"
		tr += "+"
		fallthrough
	case 2.5, "t":
		tr += "2"
		fallthrough
	case 'r':
		tr += "3"
		switch y1 := x + 1; {
		case anyOf(y1, []int{6}...):
			tr += "A"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
			fallthrough
		case dv(y1, 2) > 0:
			tr += "B"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case 1.5:
		tr += "4"
		fallthrough
	case true, uint8(1):
		tr += "5"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0272() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0272(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0272(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch y0 := z % 7; y0 {
		default:
			tr += "0"
			if x == 9 {
				return "r0"
			}
			switch z {
			case k0:
				tr += "A"
				fallthrough
			case k9, k8:
				tr += "B"
			case k3:
				tr += "C"
				tr += "+"
			}
		case 10:
			tr += "1"
			if x%4 == 1 {
				goto done
			}
			tr += "+"
			fallthrough
		case k5:
			tr += "2"
			if x%3 == 2 {
				break sw
			}
			switch pv(z) {
			case av("s", "a"), nil:
				tr += "A"
				tr += "+"
			default:
				tr += "B"
				tr += "+"
				fallthrough
			case true:
				tr += "C"
				if x%3 == 1 {
					break
				}
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0273() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0273(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0273(x int) (r string) {
	switch y0 := x % 7; y0 {
	case lv(8, "a"):
		tr += "0"
		if x == 7 {
			return "r0"
		}
		tr += "+"
	case 8:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0274() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0274(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0274(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case ls("c", "a"), "l":
		tr += "0"
		fallthrough
	case "k", ls("b", "b"):
		tr += "1"
		if x%4 == 0 {
			goto done
		}
		tr += "+"
	default:
		tr += "2"
		switch y1 := x + 1; {
		case c(y1 < 3, "c"):
			tr += "A"
			if x%4 == 2 {
				goto done
			}
			fallthrough
		case dv(y1, 1) > 0:
			tr += "B"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
		case dv(y1, 6) > 2, anyOf(y1, []int{8, 1, 8}...):
			tr += "C"
			if x == 2 {
				return "rC"
			}
			fallthrough
		default:
			tr += "D"
			if x%3 == 2 {
				break sw
			}
		case y1 < 3:
			tr += "E"
			if x == 9 {
				return "rE"
			}
			tr += "+"
			fallthrough
		case dv(y1, 6) > 0:
			tr += "F"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case ls("c", "d"):
		tr += "3"
		switch {
		case c(x >= 2, "e") && c(x < 5, "f"):
			tr += "A"
		case dv(x, 5) > 3:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case dv(x, 6) > 2:
			tr += "C"
			tr += "+"
		case x < 5, c(x < 1, "g"):
			tr += "D"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
		case c(x < 9, "h"):
			tr += "E"
		}
		fallthrough
	case ls("b", "i"):
		tr += "4"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0275() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0275(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0275(x int) (r string) {
	defer rec(&r)
	switch x {
	case 13:
		tr += "0"
		if x%4 == 0 {
			goto done
		}
	case 4, 11:
		tr += "1"
		if x == 3 {
			panic("p")
		}
		tr += "+"
	case 10:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch sv(x) {
		default:
			tr += "A"
			if x == 2 {
				return "rA"
			}
			tr += "+"
			fallthrough
		case "j", "n":
			tr += "B"
			if x == 8 {
				panic("p")
			}
			fallthrough
		case "c":
			tr += "C"
			if x == 2 {
				return "rC"
			}
			fallthrough
		case "h":
			tr += "D"
		case "b":
			tr += "E"
			tr += "+"
		case "e":
			tr += "F"
			if x == 3 {
				return "rF"
			}
			tr += "+"
		}
		tr += "+"
	case 6, 0:
		tr += "3"
	case 2:
		tr += "4"
		if x == 4 {
			panic("p")
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0276() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0276(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0276(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case k4:
			tr += "0"
		default:
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0277() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0277(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0277(x int) (r string) {
	switch x {
	case lv(9, "a"), lv(6, "b"):
		tr += "0"
		tr += "+"
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0278() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0278(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0278(x int) (r string) {
	switch x {
	case lv(8, "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case 4:
		tr += "1"
		tr += "+"
	case lv(2, "b"), lv(6, "c"):
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case lv(4, "d"):
		tr += "3"
		tr += "+"
	case 7, lv(5, "e"):
		tr += "4"
		switch x {
		case 11:
			tr += "A"
		default:
			tr += "B"
		case k0:
			tr += "C"
			if x == 6 {
				return "rC"
			}
		}
	}
	tr += "."
	return "v"
}

func u0279() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0279(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0279(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 1:
		tr += "0"
		tr += "+"
	case "s", uint8(1):
		tr += "1"
		if x == 3 {
			panic("p")
		}
		tr += "+"
	case int32(1), int64(1):
		tr += "2"
	case false, 2:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0280() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0280(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0280(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case lv(1, "a"):
		tr += "0"
		if x == 7 {
			panic("p")
		}
		tr += "+"
	case k3:
		tr += "1"
		switch pv(x) {
		case av(true, "b"):
			tr += "A"
		case "s":
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case av(nil, "c"):
			tr += "C"
		case av("s", "d"), 2:
			tr += "D"
		case int64(1):
			tr += "E"
		case av(2, "e"):
			tr += "F"
		}
	default:
		tr += "2"
	case 3:
		tr += "3"
	case lv(6, "f"), k4:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0281() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0281(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0281(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case "i", ls("b", "a"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		switch sv(x) {
		case "d":
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		default:
			tr += "B"
		case ls("e", "b"), ls("b", "c"):
			tr += "C"
			tr += "+"
		}
		fallthrough
	case ls("e", "d"), "a":
		tr += "1"
		switch {
		default:
			tr += "A"
			fallthrough
		case c(x >= 6, "e") && c(x < 9, "f"):
			tr += "B"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case "k":
		tr += "2"
		if x%3 == 1 {
			break sw
		}
		switch x {
		case lv(1, "g"):
			tr += "A"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		default:
			tr += "B"
			fallthrough
		case lv(0, "h"), k2:
			tr += "C"
			if x == 3 {
				return "rC"
			}
			tr += "+"
		case 3, lv(6, "i"):
			tr += "D"
			tr += "+"
			fallthrough
		case k9:
			tr += "E"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "3"
		if x%3 == 2 {
			break sw
		}
	case "f":
		tr += "4"
		fallthrough
	case ls("e", "j"), "m":
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0282() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0282(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0282(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	default:
		tr += "0"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
		fallthrough
	case x < 10:
		tr += "1"
		fallthrough
	case c(x < 8, "a"):
		tr += "2"
	case c(x < 4, "b"), c(x < 8, "c"):
		tr += "3"
		fallthrough
	case c(x >= 9, "d") && c(x < 12, "e"):
		tr += "4"
		if x%3 == 0 {
			break
		}
		tr += "+"
	case anyOf(x, []int{8}...):
		tr += "5"
		if x%4 == 1 {
			goto done
		}
		switch sv(x) {
		case "l", "d":
			tr += "A"
			if x == 2 {
				panic("p")
			}
			tr += "+"
		case "j":
			tr += "B"
			if x == 3 {
				return "rB"
			}
			tr += "+"
			fallthrough
		case "e":
			tr += "C"
			if x == 8 {
				return "rC"
			}
			fallthrough
		case "m", "g":
			tr += "D"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0283() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0283(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0283(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		if x == 8 {
			return "r0"
		}
	case k6:
		tr += "1"
	case k9:
		tr += "2"
		tr += "+"
	case lv(9, "a"), lv(7, "b"):
		tr += "3"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case 9:
		tr += "4"
		tr += "+"
	case 6:
		tr += "5"
		if x%3 == 2 {
			break
		}
		switch pv(x) {
		case av(2, "c"), av(1, "d"):
			tr += "A"
			fallthrough
		default:
			tr += "B"
			tr += "+"
		case av(2, "e"):
			tr += "C"
			fallthrough
		case av(2, "f"), av(2, "g"):
			tr += "D"
			if x%3 == 0 {
				break
			}
		case av("s", "h"):
			tr += "E"
			tr += "+"
			fallthrough
		case av(nil, "i"):
			tr += "F"
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0284() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0284(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0284(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "i":
			tr += "0"
			tr += "+"
			fallthrough
		case "d":
			tr += "1"
			tr += "+"
			fallthrough
		case "m":
			tr += "2"
			switch y1 := z % 7; y1 {
			case 7:
				tr += "A"
				tr += "+"
			case 8:
				tr += "B"
				if i == 1 {
					break loop
				}
				fallthrough
			default:
				tr += "C"
				if x%3 == 2 {
					continue
				}
				tr += "+"
				fallthrough
			case lv(3, "a"), k5:
				tr += "D"
				tr += "+"
				fallthrough
			case k2, lv(3, "b"):
				tr += "E"
				if x%3 == 2 {
					continue loop
				}
				tr += "+"
				fallthrough
			case lv(1, "c"):
				tr += "F"
				if i == 1 {
					break loop
				}
				tr += "+"
			}
		case "k", "g":
			tr += "3"
			fallthrough
		case "f":
			tr += "4"
			if x == 1 {
				return "r4"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0285() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0285(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0285(x int) (r string) {
	switch sv(x) {
	case "m":
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 4 {
			return "r1"
		}
		return "1"
	case "d":
		tr += "2"
		tr += "+"
		return "2"
	case ls("d", "a"):
		tr += "3"
		tr += "+"
		fallthrough
	case "l":
		tr += "4"
		fallthrough
	case ls("e", "b"):
		tr += "5"
		switch y1 := x % 7; y1 {
		case 0:
			tr += "A"
			tr += "+"
		case 4:
			tr += "B"
			fallthrough
		case 13, 6:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case 2:
			tr += "D"
			tr += "+"
		}
		return "5"
	}
}

func u0286() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0286(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0286(x int) (r string) {
	switch {
	case x%2 == 0, x < 8:
		tr += "0"
	case anyOf(x, []int{4, 0}...):
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0287() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0287(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0287(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case dv(y0, 5) > 2, c(y0 >= 3, "a") && c(y0 < 6, "b"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case y0 < 4:
		tr += "1"
		if x%3 == 2 {
			break
		}
	case c(y0 < 5, "c"), y0 > 0:
		tr += "2"
		tr += "+"
	case dv(y0, 2) > 3:
		tr += "3"
		if x == 6 {
			return "r3"
		}
		switch pv(x) {
		case av(true, "d"):
			tr += "A"
		case 1:
			tr += "B"
		default:
			tr += "C"
			if x%3 == 1 {
				break
			}
			fallthrough
		case "s":
			tr += "D"
			if x%3 == 0 {
				break
			}
		}
		tr += "+"
	case c(y0 < 0, "e"):
		tr += "4"
		tr += "+"
	case y0%2 == 0:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0288() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0288(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0288(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case nil:
		tr += "1"
		return "1"
	}
}

func u0289() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0289(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0289(x int) (r string) {
	defer rec(&r)
	switch {
	case func() bool { tr += "a"; return x > 5 }():
		tr += "0"
		switch {
		default:
			tr += "A"
			if x%3 == 1 {
				break
			}
		case x < 6:
			tr += "B"
			fallthrough
		case x%2 == 1, anyOf(x, []int{5, 9}...):
			tr += "C"
		}
	case c(x < 9, "b"):
		tr += "1"
		switch pv(x) {
		case "t", 1.5:
			tr += "A"
			tr += "+"
			fallthrough
		case int64(1):
			tr += "B"
			tr += "+"
			fallthrough
		case av(1, "c"), 2.5:
			tr += "C"
			if x == 4 {
				return "rC"
			}
		case 1:
			tr += "D"
			if x == 0 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 0:
			tr += "E"
			tr += "+"
		}
	default:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0290() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0290(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0290(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		tr += "+"
		return "0"
	case av(nil, "a"):
		tr += "1"
		if x == 0 {
			return "r1"
		}
		switch sv(x) {
		case "m":
			tr += "A"
			if x == 8 {
				return "rA"
			}
			fallthrough
		case "l":
			tr += "B"
		default:
			tr += "C"
		case "c":
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "b":
			tr += "E"
		}
		tr += "+"
		return "1"
	case false:
		tr += "2"
		switch {
		case c(x < 9, "b"):
			tr += "A"
			if x == 6 {
				return "rA"
			}
			fallthrough
		default:
			tr += "B"
		}
		tr += "+"
		return "2"
	case 1:
		tr += "3"
		if x == 6 {
			panic("p")
		}
		tr += "+"
		return "3"
	case av("s", "c"):
		tr += "4"
		if x == 4 {
			return "r4"
		}
		return "4"
	}
}

func u0291() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0291(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0291(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case 6:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case 3, 12:
		tr += "1"
		if x%3 == 0 {
			break
		}
		switch x {
		case lv(2, "a"):
			tr += "A"
			tr += "+"
		case k2, lv(4, "b"):
			tr += "B"
			if x == 2 {
				return "rB"
			}
			tr += "+"
			fallthrough
		case k1:
			tr += "C"
			tr += "+"
		default:
			tr += "D"
			tr += "+"
		}
		tr += "+"
	case 4, 11:
		tr += "2"
	case 9:
		tr += "3"
		if x == 6 {
			panic("p")
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
			fallthrough
		case true:
			tr += "B"
			tr += "+"
		case av(int64(1), "c"):
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case av(2, "d"):
			tr += "D"
			tr += "+"
		case av(2.5, "e"):
			tr += "E"
		case 1, av(1, "f"):
			tr += "F"
			if x == 6 {
				panic("p")
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0292() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0292(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0292(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 4) > 3, x > 7:
		tr += "0"
		tr += "+"
	case x > 9:
		tr += "1"
		if x == 6 {
			panic("p")
		}
	case x < 6:
		tr += "2"
		if x%3 == 1 {
			break
		}
	case dv(x, 5) > 1, x < 2:
		tr += "3"
		tr += "+"
	case x < 7, x < 5:
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0293() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0293(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0293(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case true:
			tr += "0"
			if x%3 == 0 {
				continue
			}
			tr += "+"
		case av(int64(1), "a"), "t":
			tr += "1"
			tr += "+"
			fallthrough
		case int64(1):
			tr += "2"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0294() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0294(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0294(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		default:
			tr += "0"
			fallthrough
		case z%2 == 1:
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0295() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0295(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0295(x int) (r string) {
sw:
	switch x {
	case lv(7, "a"):
		tr += "0"
		tr += "+"
	case lv(8, "b"):
		tr += "1"
		fallthrough
	case lv(5, "c"):
		tr += "2"
	default:
		tr += "3"
		if x%3 == 1 {
			break sw
		}
	}
	tr += "."
	return "v"
}

func u0296() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0296(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0296(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		default:
			tr += "0"
		case anyOf(z, []int{3, 0, 1}...):
			tr += "1"
			tr += "+"
		case dv(z, 0) > 0:
			tr += "2"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0297() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0297(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0297(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "f":
		tr += "0"
		switch pv(x) {
		default:
			tr += "A"
			if x == 4 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 0:
			tr += "B"
			fallthrough
		case av(1, "a"):
			tr += "C"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
		}
		tr += "+"
	case "e":
		tr += "1"
		tr += "+"
		fallthrough
	default:
		tr += "2"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0298() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0298(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0298(x int) (r string) {
sw:
	switch y0 := x + 1; {
	case c(y0 < 1, "a"):
		tr += "0"
		if x%3 == 2 {
			break sw
		}
		switch pv(x) {
		case nil:
			tr += "A"
			tr += "+"
		case false:
			tr += "B"
		}
		tr += "+"
	case func() bool { tr += "b"; return y0 > 4 }():
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
			fallthrough
		case av(1, "c"):
			tr += "B"
		}
	default:
		tr += "2"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case y0 < 1:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0299() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0299(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0299(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case lv(9, "a"), lv(7, "b"):
		tr += "0"
		if x == 3 {
			return "r0"
		}
		tr += "+"
		return "0"
	default:
		tr += "1"
		if x == 3 {
			panic("p")
		}
		tr += "+"
		return "1"
	case lv(5, "c"), 8:
		tr += "2"
		if x == 5 {
			panic("p")
		}
		return "2"
	case lv(7, "d"):
		tr += "3"
		return "3"
	}
}

func u0300() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0300(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0300(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "l", "n":
			tr += "0"
			fallthrough
		case ls("b", "a"), ls("c", "b"):
			tr += "1"
			if x%3 == 0 {
				break
			}
		case ls("e", "c"), ls("d", "d"):
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		default:
			tr += "3"
			fallthrough
		case ls("e", "e"), "a":
			tr += "4"
			if x%4 == 1 {
				goto done
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0301() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0301(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0301(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x < 10:
		tr += "0"
		if x == 9 {
			return "r0"
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case 'r':
			tr += "B"
		case "s":
			tr += "C"
			tr += "+"
		case 1:
			tr += "D"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		case 2.5:
			tr += "E"
		}
	default:
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		fallthrough
	case anyOf(x, []int{2, 0, 6}...):
		tr += "2"
	case dv(x, 10) > 2:
		tr += "3"
		tr += "+"
		fallthrough
	case x < 4:
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0302() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0302(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0302(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch sv(z) {
		case "a":
			tr += "0"
			if x%3 == 0 {
				continue
			}
		case "k":
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch z {
			case lv(6, "a"), lv(1, "b"):
				tr += "A"
			case lv(4, "c"):
				tr += "B"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				fallthrough
			default:
				tr += "C"
				tr += "+"
			}
		default:
			tr += "2"
			tr += "+"
		case "d":
			tr += "3"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
		case ls("b", "d"):
			tr += "4"
			if x%3 == 1 {
				continue
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0303() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0303(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0303(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k9, lv(8, "a"):
		tr += "0"
		if x%3 == 0 {
			break
		}
	default:
		tr += "1"
		tr += "+"
	case 0, lv(2, "b"):
		tr += "2"
		if x == 8 {
			panic("p")
		}
		switch {
		default:
			tr += "A"
			if x%3 == 0 {
				break
			}
		case x < 3:
			tr += "B"
			if x%3 == 2 {
				break
			}
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0304() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0304(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0304(x int) (r string) {
	switch sv(x) {
	case "e":
		tr += "0"
		switch tv(x) {
		case lv(7, "a"), 13:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case k1:
			tr += "B"
			tr += "+"
		case lv(8, "b"):
			tr += "C"
			if x%3 == 0 {
				break
			}
		case lv(1, "c"):
			tr += "D"
			tr += "+"
		}
		tr += "+"
	case "h":
		tr += "1"
		switch {
		case c(x < 4, "d"):
			tr += "A"
			tr += "+"
		case anyOf(x, []int{7, 6, 3}...), x < 0:
			tr += "B"
			if x == 2 {
				return "rB"
			}
			tr += "+"
			fallthrough
		case c(x < 8, "e"), x < 5:
			tr += "C"
			if x%4 == 2 {
				goto done
			}
			fallthrough
		default:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case x > 4:
			tr += "E"
			tr += "+"
			fallthrough
		case anyOf(x, []int{9, 3}...):
			tr += "F"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		fallthrough
	case "n", "g":
		tr += "2"
		if x == 5 {
			return "r2"
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case true:
			tr += "B"
		case av(2.5, "f"):
			tr += "C"
			tr += "+"
		case 1:
			tr += "D"
			tr += "+"
		case 0:
			tr += "E"
		}
	default:
		tr += "3"
		if x%3 == 2 {
			break
		}
		switch pv(x) {
		case int32(1), 2.5:
			tr += "A"
			if x%3 == 1 {
				break
			}
		default:
			tr += "B"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0305() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0305(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0305(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		case lv(4, "a"):
			tr += "0"
			if x%3 == 0 {
				continue
			}
			fallthrough
		case k4, 5:
			tr += "1"
			if x%3 == 0 {
				break
			}
		case lv(6, "b"), lv(8, "c"):
			tr += "2"
			tr += "+"
		case lv(7, "d"):
			tr += "3"
			tr += "+"
		case lv(4, "e"):
			tr += "4"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case 12:
			tr += "5"
			if x == 1 {
				return "r5"
			}
			switch y1 := z + 1; {
			case c(y1 >= 8, "f") && c(y1 < 11, "g"):
				tr += "A"
				tr += "+"
				fallthrough
			case dv(y1, 0) > 0, y1%2 == 0:
				tr += "B"
				if x == 4 {
					panic("p")
				}
				tr += "+"
				fallthrough
			case c(y1 < 1, "h"), c(y1 < 2, "i"):
				tr += "C"
				if i == 1 {
					break loop
				}
				tr += "+"
			case y1 < 4:
				tr += "D"
				fallthrough
			case y1 < 3:
				tr += "E"
				if x == 9 {
					panic("p")
				}
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0306() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0306(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0306(x int) (r string) {
	defer rec(&r)
	switch x {
	case 1, lv(7, "a"):
		tr += "0"
		if x%4 == 2 {
			goto done
		}
	default:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case k7:
		tr += "2"
		if x == 2 {
			return "r2"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0307() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0307(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0307(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch y0 := z + 1; {
		case dv(y0, 10) > 3:
			tr += "0"
			switch pv(z) {
			case true:
				tr += "A"
				if x == 6 {
					panic("p")
				}
				fallthrough
			case false:
				tr += "B"
				fallthrough
			default:
				tr += "C"
				if x%3 == 0 {
					break sw
				}
			case 0:
				tr += "D"
				if x == 7 {
					panic("p")
				}
				fallthrough
			case 1:
				tr += "E"
			}
			tr += "+"
		case func() bool { tr += "a"; return y0 > 3 }():
			tr += "1"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
			fallthrough
		case c(y0 < 4, "b"):
			tr += "2"
			fallthrough
		case func() bool { tr += "c"; return y0 > 4 }():
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0308() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0308(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0308(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k1:
		tr += "0"
	case lv(8, "a"):
		tr += "1"
	case lv(1, "b"):
		tr += "2"
		fallthrough
	case lv(8, "c"), 9:
		tr += "3"
		tr += "+"
		fallthrough
	default:
		tr += "4"
		if x == 5 {
			panic("p")
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0309() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0309(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0309(x int) (r string) {
	switch pv(x) {
	case 2:
		tr += "0"
		fallthrough
	case av(true, "a"):
		tr += "1"
		fallthrough
	case "t":
		tr += "2"
		fallthrough
	case av(2.5, "b"), 2.5:
		tr += "3"
	case av(2, "c"), int64(1):
		tr += "4"
		if x == 3 {
			return "r4"
		}
		switch {
		case c(x < 7, "d"):
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case x < 7:
			tr += "B"
			if x == 8 {
				return "rB"
			}
			tr += "+"
		default:
			tr += "C"
		case x < 9:
			tr += "D"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0310() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0310(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0310(x int) (r string) {
	defer rec(&r)
	switch x {
	case k8:
		tr += "0"
		if x == 4 {
			panic("p")
		}
		tr += "+"
		return "0"
	case lv(3, "a"), k9:
		tr += "1"
		switch pv(x) {
		case av(nil, "b"), av(nil, "c"):
			tr += "A"
			tr += "+"
			fallthrough
		case "t", av(true, "d"):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case nil:
			tr += "C"
			tr += "+"
		case av(2, "e"):
			tr += "D"
		case 2:
			tr += "E"
			tr += "+"
		case av(nil, "f"):
			tr += "F"
			tr += "+"
		}
		return "1"
	default:
		tr += "2"
		tr += "+"
		return "2"
	case lv(3, "g"):
		tr += "3"
		tr += "+"
		return "3"
	case lv(5, "h"):
		tr += "4"
		switch x {
		case lv(9, "i"), lv(2, "j"):
			tr += "A"
			if x == 6 {
				return "rA"
			}
		case k2, lv(4, "k"):
			tr += "B"
			if x == 4 {
				return "rB"
			}
			tr += "+"
		default:
			tr += "C"
			if x%3 == 1 {
				break
			}
		case lv(0, "l"):
			tr += "D"
			if x%3 == 0 {
				break
			}
		}
		return "4"
	case 6, k5:
		tr += "5"
		tr += "+"
		return "5"
	}
}

func u0311() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0311(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0311(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x < 5, x < 7:
		tr += "0"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
		fallthrough
	case x < 7, c(x < 5, "a"):
		tr += "1"
		switch {
		case c(x < 1, "b"):
			tr += "A"
			fallthrough
		case c(x < 8, "c"):
			tr += "B"
			if x%3 == 1 {
				break sw
			}
		}
	case c(x < 3, "d"):
		tr += "2"
		fallthrough
	case func() bool { tr += "e"; return x > 1 }(), c(x >= 4, "f") && c(x < 7, "g"):
		tr += "3"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
		fallthrough
	case x > 9:
		tr += "4"
	case c(x < 10, "h"), x > 10:
		tr += "5"
		switch {
		case x > 0, c(x >= 5, "i") && c(x < 8, "j"):
			tr += "A"
		default:
			tr += "B"
			if x == 1 {
				panic("p")
			}
		}
	}
	tr += "."
	return "v"
}

func u0312() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0312(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0312(x int) (r string) {
	switch {
	case c(x < 3, "a"), c(x >= 7, "b") && c(x < 10, "c"):
		tr += "0"
		tr += "+"
		fallthrough
	case x%2 == 0:
		tr += "1"
		switch x {
		case 9:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case k3:
			tr += "B"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
		default:
			tr += "C"
			tr += "+"
		case lv(5, "d"), 4:
			tr += "D"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0313() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0313(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0313(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 4:
		tr += "0"
		if x%3 == 2 {
			break
		}
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0314() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0314(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0314(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch {
		case func() bool { tr += "a"; return z > 8 }():
			tr += "0"
			if x%3 == 2 {
				break sw
			}
			switch sv(z) {
			case "l", "e":
				tr += "A"
				tr += "+"
			case "n":
				tr += "B"
				if i == 1 {
					break loop
				}
				tr += "+"
			case "i", "h":
				tr += "C"
				if x%3 == 2 {
					break
				}
				tr += "+"
			case "d":
				tr += "D"
				tr += "+"
			case "a", "g":
				tr += "E"
			}
			fallthrough
		case dv(z, 4) > 0:
			tr += "1"
			fallthrough
		case z < 6, z < 0:
			tr += "2"
			if x%3 == 1 {
				break sw
			}
			fallthrough
		case z < 4, anyOf(z, []int{2, 9, 7}...):
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0315() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0315(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0315(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		default:
			tr += "0"
			if x == 2 {
				panic("p")
			}
			fallthrough
		case z < 6:
			tr += "1"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0316() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0316(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0316(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case func() bool { tr += "a"; return y0 > 1 }():
			tr += "0"
			tr += "+"
			fallthrough
		case c(y0 < 2, "b"):
			tr += "1"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case anyOf(y0, []int{1, 5}...):
			tr += "2"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case dv(y0, 6) > 2, y0 < 5:
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch tv(z) {
			case 13:
				tr += "A"
				tr += "+"
				fallthrough
			default:
				tr += "B"
				if x%3 == 2 {
					continue loop
				}
			}
			fallthrough
		case y0 < 5, c(y0 < 4, "c"):
			tr += "4"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		default:
			tr += "5"
			if x == 7 {
				panic("p")
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0317() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0317(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0317(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(5, "a"):
		tr += "0"
		if x == 0 {
			panic("p")
		}
		tr += "+"
	case k0, lv(1, "b"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case k8, lv(2, "c"):
		tr += "2"
		tr += "+"
	default:
		tr += "3"
		if x%3 == 0 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0318() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0318(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0318(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		tr += "+"
	case uint8(1):
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0319() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0319(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0319(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "e":
		tr += "0"
		tr += "+"
	case "f", "c":
		tr += "1"
	case "i":
		tr += "2"
		switch x {
		case 9:
			tr += "A"
			fallthrough
		case k6:
			tr += "B"
			tr += "+"
		}
	case "b", "j":
		tr += "3"
		if x == 3 {
			return "r3"
		}
	case "k":
		tr += "4"
		if x%3 == 1 {
			break
		}
		fallthrough
	default:
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0320() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0320(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0320(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		default:
			tr += "0"
			tr += "+"
			fallthrough
		case 4:
			tr += "1"
			tr += "+"
			fallthrough
		case 10:
			tr += "2"
			if x%3 == 1 {
				continue loop
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0321() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0321(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0321(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "j":
			tr += "0"
			fallthrough
		case "f", "k":
			tr += "1"
			tr += "+"
			fallthrough
		case "l":
			tr += "2"
			if x == 6 {
				return "r2"
			}
			tr += "+"
		case "h", "c":
			tr += "3"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0322() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0322(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0322(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 10) > 2:
		tr += "0"
		tr += "+"
	case x > 6:
		tr += "1"
		fallthrough
	default:
		tr += "2"
		if x == 7 {
			panic("p")
		}
		switch sv(x) {
		case "k":
			tr += "A"
			tr += "+"
		case ls("c", "a"):
			tr += "B"
			if x == 2 {
				return "rB"
			}
		case ls("e", "b"):
			tr += "C"
			if x == 1 {
				return "rC"
			}
			fallthrough
		case ls("e", "c"):
			tr += "D"
			tr += "+"
			fallthrough
		default:
			tr += "E"
		}
	case dv(x, 4) > 1:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0323() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0323(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0323(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case av(2.5, "a"), av(2.5, "b"):
		tr += "0"
		switch y1 := x + 1; {
		default:
			tr += "A"
			if x%3 == 2 {
				break
			}
		case func() bool { tr += "c"; return y1 > 8 }():
			tr += "B"
			tr += "+"
			fallthrough
		case func() bool { tr += "d"; return y1 > 9 }():
			tr += "C"
			if x == 1 {
				panic("p")
			}
		case y1 < 0, y1 > 5:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += "+"
		fallthrough
	case nil:
		tr += "1"
	case 2:
		tr += "2"
	case "s", 1.5:
		tr += "3"
		if x == 3 {
			return "r3"
		}
		tr += "+"
	default:
		tr += "4"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case av(nil, "e"):
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0324() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0324(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0324(x int) (r string) {
	switch tv(x) {
	case lv(8, "a"), lv(0, "b"):
		tr += "0"
		tr += "+"
		fallthrough
	case lv(9, "c"), lv(9, "d"):
		tr += "1"
	case k2:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0325() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0325(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0325(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(2, "a"):
		tr += "0"
	case k7:
		tr += "1"
		switch pv(x) {
		case 0:
			tr += "A"
			fallthrough
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case 'r':
			tr += "C"
			tr += "+"
			fallthrough
		case "t":
			tr += "D"
			if x == 6 {
				return "rD"
			}
			fallthrough
		case "s":
			tr += "E"
			tr += "+"
		}
	case k7, lv(8, "b"):
		tr += "2"
		switch {
		case x > 1:
			tr += "A"
		default:
			tr += "B"
			if x == 7 {
				return "rB"
			}
			tr += "+"
		case func() bool { tr += "c"; return x > 7 }():
			tr += "C"
			tr += "+"
		}
	case k3:
		tr += "3"
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case 'r':
			tr += "B"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case "t":
			tr += "C"
			tr += "+"
			fallthrough
		case 2:
			tr += "D"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0326() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0326(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0326(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		if x == 6 {
			panic("p")
		}
	case lv(6, "a"):
		tr += "1"
		tr += "+"
		fallthrough
	case k4:
		tr += "2"
		if x == 5 {
			return "r2"
		}
		tr += "+"
	case lv(6, "b"):
		tr += "3"
		if x == 4 {
			panic("p")
		}
		fallthrough
	case k3, 4:
		tr += "4"
		switch tv(x) {
		case k9:
			tr += "A"
			tr += "+"
		default:
			tr += "B"
		case lv(0, "c"):
			tr += "C"
			fallthrough
		case lv(8, "d"):
			tr += "D"
			if x%3 == 1 {
				break
			}
		}
		fallthrough
	case k2:
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0327() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0327(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0327(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case 1, nil:
			tr += "0"
			tr += "+"
			fallthrough
		case 0:
			tr += "1"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0328() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0328(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0328(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch z {
		default:
			tr += "0"
			switch {
			case c(z < 2, "a"), anyOf(z, []int{6}...):
				tr += "A"
			case c(z < 1, "b"), c(z >= 10, "c") && c(z < 13, "d"):
				tr += "B"
			case z < 7:
				tr += "C"
				tr += "+"
			case func() bool { tr += "e"; return z > 7 }(), z < 10:
				tr += "D"
			case dv(z, 10) > 2, c(z < 0, "f"):
				tr += "E"
				if x%3 == 1 {
					break
				}
			}
			tr += "+"
			fallthrough
		case lv(3, "g"):
			tr += "1"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0329() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0329(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0329(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(6, "a"):
		tr += "0"
		if x == 2 {
			return "r0"
		}
		switch sv(x) {
		case "k":
			tr += "A"
		case ls("a", "b"), ls("c", "c"):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case ls("b", "d"):
			tr += "C"
			tr += "+"
		case ls("b", "e"):
			tr += "D"
			if x == 7 {
				panic("p")
			}
		case "a", ls("a", "f"):
			tr += "E"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case 7:
		tr += "2"
		switch pv(x) {
		case av(1, "g"):
			tr += "A"
			fallthrough
		case 2:
			tr += "B"
			fallthrough
		default:
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case av("s", "h"):
			tr += "D"
			tr += "+"
		case "s", 'r':
			tr += "E"
		}
		tr += "+"
		fallthrough
	case lv(9, "i"):
		tr += "3"
		fallthrough
	case lv(0, "j"):
		tr += "4"
		return "4"
	}
}

func u0330() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0330(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0330(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
	case 3:
		tr += "1"
		if x == 3 {
			panic("p")
		}
		switch sv(x) {
		case "d", "f":
			tr += "A"
			if x == 9 {
				return "rA"
			}
		case "e", "k":
			tr += "B"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case "m":
			tr += "C"
			tr += "+"
			fallthrough
		case "l":
			tr += "D"
			tr += "+"
		case "c":
			tr += "E"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case "n":
			tr += "F"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0331() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0331(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0331(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		tr += "+"
	case k2:
		tr += "1"
		fallthrough
	case lv(1, "a"):
		tr += "2"
		if x == 6 {
			panic("p")
		}
	case k5:
		tr += "3"
	case k2:
		tr += "4"
		switch y1 := x % 7; y1 {
		case 0, 6:
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case 5:
			tr += "B"
			if x%3 == 0 {
				break
			}
			fallthrough
		case 3, 1:
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case 11:
			tr += "D"
			if x == 9 {
				return "rD"
			}
			tr += "+"
		default:
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case 2:
			tr += "F"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		}
		tr += "+"
		fallthrough
	case lv(6, "b"):
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0332() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0332(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0332(x int) (r string) {
	switch tv(x) {
	case k6, k0:
		tr += "0"
		tr += "+"
	case 12:
		tr += "1"
		switch y1 := x + 1; {
		case c(y1 < 8, "a"):
			tr += "A"
			tr += "+"
			fallthrough
		case c(y1 < 4, "b"):
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
	case lv(5, "c"):
		tr += "2"
		if x == 5 {
			return "r2"
		}
	case lv(5, "d"):
		tr += "3"
	case 0:
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0333() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0333(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0333(x int) (r string) {
	switch x {
	case lv(0, "a"):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case lv(8, "b"):
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		if x == 4 {
			return "r2"
		}
		switch tv(x) {
		default:
			tr += "A"
		case lv(7, "c"):
			tr += "B"
			tr += "+"
		case k3:
			tr += "C"
			if x%3 == 0 {
				break
			}
		}
		tr += "+"
	case k0:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0334() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0334(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0334(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case y0 < 10:
			tr += "0"
			if x == 6 {
				return "r0"
			}
			switch {
			case z > 7:
				tr += "A"
				tr += "+"
				fallthrough
			case z < 8, c(z < 1, "a"):
				tr += "B"
			case dv(z, 0) > 0, z > 9:
				tr += "C"
				fallthrough
			default:
				tr += "D"
				if x == 8 {
					panic("p")
				}
			case dv(z, 4) > 3:
				tr += "E"
				tr += "+"
			}
			fallthrough
		default:
			tr += "1"
			switch tv(z) {
			case 3:
				tr += "A"
				if x%3 == 0 {
					continue
				}
				fallthrough
			case k1:
				tr += "B"
			case lv(7, "b"):
				tr += "C"
				if x == 0 {
					panic("p")
				}
				tr += "+"
				fallthrough
			case 10:
				tr += "D"
				if x%3 == 2 {
					break
				}
				fallthrough
			default:
				tr += "E"
				if x%3 == 2 {
					break
				}
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0335() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0335(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0335(x int) (r string) {
sw:
	switch {
	case x < 3:
		tr += "0"
		if x == 5 {
			return "r0"
		}
	default:
		tr += "1"
	case func() bool { tr += "a"; return x > 9 }():
		tr += "2"
		if x%3 == 2 {
			break
		}
	case x > 7, x%2 == 1:
		tr += "3"
		if x%3 == 1 {
			break sw
		}
	case x%2 == 1:
		tr += "4"
		if x == 8 {
			return "r4"
		}
	}
	tr += "."
	return "v"
}

func u0336() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0336(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0336(x int) (r string) {
	switch x {
	case k5, lv(7, "a"):
		tr += "0"
		tr += "+"
		fallthrough
	case k8:
		tr += "1"
		fallthrough
	default:
		tr += "2"
		if x == 4 {
			return "r2"
		}
	}
	tr += "."
	return "v"
}

func u0337() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0337(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0337(x int) (r string) {
	defer rec(&r)
	switch {
	case x > 2:
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 6 {
			return "r1"
		}
		switch x {
		case 5, 1:
			tr += "A"
		case 7, 2:
			tr += "B"
			tr += "+"
		case 11:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case 6, 3:
			tr += "D"
			if x == 7 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 4:
			tr += "E"
			if x%3 == 2 {
				break
			}
		case 12:
			tr += "F"
		}
		tr += "+"
		return "1"
	case x < 0:
		tr += "2"
		tr += "+"
		fallthrough
	case c(x >= 6, "a") && c(x < 9, "b"):
		tr += "3"
		return "3"
	}
}

func u0338() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0338(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0338(x int) (r string) {
sw:
	switch {
	case x%2 == 1:
		tr += "0"
		switch pv(x) {
		case "s":
			tr += "A"
			fallthrough
		case av(nil, "a"):
			tr += "B"
			tr += "+"
		case true:
			tr += "C"
			if x%3 == 1 {
				break sw
			}
			fallthrough
		case false:
			tr += "D"
			tr += "+"
			fallthrough
		case 'r':
			tr += "E"
			tr += "+"
		case av(int64(1), "b"):
			tr += "F"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case func() bool { tr += "c"; return x > 4 }():
		tr += "1"
	case anyOf(x, []int{6, 1, 2}...), c(x < 6, "d"):
		tr += "2"
		fallthrough
	case c(x < 8, "e"), x < 8:
		tr += "3"
		if x == 5 {
			return "r3"
		}
	case x < 8:
		tr += "4"
		switch {
		default:
			tr += "A"
			if x%4 == 1 {
				goto done
			}
			fallthrough
		case c(x >= 7, "f") && c(x < 10, "g"):
			tr += "B"
			tr += "+"
		case c(x < 10, "h"):
			tr += "C"
			tr += "+"
		case anyOf(x, []int{7}...), x < 5:
			tr += "D"
			tr += "+"
		case func() bool { tr += "i"; return x > 9 }():
			tr += "E"
			tr += "+"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0339() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0339(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0339(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch sv(x) {
		default:
			tr += "A"
		case "i":
			tr += "B"
			tr += "+"
		case "b":
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "a", "c":
			tr += "D"
			tr += "+"
		case "f", "h":
			tr += "E"
			tr += "+"
		}
		return "0"
	case k5, 5:
		tr += "1"
		tr += "+"
		return "1"
	case 4, lv(3, "a"):
		tr += "2"
		tr += "+"
		return "2"
	case k0, lv(0, "b"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "3"
	case k4:
		tr += "4"
		if x == 6 {
			panic("p")
		}
		tr += "+"
		return "4"
	}
}

func u0340() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0340(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0340(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case lv(7, "a"):
			tr += "0"
			tr += "+"
		case k1:
			tr += "1"
			if x%3 == 2 {
				continue
			}
			tr += "+"
			fallthrough
		case k0:
			tr += "2"
			if x%3 == 2 {
				break
			}
		case k4:
			tr += "3"
			if x%3 == 1 {
				continue
			}
			switch y1 := z % 7; y1 {
			default:
				tr += "A"
			case k4:
				tr += "B"
				if x%3 == 2 {
					break
				}
			case lv(8, "b"):
				tr += "C"
				tr += "+"
				fallthrough
			case lv(4, "c"):
				tr += "D"
			case k4, lv(0, "d"):
				tr += "E"
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0341() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0341(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0341(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "b":
			tr += "0"
			if x%3 == 1 {
				continue
			}
		case "d":
			tr += "1"
			tr += "+"
			fallthrough
		case "f":
			tr += "2"
			fallthrough
		case "n":
			tr += "3"
			if x == 2 {
				return "r3"
			}
			tr += "+"
			fallthrough
		case "j":
			tr += "4"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch sv(z) {
			case "l":
				tr += "A"
				if x%3 == 1 {
					continue loop
				}
			case "h":
				tr += "B"
				if i == 1 {
					break loop
				}
				tr += "+"
				fallthrough
			case "m":
				tr += "C"
				tr += "+"
			case "k", "b":
				tr += "D"
				fallthrough
			default:
				tr += "E"
				fallthrough
			case "d":
				tr += "F"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0342() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0342(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0342(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case k8, lv(8, "a"):
		tr += "0"
		switch y1 := x + 1; {
		default:
			tr += "A"
			if x%3 == 2 {
				break
			}
		case dv(y1, 0) > 3:
			tr += "B"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		fallthrough
	case k1:
		tr += "2"
		tr += "+"
		fallthrough
	case lv(4, "b"):
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0343() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0343(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0343(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		if x == 4 {
			panic("p")
		}
		switch {
		case anyOf(x, []int{3, 1}...), c(x < 5, "a"):
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case x < 1:
			tr += "C"
			fallthrough
		case c(x >= 2, "b") && c(x < 5, "c"), x%2 == 1:
			tr += "D"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case dv(x, 2) > 2:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "1"
	}
}

func u0344() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0344(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0344(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case true, 2:
		tr += "0"
		fallthrough
	case "t":
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch sv(x) {
		case "k":
			tr += "A"
		case "m":
			tr += "B"
			if x == 6 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case "f":
			tr += "C"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
		case "d", "j":
			tr += "D"
			if x == 2 {
				return "rD"
			}
			tr += "+"
		}
		fallthrough
	case 'r', av(1, "a"):
		tr += "2"
		switch x {
		case lv(8, "b"):
			tr += "A"
			tr += "+"
		case k0:
			tr += "B"
			tr += "+"
		case lv(0, "c"):
			tr += "C"
			tr += "+"
		}
		fallthrough
	case "s":
		tr += "3"
	case false:
		tr += "4"
		if x == 7 {
			panic("p")
		}
		switch y1 := x % 7; y1 {
		case 5:
			tr += "A"
			fallthrough
		default:
			tr += "B"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0345() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0345(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0345(x int) (r string) {
	switch x {
	case k7, k4:
		tr += "0"
		switch x {
		case lv(6, "a"):
			tr += "A"
		case lv(3, "b"), k6:
			tr += "B"
			tr += "+"
		default:
			tr += "C"
		}
		fallthrough
	default:
		tr += "1"
		tr += "+"
	case lv(6, "c"):
		tr += "2"
		fallthrough
	case 5:
		tr += "3"
		tr += "+"
	case lv(0, "d"):
		tr += "4"
		if x == 7 {
			return "r4"
		}
		tr += "+"
		fallthrough
	case k9:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0346() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0346(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0346(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "e":
			tr += "0"
			if x%3 == 1 {
				continue
			}
			fallthrough
		case "d":
			tr += "1"
			fallthrough
		case "l":
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			switch tv(z) {
			case lv(5, "a"):
				tr += "A"
				if x == 0 {
					panic("p")
				}
			case lv(4, "b"):
				tr += "B"
				tr += "+"
			case 13:
				tr += "C"
			case k6, lv(0, "c"):
				tr += "D"
			default:
				tr += "E"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0347() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0347(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0347(x int) (r string) {
	switch pv(x) {
	case nil, "t":
		tr += "0"
		fallthrough
	default:
		tr += "1"
		if x%4 == 1 {
			goto done
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0348() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0348(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0348(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case 2.5:
			tr += "0"
			if i == 1 {
				break loop
			}
			tr += "+"
			fallthrough
		default:
			tr += "1"
		case int64(1):
			tr += "2"
			switch {
			case dv(z, 4) > 2:
				tr += "A"
				tr += "+"
			case func() bool { tr += "a"; return z > 8 }():
				tr += "B"
				tr += "+"
			case z > 2:
				tr += "C"
			case anyOf(z, []int{0, 0}...):
				tr += "D"
			case anyOf(z, []int{8, 9}...):
				tr += "E"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0349() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0349(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0349(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case ls("e", "a"), "m":
		tr += "0"
		if x == 9 {
			return "r0"
		}
		tr += "+"
		return "0"
	default:
		tr += "1"
		if x == 6 {
			panic("p")
		}
		switch pv(x) {
		case 2.5:
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case av(true, "b"), false:
			tr += "B"
			if x == 3 {
				return "rB"
			}
		case true:
			tr += "C"
			tr += "+"
		case "s":
			tr += "D"
			tr += "+"
		}
		return "1"
	case ls("e", "c"):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "2"
	case ls("e", "d"):
		tr += "3"
		return "3"
	}
}

func u0350() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0350(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0350(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "j":
			tr += "0"
			tr += "+"
			fallthrough
		case ls("b", "a"):
			tr += "1"
		case ls("b", "b"), "m":
			tr += "2"
			tr += "+"
		case "f", ls("d", "c"):
			tr += "3"
			fallthrough
		case "a", "k":
			tr += "4"
			if x == 4 {
				return "r4"
			}
		case "b":
			tr += "5"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0351() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0351(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0351(x int) (r string) {
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
	case lv(2, "a"):
		tr += "1"
		if x == 2 {
			return "r1"
		}
	case lv(2, "b"), lv(2, "c"):
		tr += "2"
		tr += "+"
	case lv(0, "d"):
		tr += "3"
		if x%4 == 0 {
			goto done
		}
	case lv(8, "e"):
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch {
		case x < 4:
			tr += "A"
			tr += "+"
			fallthrough
		case c(x < 2, "f"):
			tr += "B"
			fallthrough
		case x%2 == 1:
			tr += "C"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case x < 9:
			tr += "D"
		case x > 1:
			tr += "E"
			if x == 0 {
				return "rE"
			}
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0352() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0352(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0352(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case nil:
		tr += "0"
		if x == 7 {
			return "r0"
		}
		tr += "+"
		return "0"
	default:
		tr += "1"
		return "1"
	case av(true, "a"), true:
		tr += "2"
		if x == 4 {
			panic("p")
		}
		tr += "+"
		return "2"
	}
}

func u0353() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0353(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0353(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(2, "a"):
		tr += "0"
		if x == 7 {
			return "r0"
		}
		switch x {
		case 12:
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 13:
			tr += "B"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case 11, 6:
			tr += "C"
		case 10:
			tr += "D"
			tr += "+"
		case 7:
			tr += "E"
			tr += "+"
		}
	case k6:
		tr += "1"
		tr += "+"
		fallthrough
	case k9:
		tr += "2"
		tr += "+"
		fallthrough
	case 1:
		tr += "3"
		tr += "+"
		fallthrough
	case lv(8, "b"):
		tr += "4"
		if x == 8 {
			return "r4"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0354() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0354(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0354(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case dv(x, 10) > 1, c(x >= 10, "a") && c(x < 13, "b"):
		tr += "0"
		if x%3 == 2 {
			break
		}
		switch y1 := x % 7; y1 {
		case 3:
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case k9, lv(8, "c"):
			tr += "B"
			fallthrough
		case lv(9, "d"):
			tr += "C"
			if x%3 == 1 {
				break
			}
		case lv(4, "e"):
			tr += "D"
			if x == 3 {
				panic("p")
			}
		}
		fallthrough
	case x < 3:
		tr += "1"
		fallthrough
	case dv(x, 6) > 2:
		tr += "2"
		fallthrough
	default:
		tr += "3"
	case c(x < 1, "f"):
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		fallthrough
	case x < 1:
		tr += "5"
		switch x {
		case 13, 10:
			tr += "A"
			tr += "+"
		default:
			tr += "B"
			if x == 4 {
				panic("p")
			}
			fallthrough
		case k0:
			tr += "C"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0355() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0355(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0355(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 9) > 1:
		tr += "0"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case dv(x, 5) > 1, x < 10:
		tr += "1"
	case x > 9:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0356() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0356(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0356(x int) (r string) {
	switch pv(x) {
	case av(2.5, "a"), 0:
		tr += "0"
		tr += "+"
		return "0"
	case uint8(1), av(nil, "b"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch pv(x) {
		case 1:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case true:
			tr += "B"
			fallthrough
		default:
			tr += "C"
			if x%3 == 0 {
				break
			}
			fallthrough
		case 'r':
			tr += "D"
		case nil:
			tr += "E"
			fallthrough
		case int64(1):
			tr += "F"
		}
		tr += "+"
		fallthrough
	case av(2.5, "c"), 2.5:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case av(1, "d"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "3"
	case 1:
		tr += "4"
		switch x {
		case lv(2, "e"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			fallthrough
		case lv(6, "f"):
			tr += "B"
			fallthrough
		case 1:
			tr += "C"
			tr += "+"
		case 7:
			tr += "D"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
		fallthrough
	default:
		tr += "5"
		return "5"
	}
}

func u0357() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0357(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0357(x int) (r string) {
	switch pv(x) {
	case false:
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x%4 == 1 {
			goto done
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0358() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0358(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0358(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case 2:
		tr += "1"
		fallthrough
	case 'r':
		tr += "2"
		switch x {
		case lv(5, "a"):
			tr += "A"
		case lv(9, "b"):
			tr += "B"
			if x == 2 {
				return "rB"
			}
			tr += "+"
			fallthrough
		case k4:
			tr += "C"
			tr += "+"
			fallthrough
		case k9, k5:
			tr += "D"
		}
		return "2"
	}
}

func u0359() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0359(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0359(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 >= 7, "a") && c(y0 < 10, "b"), anyOf(y0, []int{0}...):
		tr += "0"
	case y0 > 6:
		tr += "1"
		tr += "+"
	case c(y0 < 4, "c"):
		tr += "2"
		if x == 9 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case y0 < 1:
		tr += "3"
		tr += "+"
	case c(y0 >= 6, "d") && c(y0 < 9, "e"), y0 > 3:
		tr += "4"
		tr += "+"
	case y0 < 2:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0360() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0360(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0360(x int) (r string) {
	switch y0 := x + 1; {
	case y0 < 0, y0%2 == 1:
		tr += "0"
		if x%3 == 2 {
			break
		}
		switch y1 := x % 7; y1 {
		case lv(3, "a"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			fallthrough
		default:
			tr += "B"
			if x%4 == 2 {
				goto done
			}
		case lv(2, "b"):
			tr += "C"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
			fallthrough
		case 0:
			tr += "D"
		}
		tr += "+"
	case y0%2 == 0:
		tr += "1"
		tr += "+"
	default:
		tr += "2"
		if x == 5 {
			return "r2"
		}
		tr += "+"
	case y0 < 6:
		tr += "3"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0361() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0361(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0361(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		default:
			tr += "0"
		case c(z >= 6, "a") && c(z < 9, "b"), c(z < 3, "c"):
			tr += "1"
			if x == 4 {
				return "r1"
			}
			tr += "+"
		case z > 9:
			tr += "2"
			if x%3 == 0 {
				break
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0362() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0362(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0362(x int) (r string) {
	defer rec(&r)
sw:
	switch x {
	case lv(0, "a"):
		tr += "0"
		tr += "+"
	case lv(4, "b"), lv(6, "c"):
		tr += "1"
		switch tv(x) {
		default:
			tr += "A"
			tr += "+"
		case lv(8, "d"):
			tr += "B"
		case 9:
			tr += "C"
		case k2:
			tr += "D"
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		if x%3 == 1 {
			break sw
		}
	}
	tr += "."
	return "v"
}

func u0363() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0363(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0363(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		if x%3 == 0 {
			break
		}
		tr += "+"
	case 11, 12:
		tr += "1"
		if x == 4 {
			panic("p")
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0364() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0364(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0364(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		default:
			tr += "0"
			switch tv(z) {
			case 11, 12:
				tr += "A"
				if x == 2 {
					panic("p")
				}
			case 6, 0:
				tr += "B"
				tr += "+"
			case 9:
				tr += "C"
				tr += "+"
				fallthrough
			case 13:
				tr += "D"
				tr += "+"
				fallthrough
			case 10:
				tr += "E"
			case 7, 1:
				tr += "F"
				tr += "+"
			}
			fallthrough
		case z < 9, c(z < 3, "a"):
			tr += "1"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case anyOf(z, []int{2, 7, 5}...):
			tr += "2"
			switch sv(z) {
			case "e":
				tr += "A"
				tr += "+"
			case "f":
				tr += "B"
				tr += "+"
			case "h":
				tr += "C"
			case "j":
				tr += "D"
				if x%3 == 1 {
					continue
				}
			case "a":
				tr += "E"
			}
			tr += "+"
			fallthrough
		case dv(z, 5) > 2:
			tr += "3"
			switch {
			case z < 7:
				tr += "A"
				tr += "+"
				fallthrough
			default:
				tr += "B"
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0365() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0365(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0365(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case ls("b", "a"):
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case ls("c", "b"):
		tr += "2"
		tr += "+"
	case ls("e", "c"):
		tr += "3"
		if x == 1 {
			return "r3"
		}
		tr += "+"
	case "k":
		tr += "4"
		switch tv(x) {
		default:
			tr += "A"
		case lv(2, "d"):
			tr += "B"
			if x%4 == 1 {
				goto done
			}
			tr += "+"
		}
		fallthrough
	case "g", "e":
		tr += "5"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0366() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0366(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0366(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 10, z < 0:
			tr += "0"
			tr += "+"
		default:
			tr += "1"
			if x == 9 {
				panic("p")
			}
			switch {
			case z < 2, dv(z, 4) > 1:
				tr += "A"
				if x == 9 {
					return "rA"
				}
				tr += "+"
				fallthrough
			case c(z < 8, "a"):
				tr += "B"
				tr += "+"
			default:
				tr += "C"
				if x == 3 {
					return "rC"
				}
				tr += "+"
			case func() bool { tr += "b"; return z > 7 }(), c(z >= 4, "c") && c(z < 7, "d"):
				tr += "D"
				if x%3 == 2 {
					break
				}
				tr += "+"
			case c(z < 4, "e"):
				tr += "E"
				tr += "+"
			}
			tr += "+"
		case z < 0:
			tr += "2"
		case c(z >= 6, "f") && c(z < 9, "g"), func() bool { tr += "h"; return z > 1 }():
			tr += "3"
			switch y1 := z + 1; {
			case func() bool { tr += "i"; return y1 > 0 }(), anyOf(y1, []int{1}...):
				tr += "A"
			case c(y1 >= 1, "j") && c(y1 < 4, "k"), y1 < 10:
				tr += "B"
			case func() bool { tr += "l"; return y1 > 5 }(), c(y1 < 1, "m"):
				tr += "C"
				fallthrough
			case dv(y1, 6) > 0, c(y1 >= 8, "n") && c(y1 < 11, "o"):
				tr += "D"
				if x%3 == 1 {
					break
				}
				fallthrough
			case c(y1 < 10, "p"):
				tr += "E"
				if x%3 == 2 {
					break
				}
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0367() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0367(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0367(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case ls("a", "a"), "b":
		tr += "0"
		if x%4 == 1 {
			goto done
		}
	case "d":
		tr += "1"
	default:
		tr += "2"
		if x%4 == 1 {
			goto done
		}
		switch sv(x) {
		default:
			tr += "A"
			fallthrough
		case "j":
			tr += "B"
			tr += "+"
		}
		tr += "+"
	case ls("a", "b"):
		tr += "3"
		if x == 4 {
			panic("p")
		}
		switch tv(x) {
		case k4, k6:
			tr += "A"
			tr += "+"
		case k7, lv(1, "c"):
			tr += "B"
			if x%4 == 0 {
				goto done
			}
		case k8, k4:
			tr += "C"
			tr += "+"
		case 1, 6:
			tr += "D"
			if x == 5 {
				panic("p")
			}
			tr += "+"
		}
	case ls("b", "d"), ls("e", "e"):
		tr += "4"
		if x == 7 {
			panic("p")
		}
		tr += "+"
	case ls("e", "f"):
		tr += "5"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0368() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0368(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0368(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 2:
		tr += "0"
		tr += "+"
	case 2.5:
		tr += "1"
		if x == 8 {
			panic("p")
		}
		switch y1 := x % 7; y1 {
		default:
			tr += "A"
			tr += "+"
		case k5:
			tr += "B"
			tr += "+"
		case k3, lv(2, "a"):
			tr += "C"
			if x%4 == 2 {
				goto done
			}
			fallthrough
		case lv(2, "b"):
			tr += "D"
		}
	case 0:
		tr += "2"
		if x == 4 {
			return "r2"
		}
		switch {
		case dv(x, 0) > 0:
			tr += "A"
			if x == 7 {
				return "rA"
			}
			tr += "+"
		case c(x < 2, "c"):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case c(x < 3, "d"):
			tr += "C"
		default:
			tr += "D"
		case x%2 == 0, c(x >= 5, "e") && c(x < 8, "f"):
			tr += "E"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case x%2 == 0:
			tr += "F"
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0369() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0369(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0369(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 0, "a"), x > 1:
		tr += "0"
		if x == 2 {
			panic("p")
		}
		tr += "+"
		return "0"
	default:
		tr += "1"
		if x == 8 {
			panic("p")
		}
		tr += "+"
		return "1"
	}
}

func u0370() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0370(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0370(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	default:
		tr += "0"
		if x%3 == 0 {
			break sw
		}
		switch x {
		case 11:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case 8:
			tr += "B"
			fallthrough
		case 2:
			tr += "C"
			tr += "+"
		default:
			tr += "D"
			if x == 8 {
				panic("p")
			}
			tr += "+"
		case 3, 4:
			tr += "E"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case ls("d", "a"):
		tr += "1"
		switch pv(x) {
		case uint8(1), av(nil, "b"):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case 0:
			tr += "B"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		case av(2, "c"):
			tr += "C"
		case 2.5:
			tr += "D"
			tr += "+"
		default:
			tr += "E"
			if x == 2 {
				return "rE"
			}
			tr += "+"
		case av("s", "d"):
			tr += "F"
			tr += "+"
		}
		tr += "+"
	case "n", ls("d", "e"):
		tr += "2"
		fallthrough
	case ls("e", "f"):
		tr += "3"
		if x%3 == 1 {
			break sw
		}
	case ls("a", "g"):
		tr += "4"
		switch {
		case x < 9, x < 1:
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0371() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0371(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0371(x int) (r string) {
	switch x {
	case lv(1, "a"):
		tr += "0"
	case lv(1, "b"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0372() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0372(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0372(x int) (r string) {
	switch x {
	default:
		tr += "0"
		if x == 1 {
			return "r0"
		}
		fallthrough
	case lv(5, "a"):
		tr += "1"
		return "1"
	}
}

func u0373() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0373(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0373(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case dv(z, 1) > 1:
			tr += "0"
			tr += "+"
		default:
			tr += "1"
			switch z {
			default:
				tr += "A"
				fallthrough
			case lv(8, "a"), k5:
				tr += "B"
				tr += "+"
				fallthrough
			case lv(1, "b"):
				tr += "C"
				if x%3 == 2 {
					break
				}
				tr += "+"
			case 12:
				tr += "D"
				if i == 1 {
					break loop
				}
				tr += "+"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0374() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0374(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0374(x int) (r string) {
	switch pv(x) {
	case 2:
		tr += "0"
	default:
		tr += "1"
		fallthrough
	case av(nil, "a"):
		tr += "2"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0375() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0375(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0375(x int) (r string) {
	defer rec(&r)
sw:
	switch y0 := x % 7; y0 {
	case lv(0, "a"), k0:
		tr += "0"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
	case lv(7, "b"):
		tr += "1"
	case lv(1, "c"), lv(1, "d"):
		tr += "2"
		switch {
		case x < 2:
			tr += "A"
			if x == 1 {
				panic("p")
			}
			tr += "+"
		case x < 5:
			tr += "B"
		case func() bool { tr += "e"; return x > 6 }(), x%2 == 1:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case anyOf(x, []int{9, 0, 4}...):
			tr += "D"
		}
	case lv(3, "f"), lv(1, "g"):
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0376() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0376(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0376(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case dv(y0, 8) > 1, func() bool { tr += "a"; return y0 > 8 }():
		tr += "0"
	default:
		tr += "1"
		if x == 2 {
			return "r1"
		}
		switch sv(x) {
		case "e", "k":
			tr += "A"
			if x%3 == 2 {
				break
			}
		case "j":
			tr += "B"
			tr += "+"
			fallthrough
		case "n":
			tr += "C"
			fallthrough
		case "b", "a":
			tr += "D"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0377() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0377(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0377(x int) (r string) {
	switch y0 := x % 7; y0 {
	case 1:
		tr += "0"
		tr += "+"
	case 8:
		tr += "1"
		if x%3 == 0 {
			break
		}
		fallthrough
	case k0:
		tr += "2"
		if x == 8 {
			return "r2"
		}
	default:
		tr += "3"
		switch y1 := x % 7; y1 {
		case k6, lv(7, "a"):
			tr += "A"
		default:
			tr += "B"
		case lv(8, "b"):
			tr += "C"
			fallthrough
		case 10:
			tr += "D"
			if x == 8 {
				return "rD"
			}
			tr += "+"
		case 2:
			tr += "E"
		}
	}
	tr += "."
	return "v"
}

func u0378() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0378(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0378(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		default:
			tr += "0"
			switch sv(z) {
			case "j":
				tr += "A"
				if x == 3 {
					panic("p")
				}
			default:
				tr += "B"
				tr += "+"
				fallthrough
			case ls("a", "a"):
				tr += "C"
				if x%3 == 1 {
					break
				}
			}
			tr += "+"
			fallthrough
		case "h":
			tr += "1"
			if x%3 == 1 {
				continue loop
			}
			fallthrough
		case "i", "a":
			tr += "2"
			if i == 1 {
				break loop
			}
			fallthrough
		case "j", "k":
			tr += "3"
			tr += "+"
			fallthrough
		case "g":
			tr += "4"
		case "c", "f":
			tr += "5"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0379() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0379(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0379(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case 13, k5:
		tr += "0"
	case 3:
		tr += "1"
		if x%3 == 2 {
			break
		}
		switch pv(x) {
		case true:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case false:
			tr += "C"
		}
		tr += "+"
	case lv(6, "a"), 8:
		tr += "2"
	case k1:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case k4:
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0380() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0380(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0380(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	default:
		tr += "0"
		switch pv(x) {
		default:
			tr += "A"
			if x == 0 {
				panic("p")
			}
			tr += "+"
		case "t":
			tr += "B"
			if x%3 == 2 {
				break sw
			}
		case 1.5:
			tr += "C"
			fallthrough
		case nil:
			tr += "D"
			tr += "+"
			fallthrough
		case 2:
			tr += "E"
			tr += "+"
			fallthrough
		case true:
			tr += "F"
			if x == 9 {
				panic("p")
			}
		}
	case "i":
		tr += "1"
		if x == 9 {
			panic("p")
		}
		tr += "+"
	case "h":
		tr += "2"
		tr += "+"
	case "j":
		tr += "3"
		tr += "+"
	case "e":
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0381() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0381(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0381(x int) (r string) {
	switch y0 := x + 1; {
	case y0 < 10:
		tr += "0"
		if x%3 == 1 {
			break
		}
	case y0%2 == 0:
		tr += "1"
		if x%3 == 2 {
			break
		}
	case c(y0 < 10, "a"):
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0382() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0382(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0382(x int) (r string) {
	defer rec(&r)
	switch x {
	case lv(8, "a"):
		tr += "0"
		switch x {
		default:
			tr += "A"
			fallthrough
		case k0:
			tr += "B"
		}
		return "0"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case lv(0, "b"):
		tr += "2"
		tr += "+"
		fallthrough
	case 3, 6:
		tr += "3"
		tr += "+"
		return "3"
	}
}

func u0383() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0383(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0383(x int) (r string) {
sw:
	switch {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case c(x < 10, "a"):
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		switch pv(x) {
		case true:
			tr += "A"
			if x%3 == 1 {
				break
			}
		case av(1, "b"), int64(1):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0384() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0384(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0384(x int) (r string) {
	switch sv(x) {
	case "c":
		tr += "0"
		fallthrough
	case "g":
		tr += "1"
		return "1"
	default:
		tr += "2"
		switch x {
		case lv(4, "a"):
			tr += "A"
			tr += "+"
		case lv(2, "b"):
			tr += "B"
			tr += "+"
		case lv(9, "c"), lv(7, "d"):
			tr += "C"
		case lv(9, "e"):
			tr += "D"
			tr += "+"
		case k5:
			tr += "E"
			if x == 6 {
				return "rE"
			}
		}
		tr += "+"
		fallthrough
	case "f":
		tr += "3"
		tr += "+"
		fallthrough
	case "j":
		tr += "4"
		tr += "+"
		return "4"
	}
}

func u0385() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0385(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0385(x int) (r string) {
	switch pv(x) {
	case int32(1):
		tr += "0"
		fallthrough
	case true:
		tr += "1"
		tr += "+"
		fallthrough
	case "t", nil:
		tr += "2"
		tr += "+"
	default:
		tr += "3"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0386() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0386(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0386(x int) (r string) {
	switch x {
	case 8:
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0387() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0387(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0387(x int) (r string) {
sw:
	switch sv(x) {
	case "j":
		tr += "0"
		if x == 5 {
			return "r0"
		}
		tr += "+"
	case "l":
		tr += "1"
		if x%3 == 1 {
			break sw
		}
	default:
		tr += "2"
		switch pv(x) {
		default:
			tr += "A"
		case int64(1), 0:
			tr += "B"
		case "s":
			tr += "C"
			if x == 0 {
				return "rC"
			}
			tr += "+"
		case 2.5, 1.5:
			tr += "D"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0388() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0388(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0388(x int) (r string) {
	defer rec(&r)
sw:
	switch x {
	case lv(0, "a"), lv(8, "b"):
		tr += "0"
		tr += "+"
	case k6, lv(8, "c"):
		tr += "1"
		switch x {
		case 7:
			tr += "A"
			tr += "+"
			fallthrough
		case 13:
			tr += "B"
			if x == 0 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case 3:
			tr += "C"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case lv(6, "d"), 3:
		tr += "2"
		if x%3 == 2 {
			break sw
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case "t":
			tr += "B"
			if x%3 == 1 {
				break sw
			}
		case int64(1):
			tr += "C"
			if x == 0 {
				panic("p")
			}
		case 0:
			tr += "D"
			if x%3 == 2 {
				break sw
			}
		}
		tr += "+"
		fallthrough
	case k3:
		tr += "3"
	case lv(6, "e"):
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0389() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0389(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0389(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
		if x == 4 {
			return "r0"
		}
		tr += "+"
		fallthrough
	case k5:
		tr += "1"
		tr += "+"
		fallthrough
	case lv(3, "a"):
		tr += "2"
		if x == 0 {
			panic("p")
		}
		tr += "+"
	case k5:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0390() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0390(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0390(x int) (r string) {
	switch sv(x) {
	case "l":
		tr += "0"
		if x%4 == 1 {
			goto done
		}
	case ls("d", "a"):
		tr += "1"
		fallthrough
	case ls("c", "b"), ls("a", "c"):
		tr += "2"
		if x%4 == 2 {
			goto done
		}
		fallthrough
	case ls("e", "d"):
		tr += "3"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0391() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0391(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0391(x int) (r string) {
	switch x {
	default:
		tr += "0"
		if x%4 == 0 {
			goto done
		}
		switch {
		case func() bool { tr += "a"; return x > 1 }(), c(x < 4, "b"):
			tr += "A"
			tr += "+"
		case anyOf(x, []int{1, 7}...):
			tr += "B"
		default:
			tr += "C"
			if x%3 == 1 {
				break
			}
			fallthrough
		case func() bool { tr += "c"; return x > 5 }():
			tr += "D"
		case x > 4:
			tr += "E"
		}
	case 13:
		tr += "1"
		if x%3 == 1 {
			break
		}
		fallthrough
	case k9:
		tr += "2"
		if x == 8 {
			return "r2"
		}
		tr += "+"
		fallthrough
	case 9:
		tr += "3"
	case 4, lv(0, "d"):
		tr += "4"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0392() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0392(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0392(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 2.5:
		tr += "0"
	case nil, 2:
		tr += "1"
		tr += "+"
	case 'r', int32(1):
		tr += "2"
		if x%3 == 1 {
			break
		}
		tr += "+"
	case 0, false:
		tr += "3"
		tr += "+"
	case uint8(1):
		tr += "4"
		if x == 2 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0393() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0393(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0393(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case anyOf(z, []int{6, 2, 2}...):
			tr += "0"
			tr += "+"
			fallthrough
		default:
			tr += "1"
			if x == 7 {
				return "r1"
			}
			fallthrough
		case z < 2:
			tr += "2"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case z < 2, func() bool { tr += "a"; return z > 8 }():
			tr += "3"
			if x%4 == 2 {
				goto done
			}
			switch tv(z) {
			case 9, 11:
				tr += "A"
			case 12:
				tr += "B"
			case 2:
				tr += "C"
				if x%4 == 0 {
					goto done
				}
				fallthrough
			case 1:
				tr += "D"
				if x%3 == 2 {
					break
				}
			case 10:
				tr += "E"
			}
			fallthrough
		case c(z >= 5, "b") && c(z < 8, "c"):
			tr += "4"
			if x%3 == 0 {
				continue loop
			}
			tr += "+"
			fallthrough
		case c(z < 0, "d"), c(z >= 0, "e") && c(z < 3, "f"):
			tr += "5"
			if x%3 == 1 {
				break
			}
			switch pv(z) {
			case false:
				tr += "A"
			case 1.5, "s":
				tr += "B"
				if x%4 == 2 {
					goto done
				}
			case 2, 0:
				tr += "C"
				tr += "+"
				fallthrough
			case 1, int64(1):
				tr += "D"
				if x%4 == 2 {
					goto done
				}
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0394() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0394(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0394(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "a", "d":
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		if x%3 == 1 {
			break
		}
		switch sv(x) {
		case ls("d", "a"), "h":
			tr += "A"
			if x == 9 {
				panic("p")
			}
			tr += "+"
		default:
			tr += "B"
			fallthrough
		case ls("b", "b"):
			tr += "C"
			fallthrough
		case "i":
			tr += "D"
			tr += "+"
			fallthrough
		case ls("e", "c"):
			tr += "E"
			tr += "+"
		}
		tr += "+"
	case "i":
		tr += "2"
		tr += "+"
		fallthrough
	case "c", "e":
		tr += "3"
		tr += "+"
	case "k":
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0395() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0395(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0395(x int) (r string) {
	switch pv(x) {
	case 1:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	default:
		tr += "1"
		fallthrough
	case int32(1), uint8(1):
		tr += "2"
		if x == 5 {
			return "r2"
		}
		tr += "+"
		fallthrough
	case false:
		tr += "3"
		fallthrough
	case true, 2.5:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "4"
	case 2:
		tr += "5"
		if x == 0 {
			return "r5"
		}
		tr += "+"
		return "5"
	}
}

func u0396() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0396(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0396(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 < 10, "a"), dv(y0, 3) > 0:
		tr += "0"
		fallthrough
	case y0 < 1:
		tr += "1"
		fallthrough
	case anyOf(y0, []int{2}...):
		tr += "2"
		fallthrough
	case anyOf(y0, []int{6, 1}...):
		tr += "3"
		fallthrough
	case y0%2 == 1:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0397() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0397(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0397(x int) (r string) {
	switch tv(x) {
	case 7:
		tr += "0"
	case 4:
		tr += "1"
		if x == 9 {
			return "r1"
		}
		tr += "+"
	case 3, 9:
		tr += "2"
		tr += "+"
		fallthrough
	case 0:
		tr += "3"
		if x%3 == 0 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0398() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0398(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0398(x int) (r string) {
	switch x {
	case lv(3, "a"):
		tr += "0"
		tr += "+"
	case lv(1, "b"):
		tr += "1"
	case k8, k0:
		tr += "2"
		switch {
		case anyOf(x, []int{7}...):
			tr += "A"
			tr += "+"
		default:
			tr += "B"
			if x == 1 {
				return "rB"
			}
		case c(x < 1, "c"), x < 3:
			tr += "C"
			fallthrough
		case x > 2, c(x < 7, "d"):
			tr += "D"
		}
	case lv(6, "e"):
		tr += "3"
		tr += "+"
	case k7:
		tr += "4"
		switch pv(x) {
		case int32(1), false:
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			tr += "+"
		case 2.5:
			tr += "C"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0399() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0399(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0399(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 4, x < 6:
		tr += "0"
		if x == 5 {
			return "r0"
		}
	case x < 6, x > 4:
		tr += "1"
		tr += "+"
	default:
		tr += "2"
		switch {
		case x < 5:
			tr += "A"
			if x == 6 {
				return "rA"
			}
			tr += "+"
		case x%2 == 1:
			tr += "B"
			tr += "+"
		case c(x < 0, "a"):
			tr += "C"
			if x%3 == 1 {
				break
			}
		case func() bool { tr += "b"; return x > 1 }():
			tr += "D"
			tr += "+"
		default:
			tr += "E"
		}
		fallthrough
	case c(x < 7, "c"):
		tr += "3"
		switch pv(x) {
		default:
			tr += "A"
		case uint8(1), 0:
			tr += "B"
		case av(1, "d"), av(2, "e"):
			tr += "C"
			tr += "+"
		case 2:
			tr += "D"
			if x == 9 {
				panic("p")
			}
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0400() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0400(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0400(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case func() bool { tr += "a"; return z > 2 }(), c(z >= 0, "b") && c(z < 3, "c"):
			tr += "0"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case anyOf(z, []int{1}...):
			tr += "1"
			tr += "+"
			fallthrough
		default:
			tr += "2"
			if x == 1 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case dv(z, 9) > 3:
			tr += "3"
			if x == 0 {
				return "r3"
			}
		case dv(z, 6) > 1, z < 3:
			tr += "4"
			tr += "+"
			fallthrough
		case z > 10:
			tr += "5"
			switch tv(z) {
			default:
				tr += "A"
				tr += "+"
				fallthrough
			case 13:
				tr += "B"
			case 9:
				tr += "C"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0401() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0401(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0401(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 0) > 2:
		tr += "0"
		fallthrough
	case x < 6, c(x < 1, "a"):
		tr += "1"
	case x < 8:
		tr += "2"
		tr += "+"
		fallthrough
	default:
		tr += "3"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0402() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0402(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0402(x int) (r string) {
sw:
	switch {
	case x%2 == 1:
		tr += "0"
		if x%3 == 0 {
			break
		}
		switch pv(x) {
		case "s", 1.5:
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
		default:
			tr += "B"
			tr += "+"
		}
		fallthrough
	case x < 8, c(x < 9, "a"):
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
	case x < 8, x < 6:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0403() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0403(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0403(x int) (r string) {
	switch x {
	case k0, lv(7, "a"):
		tr += "0"
		return "0"
	case k9, lv(6, "b"):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch pv(x) {
		case "t":
			tr += "A"
			if x == 2 {
				return "rA"
			}
			tr += "+"
		case 1, int64(1):
			tr += "B"
			if x == 7 {
				return "rB"
			}
			fallthrough
		case "s":
			tr += "C"
			if x == 8 {
				return "rC"
			}
			tr += "+"
			fallthrough
		case 1.5:
			tr += "D"
			tr += "+"
		case true:
			tr += "E"
			if x%3 == 0 {
				break
			}
			tr += "+"
		default:
			tr += "F"
			if x == 0 {
				return "rF"
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "2"
	}
}

func u0404() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0404(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0404(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case x%2 == 1:
		tr += "0"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
	case dv(x, 6) > 3:
		tr += "1"
		tr += "+"
	case x < 5:
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	default:
		tr += "3"
		switch sv(x) {
		case "f":
			tr += "A"
			if x%3 == 2 {
				break
			}
		default:
			tr += "B"
		}
	case func() bool { tr += "a"; return x > 10 }():
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		switch sv(x) {
		case "g":
			tr += "A"
			fallthrough
		case "j":
			tr += "B"
			fallthrough
		case ls("e", "b"), "c":
			tr += "C"
			tr += "+"
		case ls("e", "c"):
			tr += "D"
			fallthrough
		default:
			tr += "E"
		}
		tr += "+"
		fallthrough
	case c(x >= 0, "d") && c(x < 3, "e"):
		tr += "5"
		switch y1 := x % 7; y1 {
		case 12:
			tr += "A"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case 5:
			tr += "C"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case 7:
			tr += "D"
			fallthrough
		case 3, 0:
			tr += "E"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0405() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0405(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0405(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch pv(z) {
		case "t", 'r':
			tr += "0"
			if x%3 == 0 {
				break
			}
			tr += "+"
		default:
			tr += "1"
			if x%4 == 1 {
				goto done
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0406() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0406(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0406(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case 'r':
		tr += "0"
		switch sv(x) {
		case "n", "j":
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case "l":
			tr += "B"
			fallthrough
		default:
			tr += "C"
		}
		tr += "+"
		return "0"
	case int64(1), true:
		tr += "1"
		tr += "+"
		return "1"
	default:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch {
		case c(x < 0, "a"), dv(x, 6) > 1:
			tr += "A"
			tr += "+"
		case dv(x, 7) > 3, c(x < 3, "b"):
			tr += "B"
		}
		return "2"
	}
}

func u0407() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0407(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0407(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z > 0:
			tr += "0"
			tr += "+"
			fallthrough
		case z%2 == 1:
			tr += "1"
			tr += "+"
			fallthrough
		default:
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case func() bool { tr += "a"; return z > 8 }():
			tr += "3"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0408() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0408(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0408(x int) (r string) {
	switch tv(x) {
	case lv(0, "a"):
		tr += "0"
		tr += "+"
		return "0"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case 3, 2:
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch sv(x) {
		case ls("e", "b"):
			tr += "A"
			tr += "+"
		default:
			tr += "B"
			if x == 7 {
				return "rB"
			}
			tr += "+"
		case "k":
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "l", ls("a", "c"):
			tr += "D"
		case ls("a", "d"):
			tr += "E"
			tr += "+"
		case "n":
			tr += "F"
		}
		return "2"
	}
}

func u0409() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0409(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0409(x int) (r string) {
	switch sv(x) {
	case "j", ls("c", "a"):
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		tr += "+"
	case "i", ls("d", "b"):
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0410() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0410(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0410(x int) (r string) {
	defer rec(&r)
sw:
	switch sv(x) {
	case "l":
		tr += "0"
		switch pv(x) {
		case 2:
			tr += "A"
			tr += "+"
		default:
			tr += "B"
		}
		tr += "+"
	case "c":
		tr += "1"
		tr += "+"
		fallthrough
	case "k":
		tr += "2"
		switch sv(x) {
		case "m", "i":
			tr += "A"
		case ls("c", "a"), ls("a", "b"):
			tr += "B"
			tr += "+"
			fallthrough
		default:
			tr += "C"
			tr += "+"
			fallthrough
		case "g", ls("b", "c"):
			tr += "D"
			if x == 8 {
				panic("p")
			}
			fallthrough
		case "b":
			tr += "E"
			tr += "+"
		}
		tr += "+"
	default:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case "j":
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		tr += "+"
		fallthrough
	case "g", "h":
		tr += "5"
		if x == 5 {
			panic("p")
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0411() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0411(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0411(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case anyOf(y0, []int{0, 8}...), c(y0 >= 5, "a") && c(y0 < 8, "b"):
		tr += "0"
		fallthrough
	case dv(y0, 0) > 3:
		tr += "1"
		fallthrough
	case anyOf(y0, []int{1}...):
		tr += "2"
		tr += "+"
	case y0%2 == 1:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0412() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0412(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0412(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	default:
		tr += "0"
		if x == 2 {
			return "r0"
		}
		fallthrough
	case k2:
		tr += "1"
		if x == 9 {
			panic("p")
		}
	case lv(1, "a"):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0413() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0413(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0413(x int) (r string) {
	switch x {
	case lv(8, "a"):
		tr += "0"
		tr += "+"
	case 3:
		tr += "1"
		tr += "+"
	case 2:
		tr += "2"
	case lv(2, "b"):
		tr += "3"
		switch sv(x) {
		case "a":
			tr += "A"
			fallthrough
		default:
			tr += "B"
			if x%4 == 1 {
				goto done
			}
			fallthrough
		case "h", "c":
			tr += "C"
			if x%4 == 0 {
				goto done
			}
			fallthrough
		case "g", "n":
			tr += "D"
		}
		tr += "+"
	case 11:
		tr += "4"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case k6, lv(3, "c"):
		tr += "5"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0414() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0414(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0414(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "0"
	case c(x >= 8, "a") && c(x < 11, "b"):
		tr += "1"
		tr += "+"
		return "1"
	}
}

func u0415() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0415(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0415(x int) (r string) {
	switch x {
	case k5:
		tr += "0"
		if x%3 == 1 {
			break
		}
		fallthrough
	case 3:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	default:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0416() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0416(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0416(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case int64(1):
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case "t", 2.5:
		tr += "1"
		tr += "+"
		return "1"
	case 1.5, "s":
		tr += "2"
		fallthrough
	case 0, 'r':
		tr += "3"
		switch y1 := x + 1; {
		case y1 > 9:
			tr += "A"
		case c(y1 >= 3, "a") && c(y1 < 6, "b"), c(y1 >= 10, "c") && c(y1 < 13, "d"):
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		default:
			tr += "C"
		}
		tr += "+"
		fallthrough
	default:
		tr += "4"
		tr += "+"
		fallthrough
	case true:
		tr += "5"
		if x == 8 {
			panic("p")
		}
		return "5"
	}
}

func u0417() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0417(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0417(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z >= 5, "a") && c(z < 8, "b"):
			tr += "0"
			tr += "+"
		case z%2 == 1, c(z < 2, "c"):
			tr += "1"
			tr += "+"
			fallthrough
		case c(z < 4, "d"):
			tr += "2"
			tr += "+"
			fallthrough
		case z < 2:
			tr += "3"
			tr += "+"
			fallthrough
		default:
			tr += "4"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0418() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0418(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0418(x int) (r string) {
	switch tv(x) {
	case k4:
		tr += "0"
	case 4:
		tr += "1"
		switch sv(x) {
		case "i":
			tr += "A"
			tr += "+"
		case "h":
			tr += "B"
		}
	case lv(7, "a"):
		tr += "2"
		if x == 6 {
			return "r2"
		}
		switch tv(x) {
		case 4:
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case 9, 7:
			tr += "C"
		}
		tr += "+"
	case k9, 7:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0419() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0419(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0419(x int) (r string) {
	defer rec(&r)
sw:
	switch pv(x) {
	case "t", 'r':
		tr += "0"
		tr += "+"
	case av(1, "a"):
		tr += "1"
	default:
		tr += "2"
		fallthrough
	case int64(1):
		tr += "3"
		switch pv(x) {
		case 1.5, 2.5:
			tr += "A"
			fallthrough
		default:
			tr += "B"
			if x%3 == 1 {
				break
			}
			fallthrough
		case uint8(1):
			tr += "C"
			tr += "+"
			fallthrough
		case 2:
			tr += "D"
			if x%3 == 1 {
				break sw
			}
			fallthrough
		case 'r':
			tr += "E"
		}
		tr += "+"
	case av(2.5, "b"):
		tr += "4"
		if x == 8 {
			panic("p")
		}
		switch sv(x) {
		case "c":
			tr += "A"
		default:
			tr += "B"
		case "l", "g":
			tr += "C"
			fallthrough
		case "e":
			tr += "D"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
		}
		fallthrough
	case av(1, "c"), av(2, "d"):
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0420() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0420(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0420(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "b":
		tr += "0"
		fallthrough
	case "e":
		tr += "1"
		switch y1 := x + 1; {
		case y1 < 6, c(y1 < 7, "a"):
			tr += "A"
			if x%3 == 2 {
				break
			}
		case c(y1 < 0, "b"):
			tr += "B"
			tr += "+"
		}
	case "l", "m":
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0421() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0421(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0421(x int) (r string) {
	switch y0 := x % 7; y0 {
	case 6:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case 8:
		tr += "1"
		if x == 4 {
			return "r1"
		}
		fallthrough
	case 3:
		tr += "2"
		if x == 6 {
			return "r2"
		}
		switch x {
		case lv(1, "a"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case k6, lv(3, "b"):
			tr += "B"
			tr += "+"
		case lv(2, "c"), lv(3, "d"):
			tr += "C"
			if x == 3 {
				return "rC"
			}
			fallthrough
		default:
			tr += "D"
			fallthrough
		case 0:
			tr += "E"
			tr += "+"
			fallthrough
		case lv(1, "e"), k5:
			tr += "F"
		}
		tr += "+"
		fallthrough
	case 4:
		tr += "3"
		tr += "+"
		fallthrough
	case 0, 1:
		tr += "4"
		switch y1 := x % 7; y1 {
		case lv(9, "f"):
			tr += "A"
			if x%3 == 0 {
				break
			}
			fallthrough
		case lv(1, "g"):
			tr += "B"
			fallthrough
		case lv(8, "h"):
			tr += "C"
		case lv(4, "i"):
			tr += "D"
		}
	case 2:
		tr += "5"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0422() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0422(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0422(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case uint8(1):
		tr += "0"
		switch {
		case c(x < 1, "a"):
			tr += "A"
			fallthrough
		case x < 8, x > 5:
			tr += "B"
			tr += "+"
			fallthrough
		case dv(x, 3) > 0:
			tr += "C"
			if x%3 == 0 {
				break
			}
			fallthrough
		default:
			tr += "D"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		}
	case int64(1):
		tr += "1"
		tr += "+"
	case nil, 2.5:
		tr += "2"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	case av(true, "b"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case "t":
		tr += "4"
		if x == 9 {
			panic("p")
		}
		switch {
		case dv(x, 8) > 3:
			tr += "A"
			tr += "+"
			fallthrough
		case dv(x, 4) > 2:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case anyOf(x, []int{4, 2}...):
			tr += "C"
			tr += "+"
		case c(x < 10, "c"):
			tr += "D"
			if x%3 == 2 {
				break
			}
		case func() bool { tr += "d"; return x > 5 }():
			tr += "E"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0423() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0423(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0423(x int) (r string) {
	defer rec(&r)
	switch {
	case x%2 == 1:
		tr += "0"
		fallthrough
	case x < 5, func() bool { tr += "a"; return x > 1 }():
		tr += "1"
		fallthrough
	case c(x < 7, "b"):
		tr += "2"
		if x%3 == 2 {
			break
		}
		switch {
		case c(x < 5, "c"):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case anyOf(x, []int{0, 5, 9}...):
			tr += "B"
			if x == 5 {
				panic("p")
			}
			tr += "+"
		}
		tr += "+"
	case dv(x, 7) > 1, c(x < 6, "d"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	default:
		tr += "4"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	}
	tr += "."
	return "v"
}

func u0424() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0424(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0424(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "f":
		tr += "0"
		return "0"
	case "a":
		tr += "1"
		switch y1 := x + 1; {
		case c(y1 < 2, "a"):
			tr += "A"
		case c(y1 < 9, "b"):
			tr += "B"
		case func() bool { tr += "c"; return y1 > 5 }(), c(y1 < 1, "d"):
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case "j":
		tr += "2"
		if x == 2 {
			panic("p")
		}
		fallthrough
	default:
		tr += "3"
		fallthrough
	case "g":
		tr += "4"
		if x == 6 {
			panic("p")
		}
		tr += "+"
		return "4"
	case "n":
		tr += "5"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "5"
	}
}

func u0425() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0425(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0425(x int) (r string) {
	defer rec(&r)
	switch {
	case x < 1, dv(x, 4) > 0:
		tr += "0"
		tr += "+"
	case c(x < 7, "a"), x > 3:
		tr += "1"
		if x == 6 {
			return "r1"
		}
	case c(x >= 6, "b") && c(x < 9, "c"):
		tr += "2"
		tr += "+"
	case anyOf(x, []int{5, 0, 3}...), c(x >= 3, "d") && c(x < 6, "e"):
		tr += "3"
		if x%4 == 0 {
			goto done
		}
	case c(x < 9, "f"):
		tr += "4"
		if x == 4 {
			return "r4"
		}
		switch y1 := x + 1; {
		case y1 < 5:
			tr += "A"
			tr += "+"
			fallthrough
		case y1%2 == 0:
			tr += "B"
		case y1 < 1:
			tr += "C"
			tr += "+"
		case y1 > 4, dv(y1, 5) > 2:
			tr += "D"
		case dv(y1, 8) > 0:
			tr += "E"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case dv(y1, 8) > 2, y1 < 2:
			tr += "F"
			if x%4 == 0 {
				goto done
			}
			tr += "+"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0426() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0426(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0426(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "b":
		tr += "0"
		tr += "+"
		fallthrough
	case ls("c", "a"), ls("d", "b"):
		tr += "1"
		tr += "+"
		fallthrough
	case ls("d", "c"):
		tr += "2"
		if x == 3 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case ls("a", "d"):
		tr += "3"
		tr += "+"
		fallthrough
	case "a":
		tr += "4"
		if x == 1 {
			return "r4"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0427() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0427(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0427(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "l":
		tr += "0"
		if x == 7 {
			return "r0"
		}
	case "n", "m":
		tr += "1"
		if x == 2 {
			panic("p")
		}
		tr += "+"
	case "d", "h":
		tr += "2"
	case "c":
		tr += "3"
		if x == 7 {
			return "r3"
		}
	case "f":
		tr += "4"
		tr += "+"
	case "a":
		tr += "5"
		if x%3 == 0 {
			break
		}
		switch {
		case x < 4:
			tr += "A"
			tr += "+"
			fallthrough
		case c(x >= 4, "a") && c(x < 7, "b"):
			tr += "B"
			if x%3 == 1 {
				break
			}
		case x < 2:
			tr += "C"
		}
	}
	tr += "."
	return "v"
}

func u0428() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0428(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0428(x int) (r string) {
	switch tv(x) {
	case k9:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case lv(4, "a"):
		tr += "1"
	case lv(1, "b"), 5:
		tr += "2"
	case lv(0, "c"):
		tr += "3"
		if x%3 == 1 {
			break
		}
		switch sv(x) {
		case "h":
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			if x == 9 {
				return "rB"
			}
		}
	}
	tr += "."
	return "v"
}

func u0429() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0429(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0429(x int) (r string) {
	defer rec(&r)
	switch x {
	case 3:
		tr += "0"
		switch {
		case c(x < 7, "a"), func() bool { tr += "b"; return x > 8 }():
			tr += "A"
		case c(x < 7, "c"):
			tr += "B"
		case c(x < 0, "d"), c(x < 2, "e"):
			tr += "C"
			if x%3 == 2 {
				break
			}
		case c(x < 10, "f"), dv(x, 6) > 0:
			tr += "D"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case 6:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case 2:
		tr += "2"
		tr += "+"
		fallthrough
	case 9, 13:
		tr += "3"
	case 7, 5:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0430() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0430(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0430(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		tr += "+"
		return "0"
	case 12:
		tr += "1"
		return "1"
	case 8:
		tr += "2"
		switch {
		case func() bool { tr += "a"; return x > 10 }(), c(x < 7, "b"):
			tr += "A"
			if x == 4 {
				panic("p")
			}
			tr += "+"
		case func() bool { tr += "c"; return x > 10 }():
			tr += "B"
			tr += "+"
		default:
			tr += "C"
			if x%3 == 2 {
				break
			}
		case x%2 == 1, x < 8:
			tr += "D"
		case anyOf(x, []int{0, 1, 2}...):
			tr += "E"
			if x == 0 {
				panic("p")
			}
		}
		return "2"
	}
}

func u0431() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0431(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0431(x int) (r string) {
	switch tv(x) {
	case lv(0, "a"):
		tr += "0"
	case 7:
		tr += "1"
		tr += "+"
	default:
		tr += "2"
		if x%3 == 0 {
			break
		}
		switch pv(x) {
		case 'r':
			tr += "A"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case int64(1):
			tr += "B"
			tr += "+"
			fallthrough
		case false:
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			fallthrough
		case 0:
			tr += "D"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case k0:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0432() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0432(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0432(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "n":
		tr += "0"
		if x == 7 {
			panic("p")
		}
		fallthrough
	case "l":
		tr += "1"
		if x == 4 {
			panic("p")
		}
	case "c", "g":
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0433() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0433(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0433(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 1:
			tr += "0"
			tr += "+"
			fallthrough
		case func() bool { tr += "a"; return z > 8 }(), c(z < 4, "b"):
			tr += "1"
			if i == 1 {
				break loop
			}
		case z%2 == 1, z < 1:
			tr += "2"
			fallthrough
		case dv(z, 3) > 2:
			tr += "3"
		case z < 4:
			tr += "4"
			if x%3 == 0 {
				break
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0434() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0434(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0434(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case false:
		tr += "0"
		if x == 8 {
			panic("p")
		}
		fallthrough
	case 2.5, "s":
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case 'r', 1.5:
		tr += "2"
		return "2"
	default:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "3"
	}
}

func u0435() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0435(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0435(x int) (r string) {
	defer rec(&r)
	switch x {
	case 4, 10:
		tr += "0"
		tr += "+"
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0436() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0436(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0436(x int) (r string) {
	defer rec(&r)
	switch tv(x) {
	case k7, k3:
		tr += "0"
		fallthrough
	case lv(8, "a"):
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
		fallthrough
	case lv(1, "b"):
		tr += "2"
		if x%3 == 1 {
			break
		}
		switch x {
		default:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case lv(0, "c"), lv(2, "d"):
			tr += "B"
			if x == 9 {
				panic("p")
			}
		case k3:
			tr += "C"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0437() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0437(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0437(x int) (r string) {
	switch x {
	case 13, k3:
		tr += "0"
		return "0"
	case lv(4, "a"), lv(7, "b"):
		tr += "1"
		tr += "+"
		return "1"
	case k1, 0:
		tr += "2"
		switch pv(x) {
		default:
			tr += "A"
		case false:
			tr += "B"
		}
		tr += "+"
		return "2"
	default:
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		return "3"
	}
}

func u0438() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0438(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0438(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "f":
		tr += "0"
		switch {
		case c(x >= 3, "a") && c(x < 6, "b"):
			tr += "A"
			if x%4 == 2 {
				goto done
			}
			tr += "+"
		case x < 4, x < 1:
			tr += "B"
			tr += "+"
		case anyOf(x, []int{1}...):
			tr += "C"
			tr += "+"
		default:
			tr += "D"
			tr += "+"
		case x%2 == 0:
			tr += "E"
			if x == 7 {
				return "rE"
			}
			tr += "+"
			fallthrough
		case x > 0:
			tr += "F"
			if x%3 == 0 {
				break
			}
		}
	case ls("c", "c"):
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
	case ls("e", "d"):
		tr += "2"
	default:
		tr += "3"
		if x%4 == 2 {
			goto done
		}
		switch x {
		case lv(1, "e"):
			tr += "A"
			if x == 6 {
				panic("p")
			}
			fallthrough
		default:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case 1:
			tr += "C"
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0439() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0439(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0439(x int) (r string) {
	switch sv(x) {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case "c":
		tr += "1"
		tr += "+"
		return "1"
	case ls("b", "a"):
		tr += "2"
		if x == 7 {
			return "r2"
		}
		return "2"
	case "d":
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "3"
	}
}

func u0440() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0440(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0440(x int) (r string) {
	switch sv(x) {
	case "n", "e":
		tr += "0"
		fallthrough
	default:
		tr += "1"
		fallthrough
	case "b":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0441() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0441(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0441(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case y0%2 == 0:
		tr += "0"
		if x == 7 {
			panic("p")
		}
		fallthrough
	case y0 < 6:
		tr += "1"
	case anyOf(y0, []int{3, 8}...), y0 < 5:
		tr += "2"
		tr += "+"
		fallthrough
	case c(y0 < 0, "a"):
		tr += "3"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	case y0 > 9:
		tr += "4"
		tr += "+"
		fallthrough
	case dv(y0, 7) > 3:
		tr += "5"
		if x == 8 {
			return "r5"
		}
	}
	tr += "."
	return "v"
}

func u0442() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0442(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0442(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch {
		default:
			tr += "A"
		case x%2 == 1:
			tr += "B"
			tr += "+"
		case x > 1:
			tr += "C"
			if x%3 == 2 {
				break
			}
		case x > 8:
			tr += "D"
		}
	case av("s", "a"):
		tr += "1"
		if x%4 == 1 {
			goto done
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0443() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0443(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0443(x int) (r string) {
	switch x {
	case 6:
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		if x == 5 {
			return "r1"
		}
		fallthrough
	case 8:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0444() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0444(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0444(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	default:
		tr += "0"
		tr += "+"
		fallthrough
	case ls("d", "a"):
		tr += "1"
		tr += "+"
		return "1"
	case "k":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case ls("d", "b"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case ls("b", "c"):
		tr += "4"
		if x == 0 {
			panic("p")
		}
		tr += "+"
		return "4"
	}
}

func u0445() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0445(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0445(x int) (r string) {
	defer rec(&r)
	switch {
	case func() bool { tr += "a"; return x > 3 }():
		tr += "0"
		if x%3 == 1 {
			break
		}
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case c(x >= 4, "b") && c(x < 7, "c"):
		tr += "2"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0446() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0446(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0446(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "b", ls("d", "a"):
			tr += "0"
			tr += "+"
		case ls("b", "b"):
			tr += "1"
			if x%3 == 2 {
				break
			}
		case "e":
			tr += "2"
			if x == 3 {
				panic("p")
			}
			tr += "+"
		case ls("c", "c"):
			tr += "3"
		case ls("e", "d"):
			tr += "4"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0447() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0447(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0447(x int) (r string) {
	switch {
	default:
		tr += "0"
		fallthrough
	case c(x < 7, "a"), x > 8:
		tr += "1"
		switch y1 := x + 1; {
		case c(y1 < 10, "b"), y1 < 0:
			tr += "A"
			if x == 5 {
				return "rA"
			}
			tr += "+"
		default:
			tr += "B"
			if x%3 == 2 {
				break
			}
		}
		fallthrough
	case c(x < 5, "c"):
		tr += "2"
		switch x {
		case lv(7, "d"), 1:
			tr += "A"
			tr += "+"
			fallthrough
		case lv(1, "e"), lv(0, "f"):
			tr += "B"
			tr += "+"
			fallthrough
		case lv(6, "g"):
			tr += "C"
			fallthrough
		case 2, 9:
			tr += "D"
			tr += "+"
		case lv(3, "h"):
			tr += "E"
			if x%3 == 0 {
				break
			}
			fallthrough
		case 8, lv(8, "i"):
			tr += "F"
			tr += "+"
		}
		return "2"
	}
}

func u0448() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0448(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0448(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		if x == 9 {
			panic("p")
		}
	case 1:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case lv(2, "a"), 7:
		tr += "2"
		if x%4 == 1 {
			goto done
		}
		switch pv(x) {
		case uint8(1):
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case 2, 'r':
			tr += "B"
		case nil:
			tr += "C"
		default:
			tr += "D"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case lv(4, "b"):
		tr += "3"
	case k8:
		tr += "4"
		switch {
		case c(x < 4, "c"):
			tr += "A"
		default:
			tr += "B"
			if x%4 == 0 {
				goto done
			}
		}
		tr += "+"
	case lv(1, "d"), k5:
		tr += "5"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0449() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0449(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0449(x int) (r string) {
	switch pv(x) {
	case "t":
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0450() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0450(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0450(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 6) > 3, dv(x, 8) > 0:
		tr += "0"
		fallthrough
	default:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0451() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0451(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0451(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 5) > 3:
		tr += "0"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	case c(x < 4, "a"):
		tr += "1"
		switch x {
		case 4:
			tr += "A"
		default:
			tr += "B"
			if x%3 == 1 {
				break
			}
			tr += "+"
		case 9:
			tr += "C"
			fallthrough
		case 2:
			tr += "D"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		case 5:
			tr += "E"
			if x == 3 {
				return "rE"
			}
		}
	case x < 8:
		tr += "2"
		tr += "+"
	case anyOf(x, []int{6, 0}...):
		tr += "3"
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case 2.5:
			tr += "B"
			if x == 4 {
				panic("p")
			}
			fallthrough
		case 2:
			tr += "C"
			tr += "+"
			fallthrough
		case "t":
			tr += "D"
			fallthrough
		case "s":
			tr += "E"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case x < 9:
		tr += "4"
		if x%3 == 1 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0452() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0452(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0452(x int) (r string) {
sw:
	switch pv(x) {
	case 1, 2:
		tr += "0"
		tr += "+"
		fallthrough
	case 'r':
		tr += "1"
		if x%4 == 1 {
			goto done
		}
		tr += "+"
		fallthrough
	default:
		tr += "2"
		if x%3 == 2 {
			break sw
		}
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0453() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0453(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0453(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 8, "a"):
		tr += "0"
		if x == 9 {
			panic("p")
		}
		tr += "+"
	case x < 10:
		tr += "1"
		if x == 1 {
			return "r1"
		}
		switch x {
		case lv(4, "b"):
			tr += "A"
			if x%3 == 0 {
				break
			}
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case k7:
			tr += "C"
			tr += "+"
		}
		fallthrough
	case func() bool { tr += "c"; return x > 7 }(), c(x < 8, "d"):
		tr += "2"
		if x == 6 {
			return "r2"
		}
		tr += "+"
		fallthrough
	case x < 6:
		tr += "3"
		switch y1 := x % 7; y1 {
		case k3:
			tr += "A"
			tr += "+"
			fallthrough
		case 9:
			tr += "B"
			if x%3 == 1 {
				break
			}
			fallthrough
		case k2:
			tr += "C"
			tr += "+"
		default:
			tr += "D"
		case k6:
			tr += "E"
			if x%3 == 2 {
				break
			}
		}
	}
	tr += "."
	return "v"
}

func u0454() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0454(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0454(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 5:
			tr += "0"
			fallthrough
		case anyOf(z, []int{2}...), c(z < 5, "a"):
			tr += "1"
			switch pv(z) {
			case uint8(1):
				tr += "A"
				tr += "+"
			case 'r':
				tr += "B"
				if x%3 == 1 {
					continue loop
				}
				tr += "+"
				fallthrough
			default:
				tr += "C"
				tr += "+"
			case int32(1):
				tr += "D"
				if x == 7 {
					panic("p")
				}
				tr += "+"
			}
		case anyOf(z, []int{4}...), c(z < 0, "b"):
			tr += "2"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case c(z >= 9, "c") && c(z < 12, "d"):
			tr += "3"
			tr += "+"
		case anyOf(z, []int{4, 7, 1}...), dv(z, 5) > 2:
			tr += "4"
			if x == 6 {
				return "r4"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0455() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0455(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0455(x int) (r string) {
	defer rec(&r)
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case z < 3:
			tr += "0"
			tr += "+"
			fallthrough
		default:
			tr += "1"
			fallthrough
		case z > 3:
			tr += "2"
			if x == 4 {
				panic("p")
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0456() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0456(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0456(x int) (r string) {
	defer rec(&r)
	switch x {
	default:
		tr += "0"
		return "0"
	case lv(5, "a"), k9:
		tr += "1"
		if x == 2 {
			panic("p")
		}
		return "1"
	case k4:
		tr += "2"
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case av(2.5, "b"):
			tr += "B"
			if x == 5 {
				return "rB"
			}
			tr += "+"
		case nil:
			tr += "C"
			tr += "+"
		case 0:
			tr += "D"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		return "2"
	}
}

func u0457() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0457(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0457(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 < 10, "a"):
		tr += "0"
		if x == 2 {
			panic("p")
		}
		fallthrough
	case y0 < 9:
		tr += "1"
		return "1"
	case y0%2 == 1:
		tr += "2"
		tr += "+"
		return "2"
	default:
		tr += "3"
		if x == 5 {
			panic("p")
		}
		switch sv(x) {
		case "n", "i":
			tr += "A"
			if x == 1 {
				return "rA"
			}
		case "h", "b":
			tr += "B"
		case "f", "k":
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case "d":
			tr += "D"
			if x%3 == 1 {
				break
			}
			fallthrough
		case "c", "m":
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case "l":
			tr += "F"
		}
		tr += "+"
		return "3"
	case dv(y0, 7) > 0, y0 > 9:
		tr += "4"
		fallthrough
	case y0 < 8, c(y0 < 9, "b"):
		tr += "5"
		return "5"
	}
}

func u0458() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0458(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0458(x int) (r string) {
	defer rec(&r)
	switch x {
	case 6:
		tr += "0"
		switch sv(x) {
		case "e", "j":
			tr += "A"
			if x%3 == 0 {
				break
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			if x == 6 {
				return "rB"
			}
		case "i":
			tr += "C"
			if x%3 == 2 {
				break
			}
		case ls("c", "a"):
			tr += "D"
			tr += "+"
		}
		tr += "+"
		return "0"
	default:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch tv(x) {
		default:
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		case lv(4, "b"):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		tr += "+"
		return "1"
	case 11:
		tr += "2"
		switch tv(x) {
		default:
			tr += "A"
			if x == 1 {
				panic("p")
			}
			tr += "+"
		case 11:
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
		return "2"
	case 7:
		tr += "3"
		switch {
		default:
			tr += "A"
			if x == 7 {
				return "rA"
			}
		case anyOf(x, []int{3, 7, 4}...):
			tr += "B"
			if x == 6 {
				return "rB"
			}
			tr += "+"
		case x < 10:
			tr += "C"
			if x%3 == 1 {
				break
			}
		case x%2 == 0:
			tr += "D"
			tr += "+"
		case c(x < 1, "c"):
			tr += "E"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case x > 8:
			tr += "F"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
		tr += "+"
		return "3"
	case 1:
		tr += "4"
		tr += "+"
		return "4"
	case 13, 12:
		tr += "5"
		return "5"
	}
}

func u0459() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0459(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0459(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		fallthrough
	case 1:
		tr += "1"
		if x == 2 {
			panic("p")
		}
		fallthrough
	case nil:
		tr += "2"
		tr += "+"
		fallthrough
	case int32(1):
		tr += "3"
		if x == 3 {
			panic("p")
		}
		fallthrough
	case 1.5:
		tr += "4"
		if x == 9 {
			return "r4"
		}
		tr += "+"
		return "4"
	case int64(1):
		tr += "5"
		if x == 2 {
			return "r5"
		}
		tr += "+"
		return "5"
	}
}

func u0460() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0460(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0460(x int) (r string) {
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case k5:
		tr += "1"
		if x == 6 {
			return "r1"
		}
		tr += "+"
		fallthrough
	case lv(3, "a"):
		tr += "2"
		if x%3 == 1 {
			break
		}
		tr += "+"
		fallthrough
	case lv(1, "b"):
		tr += "3"
		tr += "+"
		fallthrough
	case 3:
		tr += "4"
		switch sv(x) {
		case ls("b", "c"):
			tr += "A"
		default:
			tr += "B"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case lv(1, "d"):
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0461() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0461(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0461(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case 2:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0462() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0462(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0462(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case nil, 1:
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		switch pv(x) {
		default:
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case true:
			tr += "B"
		}
		return "1"
	case 0:
		tr += "2"
		if x == 4 {
			return "r2"
		}
		tr += "+"
		return "2"
	}
}

func u0463() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0463(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0463(x int) (r string) {
	switch pv(x) {
	default:
		tr += "0"
		switch pv(x) {
		case true:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case av(2.5, "a"), nil:
			tr += "B"
			if x%3 == 0 {
				break
			}
		default:
			tr += "C"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case av(1, "b"), av(1, "c"):
			tr += "D"
		case 2:
			tr += "E"
			if x%4 == 0 {
				goto done
			}
		}
		tr += "+"
		fallthrough
	case av(int64(1), "d"):
		tr += "1"
		tr += "+"
	case uint8(1), "t":
		tr += "2"
	case 0, false:
		tr += "3"
	case int32(1):
		tr += "4"
		tr += "+"
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0464() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0464(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0464(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case c(x < 6, "a"):
		tr += "1"
	case x > 0, x > 1:
		tr += "2"
		if x%3 == 0 {
			break
		}
		switch {
		case x < 6, x > 8:
			tr += "A"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case anyOf(x, []int{7, 0}...):
			tr += "B"
			if x == 3 {
				panic("p")
			}
			tr += "+"
			fallthrough
		case x < 0:
			tr += "C"
			fallthrough
		case c(x < 10, "b"):
			tr += "D"
		case x < 4, x < 0:
			tr += "E"
			if x%3 == 2 {
				break
			}
			tr += "+"
			fallthrough
		case anyOf(x, []int{3}...):
			tr += "F"
			tr += "+"
		}
		tr += "+"
	case func() bool { tr += "c"; return x > 1 }(), anyOf(x, []int{2}...):
		tr += "3"
		if x == 0 {
			panic("p")
		}
	}
	tr += "."
	return "v"
}

func u0465() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0465(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0465(x int) (r string) {
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch tv(z) {
		case 4, 2:
			tr += "0"
			if i == 1 {
				break loop
			}
		case 6, 7:
			tr += "1"
			tr += "+"
			fallthrough
		case 10:
			tr += "2"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0466() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0466(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0466(x int) (r string) {
	defer rec(&r)
sw:
	switch pv(x) {
	case 1.5:
		tr += "0"
		if x%3 == 0 {
			break sw
		}
		switch {
		case x%2 == 0:
			tr += "A"
			fallthrough
		case x < 8, c(x < 10, "a"):
			tr += "B"
			tr += "+"
		}
	case true:
		tr += "1"
		if x%3 == 0 {
			break sw
		}
		tr += "+"
		fallthrough
	case uint8(1), 1:
		tr += "2"
		tr += "+"
	default:
		tr += "3"
		if x == 8 {
			panic("p")
		}
		tr += "+"
		fallthrough
	case "s":
		tr += "4"
		if x%3 == 1 {
			break sw
		}
		switch pv(x) {
		case uint8(1), true:
			tr += "A"
			if x%3 == 0 {
				break
			}
		case "t":
			tr += "B"
			fallthrough
		case 2:
			tr += "C"
			tr += "+"
			fallthrough
		default:
			tr += "D"
			if x%3 == 0 {
				break
			}
		case 1, int32(1):
			tr += "E"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		}
	case nil:
		tr += "5"
	}
	tr += "."
	return "v"
}

func u0467() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0467(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0467(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z < 10, "a"):
			tr += "0"
			tr += "+"
			fallthrough
		default:
			tr += "1"
			if x%3 == 2 {
				break
			}
			tr += "+"
		case z < 2:
			tr += "2"
			if x == 6 {
				return "r2"
			}
			switch y1 := z + 1; {
			default:
				tr += "A"
			case c(y1 < 0, "b"):
				tr += "B"
				tr += "+"
			case y1%2 == 1:
				tr += "C"
			}
		case z > 5:
			tr += "3"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0468() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0468(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0468(x int) (r string) {
	switch y0 := x % 7; y0 {
	default:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		return "0"
	case 12, lv(4, "a"):
		tr += "1"
		return "1"
	case k1:
		tr += "2"
		if x == 2 {
			return "r2"
		}
		tr += "+"
		return "2"
	case k6, lv(0, "b"):
		tr += "3"
		tr += "+"
		return "3"
	}
}

func u0469() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0469(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0469(x int) (r string) {
	defer rec(&r)
sw:
	switch {
	case c(x < 0, "a"):
		tr += "0"
		fallthrough
	case x > 2:
		tr += "1"
	case x%2 == 0, anyOf(x, []int{9, 3, 6}...):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	case c(x >= 9, "b") && c(x < 12, "c"), func() bool { tr += "d"; return x > 9 }():
		tr += "3"
		if x%3 == 2 {
			break sw
		}
		fallthrough
	default:
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0470() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0470(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0470(x int) (r string) {
	switch {
	case x < 7:
		tr += "0"
		if x == 3 {
			return "r0"
		}
		fallthrough
	case c(x < 1, "a"):
		tr += "1"
		if x == 0 {
			return "r1"
		}
		return "1"
	default:
		tr += "2"
		fallthrough
	case anyOf(x, []int{5}...), c(x < 9, "b"):
		tr += "3"
		return "3"
	case x > 9, anyOf(x, []int{5}...):
		tr += "4"
		tr += "+"
		fallthrough
	case x < 1:
		tr += "5"
		if x == 9 {
			return "r5"
		}
		tr += "+"
		return "5"
	}
}

func u0471() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0471(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0471(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z >= 1, "a") && c(z < 4, "b"), func() bool { tr += "c"; return z > 9 }():
			tr += "0"
			if x%3 == 2 {
				continue loop
			}
			tr += "+"
		case dv(z, 5) > 1:
			tr += "1"
			tr += "+"
		case c(z < 2, "d"), func() bool { tr += "e"; return z > 9 }():
			tr += "2"
			if x%3 == 0 {
				break
			}
		default:
			tr += "3"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
		case z < 0:
			tr += "4"
			switch {
			default:
				tr += "A"
			case anyOf(z, []int{7, 6}...):
				tr += "B"
				fallthrough
			case z < 2:
				tr += "C"
			case c(z < 9, "f"), z > 5:
				tr += "D"
			case z < 4, c(z < 5, "g"):
				tr += "E"
				if x%3 == 0 {
					break
				}
				fallthrough
			case func() bool { tr += "h"; return z > 7 }():
				tr += "F"
				tr += "+"
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0472() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0472(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0472(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch {
		case c(z < 10, "a"):
			tr += "0"
			if x == 3 {
				return "r0"
			}
		case z > 6:
			tr += "1"
			tr += "+"
			fallthrough
		case c(z < 8, "b"), z < 1:
			tr += "2"
		case c(z < 9, "c"):
			tr += "3"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0473() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0473(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0473(x int) (r string) {
	switch y0 := x + 1; {
	case c(y0 < 5, "a"):
		tr += "0"
		fallthrough
	case c(y0 >= 3, "b") && c(y0 < 6, "c"):
		tr += "1"
		tr += "+"
		return "1"
	default:
		tr += "2"
		return "2"
	}
}

func u0474() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0474(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0474(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k5:
		tr += "0"
		if x == 9 {
			panic("p")
		}
		switch sv(x) {
		case "m":
			tr += "A"
			if x == 6 {
				panic("p")
			}
			fallthrough
		case ls("d", "a"):
			tr += "B"
			fallthrough
		case "f":
			tr += "C"
			if x == 7 {
				panic("p")
			}
			fallthrough
		case "l", "c":
			tr += "D"
			tr += "+"
		}
		tr += "+"
		fallthrough
	case k1:
		tr += "1"
		fallthrough
	case lv(4, "b"):
		tr += "2"
		switch y1 := x % 7; y1 {
		case 12:
			tr += "A"
			fallthrough
		case 1:
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	default:
		tr += "3"
		if x == 3 {
			return "r3"
		}
		tr += "+"
		return "3"
	case lv(8, "c"):
		tr += "4"
		if x == 6 {
			panic("p")
		}
		tr += "+"
		return "4"
	}
}

func u0475() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0475(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0475(x int) (r string) {
	switch {
	case x < 4:
		tr += "0"
	case x < 9:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case x%2 == 1:
		tr += "2"
		if x%3 == 2 {
			break
		}
		switch {
		case x > 8:
			tr += "A"
			if x%3 == 1 {
				break
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			fallthrough
		case x < 0, x < 6:
			tr += "C"
			tr += "+"
		}
	default:
		tr += "3"
	}
	tr += "."
	return "v"
}

func u0476() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0476(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0476(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "e":
			tr += "0"
		case "i", "n":
			tr += "1"
			if x%4 == 2 {
				goto done
			}
			switch {
			case c(z < 10, "a"):
				tr += "A"
				tr += "+"
			case func() bool { tr += "b"; return z > 7 }():
				tr += "B"
				if x%3 == 0 {
					continue loop
				}
				tr += "+"
				fallthrough
			case z < 5, z < 4:
				tr += "C"
				tr += "+"
			case c(z < 8, "c"):
				tr += "D"
			case dv(z, 8) > 1:
				tr += "E"
				fallthrough
			case z > 8:
				tr += "F"
				for j := 0; j < 3; j++ {
					if j == 1 {
						continue
					}
					if j == 2 {
						break
					}
					tr += "j"
				}
			}
			tr += "+"
			fallthrough
		case "j", "g":
			tr += "2"
		default:
			tr += "3"
			if x%4 == 1 {
				goto done
			}
		case "b":
			tr += "4"
			switch pv(z) {
			case false, "t":
				tr += "A"
				fallthrough
			case 0:
				tr += "B"
				if x == 9 {
					return "rB"
				}
				tr += "+"
				fallthrough
			case av(true, "d"):
				tr += "C"
				fallthrough
			case 1:
				tr += "D"
				tr += "+"
			}
			tr += "+"
		case "f", "m":
			tr += "5"
		}
		tr += ","
	}
	tr += "."
done:
	tr += "#"
	return "v"
}

func u0477() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0477(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0477(x int) (r string) {
sw:
	switch x {
	case lv(0, "a"):
		tr += "0"
	default:
		tr += "1"
		if x%3 == 2 {
			break sw
		}
		tr += "+"
	case k5:
		tr += "2"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0478() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0478(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0478(x int) (r string) {
	switch tv(x) {
	case 12, 9:
		tr += "0"
		if x%3 == 2 {
			break
		}
	default:
		tr += "1"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case k1:
		tr += "2"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0479() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0479(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0479(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		if x%3 == 0 {
			break
		}
		fallthrough
	case c(x < 8, "a"), x%2 == 0:
		tr += "1"
		if x%3 == 1 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0480() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0480(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0480(x int) (r string) {
	defer rec(&r)
	switch {
	default:
		tr += "0"
		tr += "+"
	case anyOf(x, []int{0, 2, 4}...):
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0481() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0481(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0481(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case dv(y0, 4) > 1:
			tr += "0"
			fallthrough
		default:
			tr += "1"
			tr += "+"
		case func() bool { tr += "a"; return y0 > 0 }():
			tr += "2"
			if x%3 == 2 {
				break
			}
			switch sv(z) {
			case "c", "h":
				tr += "A"
				fallthrough
			case "b":
				tr += "B"
				if x == 2 {
					return "rB"
				}
				tr += "+"
				fallthrough
			case "f":
				tr += "C"
				if x%3 == 0 {
					continue loop
				}
			case "g":
				tr += "D"
				fallthrough
			case "a", "k":
				tr += "E"
			case "e":
				tr += "F"
				tr += "+"
			}
			tr += "+"
		case dv(y0, 5) > 2, anyOf(y0, []int{0, 7}...):
			tr += "3"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0482() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0482(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0482(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch sv(z) {
		case "e":
			tr += "0"
			tr += "+"
		case "b":
			tr += "1"
			if x%3 == 0 {
				continue
			}
			tr += "+"
			fallthrough
		case "c", "n":
			tr += "2"
		default:
			tr += "3"
			if x%3 == 0 {
				break sw
			}
			tr += "+"
		case "l":
			tr += "4"
			if x%3 == 0 {
				continue
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0483() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0483(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0483(x int) (r string) {
	switch pv(x) {
	case int32(1), uint8(1):
		tr += "0"
		tr += "+"
		fallthrough
	case nil, 1:
		tr += "1"
	}
	tr += "."
	return "v"
}

func u0484() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0484(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0484(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
		switch y0 := z + 1; {
		case c(y0 < 1, "a"):
			tr += "0"
			if x%3 == 1 {
				continue
			}
		default:
			tr += "1"
			if x == 2 {
				return "r1"
			}
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0485() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0485(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0485(x int) (r string) {
	defer rec(&r)
	switch pv(x) {
	case false:
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 6 {
			panic("p")
		}
		fallthrough
	case 0:
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	case uint8(1), 2.5:
		tr += "3"
		fallthrough
	case "s", int64(1):
		tr += "4"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0486() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0486(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0486(x int) (r string) {
	switch y0 := x % 7; y0 {
	case 4:
		tr += "0"
		tr += "+"
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case lv(1, "a"):
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
	case lv(6, "b"):
		tr += "3"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
	case lv(4, "c"), lv(8, "d"):
		tr += "4"
		if x%3 == 0 {
			break
		}
		switch pv(x) {
		default:
			tr += "A"
			tr += "+"
		case int64(1):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case uint8(1), "t":
			tr += "C"
			tr += "+"
		}
	}
	tr += "."
	return "v"
}

func u0487() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0487(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0487(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 < 9, "a"):
		tr += "0"
		fallthrough
	case anyOf(y0, []int{7, 4, 7}...):
		tr += "1"
		if x%3 == 2 {
			break
		}
	case y0 < 6:
		tr += "2"
		tr += "+"
	case y0%2 == 1:
		tr += "3"
		if x%3 == 0 {
			break
		}
	}
	tr += "."
	return "v"
}

func u0488() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0488(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0488(x int) (r string) {
	defer rec(&r)
	switch y0 := x % 7; y0 {
	case k4:
		tr += "0"
		if x == 3 {
			return "r0"
		}
		tr += "+"
		fallthrough
	case lv(7, "a"):
		tr += "1"
		tr += "+"
		fallthrough
	case 7:
		tr += "2"
	}
	tr += "."
	return "v"
}

func u0489() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0489(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0489(x int) (r string) {
	defer rec(&r)
	switch {
	case dv(x, 5) > 1:
		tr += "0"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x == 1 {
			panic("p")
		}
		switch {
		case dv(x, 8) > 3, x < 2:
			tr += "A"
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case c(x < 3, "a"):
			tr += "C"
		}
		return "1"
	}
}

func u0490() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0490(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0490(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch tv(z) {
		default:
			tr += "0"
			if x%3 == 2 {
				break sw
			}
			tr += "+"
			fallthrough
		case k3, 6:
			tr += "1"
			tr += "+"
			fallthrough
		case lv(6, "a"):
			tr += "2"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0491() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0491(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0491(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "n", "i":
		tr += "0"
		switch {
		case x < 2:
			tr += "A"
			tr += "+"
			fallthrough
		case func() bool { tr += "a"; return x > 2 }():
			tr += "B"
			fallthrough
		default:
			tr += "C"
			if x == 0 {
				return "rC"
			}
			fallthrough
		case x < 1:
			tr += "D"
			tr += "+"
			fallthrough
		case dv(x, 3) > 2:
			tr += "E"
			if x%3 == 0 {
				break
			}
		}
	case "l":
		tr += "1"
	case "d":
		tr += "2"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch pv(x) {
		case 2.5:
			tr += "A"
			if x == 4 {
				return "rA"
			}
		default:
			tr += "B"
			tr += "+"
		case av(int64(1), "b"):
			tr += "C"
			tr += "+"
		case int64(1):
			tr += "D"
			tr += "+"
		case av(nil, "c"):
			tr += "E"
			if x == 1 {
				panic("p")
			}
			tr += "+"
		}
		tr += "+"
		fallthrough
	case "j":
		tr += "3"
		switch {
		case x%2 == 1:
			tr += "A"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case x < 4:
			tr += "B"
		}
	case "f", "c":
		tr += "4"
		switch pv(x) {
		case av(1, "d"):
			tr += "A"
			fallthrough
		case av(1, "e"):
			tr += "B"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
		case av(2.5, "f"):
			tr += "C"
			tr += "+"
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0492() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0492(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0492(x int) (r string) {
	for i := 0; i < 3; i++ {
		z := x + i
	sw:
		switch pv(z) {
		case 2:
			tr += "0"
			tr += "+"
		case "s", av(nil, "a"):
			tr += "1"
			if x%3 == 0 {
				break
			}
			switch tv(z) {
			default:
				tr += "A"
			case 5, 11:
				tr += "B"
				fallthrough
			case 7:
				tr += "C"
				if x%3 == 2 {
					break sw
				}
			}
		case true:
			tr += "2"
			tr += "+"
		case av(2, "b"):
			tr += "3"
			tr += "+"
		case av("s", "c"):
			tr += "4"
			if x%3 == 0 {
				continue
			}
			tr += "+"
			fallthrough
		case int32(1):
			tr += "5"
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func u0493() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0493(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0493(x int) (r string) {
	defer rec(&r)
	switch sv(x) {
	case "n":
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		if x%3 == 0 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0494() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0494(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0494(x int) (r string) {
	defer rec(&r)
	switch {
	case c(x < 10, "a"):
		tr += "0"
		if x == 1 {
			return "r0"
		}
		switch y1 := x % 7; y1 {
		case lv(4, "b"):
			tr += "A"
			tr += "+"
			fallthrough
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case lv(6, "c"), lv(3, "d"):
			tr += "C"
			if x == 6 {
				return "rC"
			}
		}
	case x < 6, anyOf(x, []int{8, 2}...):
		tr += "1"
		switch sv(x) {
		case "g":
			tr += "A"
			if x == 1 {
				return "rA"
			}
			tr += "+"
			fallthrough
		default:
			tr += "B"
			tr += "+"
			fallthrough
		case "l", "e":
			tr += "C"
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue
				}
				if j == 2 {
					break
				}
				tr += "j"
			}
			tr += "+"
			fallthrough
		case "d", "c":
			tr += "D"
			if x == 8 {
				panic("p")
			}
			fallthrough
		case "h":
			tr += "E"
		}
		tr += "+"
	case func() bool { tr += "e"; return x > 3 }():
		tr += "2"
	default:
		tr += "3"
		if x%3 == 0 {
			break
		}
		switch tv(x) {
		case 11:
			tr += "A"
			tr += "+"
			fallthrough
		case 4, 5:
			tr += "B"
			if x%3 == 0 {
				break
			}
			tr += "+"
		case 1:
			tr += "C"
			tr += "+"
		case 0, 12:
			tr += "D"
			if x%3 == 2 {
				break
			}
		}
	}
	tr += "."
	return "v"
}

func u0495() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0495(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0495(x int) (r string) {
	switch sv(x) {
	case "i":
		tr += "0"
		return "0"
	default:
		tr += "1"
		return "1"
	}
}

func u0496() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0496(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0496(x int) (r string) {
sw:
	switch x {
	case 10, lv(5, "a"):
		tr += "0"
		tr += "+"
	case k0:
		tr += "1"
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue
			}
			if j == 2 {
				break
			}
			tr += "j"
		}
		switch x {
		default:
			tr += "A"
			if x == 0 {
				return "rA"
			}
			tr += "+"
		case 13:
			tr += "B"
			if x%3 == 0 {
				break sw
			}
			fallthrough
		case 12:
			tr += "C"
			if x%3 == 0 {
				break
			}
		case 2:
			tr += "D"
		case 11:
			tr += "E"
			if x%3 == 1 {
				break sw
			}
			tr += "+"
		}
		fallthrough
	case lv(0, "b"):
		tr += "2"
		tr += "+"
		fallthrough
	case k1:
		tr += "3"
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0497() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0497(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0497(x int) (r string) {
	defer rec(&r)
	switch y0 := x + 1; {
	case c(y0 < 6, "a"), c(y0 < 10, "b"):
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		tr += "+"
		return "1"
	}
}

func u0498() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0498(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0498(x int) (r string) {
	switch sv(x) {
	case ls("d", "a"):
		tr += "0"
		tr += "+"
		fallthrough
	default:
		tr += "1"
		tr += "+"
		fallthrough
	case "e":
		tr += "2"
		if x%3 == 2 {
			break
		}
		tr += "+"
	}
	tr += "."
	return "v"
}

func u0499() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0499(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0499(x int) (r string) {
	switch {
	case c(x >= 6, "a") && c(x < 9, "b"), x < 0:
		tr += "0"
	case anyOf(x, []int{0}...):
		tr += "1"
	case c(x < 3, "c"):
		tr += "2"
		tr += "+"
	case x < 1, x > 1:
		tr += "3"
		if x == 3 {
			return "r3"
		}
		switch {
		case c(x >= 3, "d") && c(x < 6, "e"):
			tr += "A"
			tr += "+"
			fallthrough
		case c(x < 9, "f"), x < 3:
			tr += "B"
			fallthrough
		case c(x < 3, "g"), x < 5:
			tr += "C"
			tr += "+"
			fallthrough
		default:
			tr += "D"
			if x%3 == 2 {
				break
			}
			tr += "+"
		}
	case c(x >= 2, "h") && c(x < 5, "i"):
		tr += "4"
	}
	tr += "."
	return "v"
}

func u0500() string {
	out := ""
	for x := 0; x < 10; x++ {
		tr = ""
		r := h0500(x)
		out += tr + "=" + r + ";"
	}
	return out
}

func h0500(x int) (r string) {
	defer rec(&r)
loop:
	for i := 0; i < 3; i++ {
		z := x + i
		switch sv(z) {
		case "m":
			tr += "0"
			if x == 6 {
				panic("p")
			}
			tr += "+"
		case ls("c", "a"):
			tr += "1"
			if x == 5 {
				panic("p")
			}
			switch sv(z) {
			case ls("a", "b"):
				tr += "A"
				tr += "+"
			case "g":
				tr += "B"
				tr += "+"
				fallthrough
			case "l", ls("e", "c"):
				tr += "C"
				if x%3 == 2 {
					continue loop
				}
				tr += "+"
				fallthrough
			case ls("d", "d"):
				tr += "D"
				tr += "+"
			case "c":
				tr += "E"
				if x%3 == 0 {
					break
				}
				tr += "+"
			case ls("a", "e"):
				tr += "F"
			}
		case "k":
			tr += "2"
			if i == 1 {
				break loop
			}
			switch y1 := z + 1; {
			case c(y1 < 0, "f"):
				tr += "A"
				tr += "+"
			case c(y1 < 10, "g"), anyOf(y1, []int{5, 8}...):
				tr += "B"
				fallthrough
			case y1 < 8:
				tr += "C"
				tr += "+"
			default:
				tr += "D"
				if x%3 == 0 {
					continue
				}
			case y1 < 7:
				tr += "E"
			}
		case ls("c", "h"):
			tr += "3"
		case ls("b", "i"):
			tr += "4"
			if x%3 == 2 {
				continue
			}
			switch tv(z) {
			case 1:
				tr += "A"
				tr += "+"
			case 3:
				tr += "B"
				if x == 7 {
					panic("p")
				}
			default:
				tr += "C"
				tr += "+"
			case 11:
				tr += "D"
				tr += "+"
			}
		case ls("a", "j"):
			tr += "5"
			if x%3 == 1 {
				break
			}
			tr += "+"
		}
		tr += ","
	}
	tr += "."
	return "v"
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(25, u0025)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
	show(44, u0044)
	show(45, u0045)
	show(46, u0046)
	show(47, u0047)
	show(48, u0048)
	show(49, u0049)
	show(50, u0050)
	show(51, u0051)
	show(52, u0052)
	show(53, u0053)
	show(54, u0054)
	show(55, u0055)
	show(56, u0056)
	show(57, u0057)
	show(58, u0058)
	show(59, u0059)
	show(60, u0060)
	show(61, u0061)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(67, u0067)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(74, u0074)
	show(75, u0075)
	show(76, u0076)
	show(77, u0077)
	show(78, u0078)
	show(79, u0079)
	show(80, u0080)
	show(81, u0081)
	show(82, u0082)
	show(83, u0083)
	show(84, u0084)
	show(85, u0085)
	show(86, u0086)
	show(87, u0087)
	show(88, u0088)
	show(89, u0089)
	show(90, u0090)
	show(91, u0091)
	show(92, u0092)
	show(93, u0093)
	show(94, u0094)
	show(95, u0095)
	show(96, u0096)
	show(97, u0097)
	show(98, u0098)
	show(99, u0099)
	show(100, u0100)
	show(101, u0101)
	show(102, u0102)
	show(103, u0103)
	show(104, u0104)
	show(105, u0105)
	show(106, u0106)
	show(107, u0107)
	show(108, u0108)
	show(109, u0109)
	show(110, u0110)
	show(111, u0111)
	show(112, u0112)
	show(113, u0113)
	show(114, u0114)
	show(115, u0115)
	show(116, u0116)
	show(117, u0117)
	show(118, u0118)
	show(119, u0119)
	show(120, u0120)
	show(121, u0121)
	show(122, u0122)
	show(123, u0123)
	show(124, u0124)
	show(125, u0125)
	show(126, u0126)
	show(127, u0127)
	show(128, u0128)
	show(129, u0129)
	show(130, u0130)
	show(131, u0131)
	show(132, u0132)
	show(133, u0133)
	show(134, u0134)
	show(135, u0135)
	show(136, u0136)
	show(137, u0137)
	show(138, u0138)
	show(139, u0139)
	show(140, u0140)
	show(141, u0141)
	show(142, u0142)
	show(143, u0143)
	show(144, u0144)
	show(145, u0145)
	show(146, u0146)
	show(147, u0147)
	show(148, u0148)
	show(149, u0149)
	show(150, u0150)
	show(151, u0151)
	show(152, u0152)
	show(153, u0153)
	show(154, u0154)
	show(155, u0155)
	show(156, u0156)
	show(157, u0157)
	show(158, u0158)
	show(159, u0159)
	show(160, u0160)
	show(161, u0161)
	show(162, u0162)
	show(163, u0163)
	show(164, u0164)
	show(165, u0165)
	show(166, u0166)
	show(167, u0167)
	show(168, u0168)
	show(169, u0169)
	show(170, u0170)
	show(171, u0171)
	show(172, u0172)
	show(173, u0173)
	show(174, u0174)
	show(175, u0175)
	show(176, u0176)
	show(177, u0177)
	show(178, u0178)
	show(179, u0179)
	show(180, u0180)
	show(181, u0181)
	show(182, u0182)
	show(183, u0183)
	show(184, u0184)
	show(185, u0185)
	show(186, u0186)
	show(187, u0187)
	show(188, u0188)
	show(189, u0189)
	show(190, u0190)
	show(191, u0191)
	show(192, u0192)
	show(193, u0193)
	show(194, u0194)
	show(195, u0195)
	show(196, u0196)
	show(197, u0197)
	show(198, u0198)
	show(199, u0199)
	show(200, u0200)
	show(201, u0201)
	show(202, u0202)
	show(203, u0203)
	show(204, u0204)
	show(205, u0205)
	show(206, u0206)
	show(207, u0207)
	show(208, u0208)
	show(209, u0209)
	show(210, u0210)
	show(211, u0211)
	show(212, u0212)
	show(213, u0213)
	show(214, u0214)
	show(215, u0215)
	show(216, u0216)
	show(217, u0217)
	show(218, u0218)
	show(219, u0219)
	show(220, u0220)
	show(221, u0221)
	show(222, u0222)
	show(223, u0223)
	show(224, u0224)
	show(225, u0225)
	show(226, u0226)
	show(227, u0227)
	show(228, u0228)
	show(229, u0229)
	show(230, u0230)
	show(231, u0231)
	show(232, u0232)
	show(233, u0233)
	show(234, u0234)
	show(235, u0235)
	show(236, u0236)
	show(237, u0237)
	show(238, u0238)
	show(239, u0239)
	show(240, u0240)
	show(241, u0241)
	show(242, u0242)
	show(243, u0243)
	show(244, u0244)
	show(245, u0245)
	show(246, u0246)
	show(247, u0247)
	show(248, u0248)
	show(249, u0249)
	show(250, u0250)
	show(251, u0251)
	show(252, u0252)
	show(253, u0253)
	show(254, u0254)
	show(255, u0255)
	show(256, u0256)
	show(257, u0257)
	show(258, u0258)
	show(259, u0259)
	show(260, u0260)
	show(261, u0261)
	show(262, u0262)
	show(263, u0263)
	show(264, u0264)
	show(265, u0265)
	show(266, u0266)
	show(267, u0267)
	show(268, u0268)
	show(269, u0269)
	show(270, u0270)
	show(271, u0271)
	show(272, u0272)
	show(273, u0273)
	show(274, u0274)
	show(275, u0275)
	show(276, u0276)
	show(277, u0277)
	show(278, u0278)
	show(279, u0279)
	show(280, u0280)
	show(281, u0281)
	show(282, u0282)
	show(283, u0283)
	show(284, u0284)
	show(285, u0285)
	show(286, u0286)
	show(287, u0287)
	show(288, u0288)
	show(289, u0289)
	show(290, u0290)
	show(291, u0291)
	show(292, u0292)
	show(293, u0293)
	show(294, u0294)
	show(295, u0295)
	show(296, u0296)
	show(297, u0297)
	show(298, u0298)
	show(299, u0299)
	show(300, u0300)
	show(301, u0301)
	show(302, u0302)
	show(303, u0303)
	show(304, u0304)
	show(305, u0305)
	show(306, u0306)
	show(307, u0307)
	show(308, u0308)
	show(309, u0309)
	show(310, u0310)
	show(311, u0311)
	show(312, u0312)
	show(313, u0313)
	show(314, u0314)
	show(315, u0315)
	show(316, u0316)
	show(317, u0317)
	show(318, u0318)
	show(319, u0319)
	show(320, u0320)
	show(321, u0321)
	show(322, u0322)
	show(323, u0323)
	show(324, u0324)
	show(325, u0325)
	show(326, u0326)
	show(327, u0327)
	show(328, u0328)
	show(329, u0329)
	show(330, u0330)
	show(331, u0331)
	show(332, u0332)
	show(333, u0333)
	show(334, u0334)
	show(335, u0335)
	show(336, u0336)
	show(337, u0337)
	show(338, u0338)
	show(339, u0339)
	show(340, u0340)
	show(341, u0341)
	show(342, u0342)
	show(343, u0343)
	show(344, u0344)
	show(345, u0345)
	show(346, u0346)
	show(347, u0347)
	show(348, u0348)
	show(349, u0349)
	show(350, u0350)
	show(351, u0351)
	show(352, u0352)
	show(353, u0353)
	show(354, u0354)
	show(355, u0355)
	show(356, u0356)
	show(357, u0357)
	show(358, u0358)
	show(359, u0359)
	show(360, u0360)
	show(361, u0361)
	show(362, u0362)
	show(363, u0363)
	show(364, u0364)
	show(365, u0365)
	show(366, u0366)
	show(367, u0367)
	show(368, u0368)
	show(369, u0369)
	show(370, u0370)
	show(371, u0371)
	show(372, u0372)
	show(373, u0373)
	show(374, u0374)
	show(375, u0375)
	show(376, u0376)
	show(377, u0377)
	show(378, u0378)
	show(379, u0379)
	show(380, u0380)
	show(381, u0381)
	show(382, u0382)
	show(383, u0383)
	show(384, u0384)
	show(385, u0385)
	show(386, u0386)
	show(387, u0387)
	show(388, u0388)
	show(389, u0389)
	show(390, u0390)
	show(391, u0391)
	show(392, u0392)
	show(393, u0393)
	show(394, u0394)
	show(395, u0395)
	show(396, u0396)
	show(397, u0397)
	show(398, u0398)
	show(399, u0399)
	show(400, u0400)
	show(401, u0401)
	show(402, u0402)
	show(403, u0403)
	show(404, u0404)
	show(405, u0405)
	show(406, u0406)
	show(407, u0407)
	show(408, u0408)
	show(409, u0409)
	show(410, u0410)
	show(411, u0411)
	show(412, u0412)
	show(413, u0413)
	show(414, u0414)
	show(415, u0415)
	show(416, u0416)
	show(417, u0417)
	show(418, u0418)
	show(419, u0419)
	show(420, u0420)
	show(421, u0421)
	show(422, u0422)
	show(423, u0423)
	show(424, u0424)
	show(425, u0425)
	show(426, u0426)
	show(427, u0427)
	show(428, u0428)
	show(429, u0429)
	show(430, u0430)
	show(431, u0431)
	show(432, u0432)
	show(433, u0433)
	show(434, u0434)
	show(435, u0435)
	show(436, u0436)
	show(437, u0437)
	show(438, u0438)
	show(439, u0439)
	show(440, u0440)
	show(441, u0441)
	show(442, u0442)
	show(443, u0443)
	show(444, u0444)
	show(445, u0445)
	show(446, u0446)
	show(447, u0447)
	show(448, u0448)
	show(449, u0449)
	show(450, u0450)
	show(451, u0451)
	show(452, u0452)
	show(453, u0453)
	show(454, u0454)
	show(455, u0455)
	show(456, u0456)
	show(457, u0457)
	show(458, u0458)
	show(459, u0459)
	show(460, u0460)
	show(461, u0461)
	show(462, u0462)
	show(463, u0463)
	show(464, u0464)
	show(465, u0465)
	show(466, u0466)
	show(467, u0467)
	show(468, u0468)
	show(469, u0469)
	show(470, u0470)
	show(471, u0471)
	show(472, u0472)
	show(473, u0473)
	show(474, u0474)
	show(475, u0475)
	show(476, u0476)
	show(477, u0477)
	show(478, u0478)
	show(479, u0479)
	show(480, u0480)
	show(481, u0481)
	show(482, u0482)
	show(483, u0483)
	show(484, u0484)
	show(485, u0485)
	show(486, u0486)
	show(487, u0487)
	show(488, u0488)
	show(489, u0489)
	show(490, u0490)
	show(491, u0491)
	show(492, u0492)
	show(493, u0493)
	show(494, u0494)
	show(495, u0495)
	show(496, u0496)
	show(497, u0497)
	show(498, u0498)
	show(499, u0499)
	show(500, u0500)
}
