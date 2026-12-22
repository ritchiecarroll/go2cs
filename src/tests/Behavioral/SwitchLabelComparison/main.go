package main

import "fmt"

const KB = 1 << 10

const name = "go"

// A case label that is a comparison is one operand of the == that compares it with the tag.

func comparisonLabels(v bool, x, y int) string {
	switch v {
	case x == y:
		return "x == y"
	case x != y:
		return "x != y"
	}

	return "no case"
}

func stringComparisonLabel(v bool, name string) string {
	switch v {
	case name == "go":
		return "name == go"
	case name != "go":
		return "name != go"
	}

	return "no case"
}

func callLabels(v bool, s []int) string {
	switch v {
	case len(s) > 1 && s[0] == s[1]:
		return "first two equal"
	case len(s) == 0 || s[0] < 0:
		return "empty or negative"
	}

	return "no case"
}

func constantComparisonLabels(v bool) string {
	switch v {
	case 1 == 1.0:
		return "1 == 1.0"
	case KB == 1:
		return "KB == 1"
	}

	return "no case"
}

func constantStringComparisonLabel(v bool) string {
	switch v {
	case name != "go":
		return "name != go"
	case name == "go":
		return "name == go"
	}

	return "no case"
}

func orderedConstantLabel(v bool) string {
	switch v {
	case KB < 1:
		return "KB < 1"
	case KB >= 1:
		return "KB >= 1"
	}

	return "no case"
}

func main() {
	for _, v := range []bool{false, true} {
		fmt.Println("constant comparison", v, constantComparisonLabels(v), constantStringComparisonLabel(v), orderedConstantLabel(v))

		for _, pair := range [][2]int{{1, 1}, {1, 2}, {2, 1}} {
			fmt.Println("comparison", v, pair, comparisonLabels(v, pair[0], pair[1]))
		}

		for _, name := range []string{"go", "c#"} {
			fmt.Println("string comparison", v, name, stringComparisonLabel(v, name))
		}

		for _, s := range [][]int{nil, {-1}, {3}, {4, 4}, {4, 5}} {
			fmt.Println("call", v, s, callLabels(v, s))
		}
	}
}
