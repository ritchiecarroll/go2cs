// A type switch whose default arm has no statements, after a case that returns. The
// default must still end in a break: a C# switch section cannot fall out of the switch.
// The arm used to inherit the earlier case's return and drop its break (CS8070), with a
// binding (spf13/viper's two config-type switches), without one, with only a comment, and
// in the middle of the clause list, where a missing break would fall into the next label.
package main

import "fmt"

func bound(x any) string {
	switch n := x.(type) {
	case int:
		return fmt.Sprint("int ", n)
	default:
	}
	return "none"
}

func unbound(x any) string {
	switch x.(type) {
	case int:
		return "int"
	default:
	}
	return "none"
}

func commented(x any) string {
	switch n := x.(type) {
	case int:
		return fmt.Sprint("int ", n)
	case string, []byte:
		return fmt.Sprint("text ", n)
	default:
		// nothing to do
	}
	return "none"
}

func middle(x any) string {
	switch n := x.(type) {
	case int:
		return fmt.Sprint("int ", n)
	default:
	case string:
		return fmt.Sprint("text ", n)
	}
	return "none"
}

func main() {
	fmt.Println(bound(1), bound(2.5))
	fmt.Println(unbound(1), unbound("a"))
	fmt.Println(commented(1), commented("a"), commented([]byte("b")), commented(2.5))
	fmt.Println(middle(1), middle("a"), middle(2.5))
}
