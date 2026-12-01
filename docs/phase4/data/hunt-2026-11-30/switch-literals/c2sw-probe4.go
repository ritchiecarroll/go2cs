package main

import "fmt"

type Kind interface{ comparable }

func pick(v any) string {
	switch v {
	case 1, 2:
		return "small"
	case -1:
		return "minus one"
	case 1 << 10:
		return "kilo"
	case 0x10:
		return "sixteen"
	}
	return "other"
}

func pick2(v fmt.Stringer, w error) string {
	switch any(v) {
	case 7:
		return "seven"
	}
	return "other"
}

func main() {
	var v any = 3
	fmt.Println(v == 3, v != 3, 3 == v, v == 'a', v == 3.0, v == int64(3))
	m := map[any]string{3: "three", "k": "key"}
	fmt.Println(m[3], m[int64(3)] == "", len(m))
	fmt.Println(pick(1), pick(2), pick(-1), pick(1024), pick(16), pick(int8(1)), pick(uint(2)), pick(1.0))
	fmt.Println(pick2(nil, nil))
	var xs = []any{1, "a", 2.5}
	n := 0
	for _, x := range xs {
		switch x {
		case 1:
			n += 1
		case "a":
			n += 10
		case 2.5:
			n += 100
		}
	}
	fmt.Println(n)
}
