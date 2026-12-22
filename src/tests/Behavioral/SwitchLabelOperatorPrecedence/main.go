package main

import "fmt"

type flag bool

type mask uint8

const (
	yes flag = true
	no  flag = false
)

const (
	low  mask = 1
	high mask = 4
)

const on, off = true, false

// A case label is compared with the tag by ==, so a label that is itself a comparison or a logical
// expression has to stay one operand of that ==.

func constantLabel(v bool) string {
	switch v {
	case true && false:
		return "true && false"
	}

	return "no case"
}

func namedConstantLabel(v bool) string {
	switch v {
	case on && off:
		return "on && off"
	}

	return "no case"
}

func typedConstantLabel(v flag) string {
	switch v {
	case yes && no:
		return "yes && no"
	}

	return "no case"
}

func constantAmongVariables(v, m mask) string {
	switch v {
	case low | high:
		return "low | high"
	case m:
		return "m"
	case high &^ low:
		return "high &^ low"
	}

	return "no case"
}

func constantAmongBools(v flag, a flag) string {
	switch v {
	case yes && no:
		return "yes && no"
	case a:
		return "a"
	}

	return "no case"
}

func logicalLabels(v, a, b bool) string {
	switch v {
	case a && b:
		return "a && b"
	case a || b:
		return "a || b"
	}

	return "no case"
}

func orderLabels(v bool, x, y int) string {
	switch v {
	case x < y:
		return "x < y"
	case x >= y:
		return "x >= y"
	}

	return "no case"
}

func listOfLabels(v, a, b, c, d bool) string {
	switch v {
	case a && b, c || d:
		return "a && b, c || d"
	case !a:
		return "!a"
	}

	return "no case"
}

func parenthesizedLabel(v, a, b bool) string {
	switch v {
	case (a && b):
		return "(a && b)"
	case (a) || (b):
		return "(a) || (b)"
	}

	return "no case"
}

func definedBoolTag(v flag, a, b flag) string {
	switch v {
	case a && b:
		return "a && b"
	case a || b:
		return "a || b"
	}

	return "no case"
}

func bitLabels(v, m, n int) string {
	switch v {
	case m | n:
		return "m | n"
	case m & n:
		return "m & n"
	case m ^ n:
		return "m ^ n"
	case m &^ n:
		return "m &^ n"
	}

	return "no case"
}

func definedBitLabels(v, m, n mask) string {
	switch v {
	case m | n:
		return "m | n"
	case m & n:
		return "m & n"
	}

	return "no case"
}

func fallsThrough(v, a, b bool) string {
	result := ""

	switch v {
	case a && b:
		result += "[a && b]"
		fallthrough
	case a == b:
		result += "[a == b]"
	case a || b:
		result += "[a || b]"
	}

	if result == "" {
		return "no case"
	}

	return result
}

func interfaceTag(v any, a, b bool) string {
	switch v {
	case a && b:
		return "a && b"
	case a || b:
		return "a || b"
	}

	return "no case"
}

func main() {
	bools := []bool{false, true}

	for _, v := range bools {
		fmt.Println("constant", v, constantLabel(v), namedConstantLabel(v), typedConstantLabel(flag(v)))
		fmt.Println("constant among bools", v, constantAmongBools(flag(v), true), constantAmongBools(flag(v), false))
	}

	for _, v := range bools {
		for _, a := range bools {
			for _, b := range bools {
				fmt.Println("logical", v, a, b, logicalLabels(v, a, b))
				fmt.Println("parenthesized", v, a, b, parenthesizedLabel(v, a, b))
				fmt.Println("defined bool", v, a, b, definedBoolTag(flag(v), flag(a), flag(b)))
				fmt.Println("fallthrough", v, a, b, fallsThrough(v, a, b))
				fmt.Println("interface", v, a, b, interfaceTag(v, a, b))
				fmt.Println("list", v, a, b, listOfLabels(v, a, b, !a, !b))
			}
		}
	}

	for _, v := range bools {
		for _, pair := range [][2]int{{1, 1}, {1, 2}, {2, 1}} {
			fmt.Println("order", v, pair, orderLabels(v, pair[0], pair[1]))
		}
	}

	for _, v := range []int{0, 1, 2, 3, 4, 5, 6, 7} {
		fmt.Println("bit", v, bitLabels(v, 3, 5), bitLabels(v, 6, 1))
		fmt.Println("constant among variables", v, constantAmongVariables(mask(v), 2), constantAmongVariables(mask(v), 5))
		fmt.Println("defined bit", v, definedBitLabels(mask(v), 3, 5), definedBitLabels(mask(v), 6, 1))
	}
}
