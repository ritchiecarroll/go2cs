package main

import "fmt"

func main() {
	fmt.Print(1, 2, "a", 3, "b", "c", 4.5, true, '\n')
	fmt.Print("\n")
	fmt.Print("x", 1, 2, "y\n")
	fmt.Println("a", 1, "b", nil, []int{1}, 'c')
	fmt.Print(nil, nil, "\n")
	s := fmt.Sprint(1, 2)
	t := fmt.Sprint("1", "2")
	u := fmt.Sprintln("a", "b")
	fmt.Printf("%q %q %q\n", s, t, u)
	fmt.Print(struct{}{}, struct{}{}, "\n")
	fmt.Print(1.0, 2.0, "\n")
	fmt.Print(fmt.Sprint(), "|", fmt.Sprintln(), "|\n")
}
