package main

import (
	"errors"
	"fmt"
)

// `defer recover()` counts as a call by the function that writes it: it stops a panic exactly when that function is the
// deferred one. It never stops a panic of that function's own.

func literal() {
	defer func() {
		defer recover()
	}()
	panic("literal")
}

func own() {
	defer recover()
	panic("own")
}

func replaced() {
	defer func() {
		defer recover()
		panic("second")
	}()
	panic("first")
}

func replacedThenRecovered() {
	defer func() {
		defer recover() // runs after the next one, when only "first" is left
		defer func() { fmt.Println("  inner:", recover()) }()
		panic("second")
	}()
	panic("first")
}

func twice() {
	defer func() {
		defer recover()
		defer recover()
		fmt.Println("  still running")
	}()
	panic("twice")
}

func recoveredBefore() {
	defer func() {
		defer recover()
		fmt.Println("  before:", recover())
	}()
	panic("recovered before")
}

func helper() { defer recover() }

func named() {
	defer helper()
	panic("named")
}

func calledByLiteral() {
	defer func() { helper() }()
	panic("called by a literal")
}

func nested() {
	defer func() {
		func() { defer recover() }()
	}()
	panic("nested")
}

func deeper() {
	defer func() {
		defer func() {
			defer recover()
		}()
	}()
	panic("deeper")
}

func value() {
	f := func() { defer recover() }
	defer f()
	panic("value")
}

func valueCalled() {
	f := func() { defer recover() }
	defer func() { f() }()
	panic("value called")
}

type closer struct{ n int }

func (c *closer) Close() error {
	defer recover()
	c.n++
	return errors.New("closed")
}

func (c *closer) CloseBoth(p bool) (err error) {
	defer recover()
	if recover() == nil && p {
		panic("in close")
	}
	return c.Close()
}

func method() {
	c := &closer{}
	defer c.Close()
	panic("method")
}

func methodArgs() {
	c := &closer{}
	defer c.CloseBoth(false)
	panic("method with recover")
}

func iface() {
	var c interface{ Close() error } = &closer{}
	defer c.Close()
	panic("interface")
}

func inLoop() {
	defer func() {
		for i := range 2 {
			defer recover()
			fmt.Println("  loop", i)
		}
	}()
	panic("loop")
}

func result() (n int) {
	defer func() {
		defer recover()
		n = 7
	}()
	panic("result")
}

func none() {
	defer func() { defer recover() }()
}

func runtimeError() {
	defer func() { defer recover() }()
	var s []int
	_ = s[len(s)]
}

func main() {
	for _, t := range []struct {
		name string
		f    func()
	}{
		{"literal", literal}, {"own", own}, {"replaced", replaced}, {"replacedThenRecovered", replacedThenRecovered},
		{"twice", twice}, {"recoveredBefore", recoveredBefore}, {"named", named}, {"calledByLiteral", calledByLiteral},
		{"nested", nested}, {"deeper", deeper}, {"value", value}, {"valueCalled", valueCalled}, {"method", method},
		{"methodArgs", methodArgs}, {"interface", iface}, {"inLoop", inLoop}, {"none", none},
		{"runtimeError", runtimeError}, {"result", func() { fmt.Println("  n:", result()) }},
	} {
		func() {
			defer func() { fmt.Println(t.name, "outer:", recover()) }()
			t.f()
		}()
	}
}
