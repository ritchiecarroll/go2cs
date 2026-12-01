package main

import "fmt"

func main() {
	// labeled continue from inner loop
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outer
			}
			fmt.Println("A", i, j)
		}
	}
	// labeled break from inner loop
outer2:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 2 {
				break outer2
			}
			fmt.Println("B", i, j)
		}
	}
	// break inside switch breaks only the switch
	for i := 0; i < 3; i++ {
		switch i {
		case 1:
			break
		default:
			fmt.Println("C", i)
		}
		fmt.Println("C-after", i)
	}
	// labeled break out of switch to loop
loop:
	for i := 0; i < 5; i++ {
		switch {
		case i == 2:
			break loop
		}
		fmt.Println("D", i)
	}
	// continue inside switch continues loop
	for i := 0; i < 4; i++ {
		switch i % 2 {
		case 0:
			continue
		}
		fmt.Println("E", i)
	}
	// labeled continue out of type switch
	vals := []any{1, "s", 2.5, nil, 3}
tl:
	for k, v := range vals {
		switch x := v.(type) {
		case string:
			continue tl
		case nil:
			break tl
		case int:
			fmt.Println("F int", k, x)
		default:
			fmt.Println("F other", k, x)
		}
	}
	// label on a block that is never a loop target, used by goto-free break of labeled switch
sw:
	switch n := 3; {
	case n > 2:
		for i := 0; i < 3; i++ {
			if i == 1 {
				break sw
			}
			fmt.Println("G", i)
		}
		fmt.Println("G unreachable")
	}
	fmt.Println("done")
}
