package main

import "fmt"

// mode is how github.com/jackc/pgx/v5 reads sslmode: the fallthrough that ends "require" has a label.
func mode(name, root string) (skip, check bool) {
	switch name {
	case "disable":
		return false, false
	case "allow", "prefer":
		skip = true
	case "require":
		if root != "" {
			goto nextCase
		}
		skip = true
		break
	nextCase:
		fallthrough
	case "verify-ca":
		skip = true
		check = true
	case "verify-full":
	default:
		panic(name)
	}
	return
}

// The label and the fallthrough beside other ways out: a goto from a loop, two labels, a tagless switch and a default.
func twice(n int) (s string) {
	switch {
	case n < 2:
		for i := 0; ; i++ {
			if i == n {
				goto down
			}
			s += "-"
		}
	down:
		fallthrough
	case n > 90:
		s += "small or big "
	case n == 50:
		s += "fifty "
		if n > 60 {
			goto a
		}
		goto b
	a:
	b:
		fallthrough
	default:
		s += "default "
	}
	return s
}

func last(n int) string {
	switch n {
	default:
		goto out
	out:
		fallthrough
	case 1:
		return "one or none"
	case 2:
		return "two"
	}
}

func labeled() {
	for _, name := range []string{"disable", "allow", "require", "verify-ca", "verify-full"} {
		skip, check := mode(name, "")
		skipRoot, checkRoot := mode(name, "root.crt")
		fmt.Println(name, skip, check, skipRoot, checkRoot)
	}
	for _, n := range []int{0, 1, 2, 50, 95} {
		fmt.Printf("%d %q %q\n", n, twice(n), last(n))
	}
}
