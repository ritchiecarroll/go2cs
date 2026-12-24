package main

import "fmt"

// A defined string or bool result: an arm that is an untyped constant, or an untyped bool, has not its C# type. Where every arm
// was one, the literal's result was a plain bool or string without a message, and beside a typed arm it had no type (CS8917).
type name string
type flag bool

func (n name) String() string { return "<" + string(n) + ">" }

type aliasFlag = flag

const (
	prefix = "p"
	on     = true
)

var (
	count    = 3
	someName = name("n")
	someFlag = flag(true)
)

func showDefined[T any](f func() T) {
	var held any = f()
	_, isName := held.(name)
	_, isFlag := held.(flag)
	fmt.Printf("%T %T %v %t %t\n", f, held, held, isName, isFlag)
}

func definedResults() {
	comparison := func() flag { return count > 2 }
	showDefined(comparison)
	constant := func() flag {
		if count > 5 {
			return on
		}
		return count > 2 && !on
	}
	showDefined(constant)
	negated := func() aliasFlag {
		if count > 5 {
			return !on
		}
		return someFlag
	}
	showDefined(negated)
	literal := func() flag {
		switch count {
		case 1:
			return false
		case 2:
			return someFlag
		}
		return true
	}
	showDefined(literal)
	joined := func() name {
		if count > 5 {
			return prefix + "x"
		}
		return "a" + "b"
	}
	showDefined(joined)
	named := func() name {
		for i := range count {
			if i == 5 {
				return prefix
			}
		}
		return someName
	}
	showDefined(named)
	single := func() name {
		if count > 2 {
			return "s"
		}
		return someName
	}
	showDefined(single)
	deferred := func() name {
		defer func() { count++ }()
		return "d" + "e"
	}
	if count > 2 {
		deferred = func() name {
			if count > 100 {
				return someName
			}
			return ("f")
		}
	}
	showDefined(deferred)
	// Typed arms alone, and a nested literal's own return: the type is not stated.
	typed := func() name {
		inner := func() string { return "i" }
		return name(inner())
	}
	showDefined(typed)
	fmt.Println(comparison(), constant(), negated(), literal(), joined(), named(), single(), deferred(), typed())
}
