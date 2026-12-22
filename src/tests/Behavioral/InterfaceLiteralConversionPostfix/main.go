// InterfaceLiteralConversionPostfix guards a conversion to an interface TYPE LITERAL, `interface{}(x)` or
// `interface{ M() }(x)`, used as the operand of a postfix: a type assertion or a method selector. The
// conversion renders as a cast, and a postfix binds tighter than a cast in C#, so an unwrapped
// `(any)(m)._<T>(ᐧ)` asserted m and cast the RESULT (grpc's *.pb.validate.go, atlas class #1). A send on a
// channel-literal conversion is the same precedence trap.
package main

import (
	"errors"
	"fmt"
)

type X struct{ n int }

func (x X) Validate() error {
	if x.n < 0 {
		return fmt.Errorf("negative %d", x.n)
	}
	return nil
}

func (x X) String() string { return fmt.Sprintf("X(%d)", x.n) }

type Y struct{}

type validator interface{ Validate() error }

// The grpc validate spelling: an if-else chain of comma-ok asserts on an empty-literal conversion.
func checkChain(m any, alt any) error {
	if v, ok := interface{}(m).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return err
		}
	} else if v, ok := interface{}(alt).(interface{ Validate() error }); ok {
		return v.Validate()
	}
	return nil
}

// The same assert to a NAMED interface.
func checkNamed(m any) error {
	if v, ok := interface{}(m).(validator); ok {
		return v.Validate()
	}
	return errors.New("not a validator")
}

// A concrete operand.
func checkConcrete(x X) error {
	if v, ok := interface{}(x).(interface{ Validate() error }); ok {
		return v.Validate()
	}
	return nil
}

// The comma-ok result assigned rather than declared.
func assigned(m any) (string, bool) {
	var v X
	var ok bool
	v, ok = interface{}(m).(X)
	return v.String(), ok
}

// The single-value assert.
func single(m any) X {
	return interface{}(m).(X)
}

// A method selected on a non-empty literal conversion. The literal is one an assert above also names: a literal
// that ONLY a conversion names is not lifted at all, a separate defect.
func selected(x X) error {
	return interface{ Validate() error }(x).Validate()
}

// A method value of the same.
func methodValue(x X) func() error {
	return interface{ Validate() error }(x).Validate
}

// A constant operand, whose rendering starts with a digit: the cast must still be wrapped.
func constant() float64 {
	return interface{}(3.5).(float64)
}

// The comma-ok assert to the empty interface, and to a func type: the other two assert arms.
func toEmpty(m any) (any, bool) {
	v, ok := interface{}(m).(interface{})
	return v, ok
}

func toFunc(m any) int {
	if f, ok := interface{}(m).(func() int); ok {
		return f()
	}
	return -1
}

// A send on a channel-literal conversion: the send is a postfix of the rendered channel too.
func send() int {
	c := make(chan int, 1)
	(chan<- int)(c) <- 9
	return <-c
}

func main() {
	fmt.Println(checkChain(X{1}, nil), checkChain(X{-1}, nil), checkChain(Y{}, X{-2}), checkChain(Y{}, Y{}))
	fmt.Println(checkNamed(X{-3}), checkNamed(Y{}))
	fmt.Println(checkConcrete(X{-4}), checkConcrete(X{4}))
	fmt.Println(assigned(X{5}))
	fmt.Println(assigned(Y{}))
	fmt.Println(single(X{6}))
	fmt.Println(selected(X{-7}), selected(X{7}))
	fmt.Println(methodValue(X{-8})())
	fmt.Println(constant())
	fmt.Println(toEmpty(X{9}))
	fmt.Println(toEmpty(nil))
	fmt.Println(toFunc(func() int { return 10 }), toFunc(X{}))
	fmt.Println(send())
}
