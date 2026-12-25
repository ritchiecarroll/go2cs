package main

import "os"

type T struct{ a int }

type rt interface{ RuntimeError() }

type both interface {
	error
	RuntimeError()
}

var zero int
var five = 5

func catch(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

func yn(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func look(name string, r any) string {
	s := name + ":"
	e, isErr := r.(error)
	s += " error " + yn(isErr)
	if isErr {
		s += " [" + e.Error() + "]"
		f := e.Error
		var x interface{ Error() string } = e
		s += " method value " + yn(f() == e.Error()) + " narrower " + yn(x.Error() == e.Error())
	}
	_, isRT := r.(rt)
	_, isBoth := r.(both)
	_, isStr := r.(interface{ String() string })
	_, isOther := r.(interface{ Unwrap() error })
	s += " RuntimeError " + yn(isRT) + " both " + yn(isBoth) + " String " + yn(isStr) + " Unwrap " + yn(isOther)
	switch r.(type) {
	case nil:
		s += " switch nil"
	case both:
		s += " switch both"
	case error:
		s += " switch error"
	case string:
		s += " switch string"
	default:
		s += " switch other"
	}
	return s
}

func gather() (out []string, kept []any) {
	var m map[string]int
	var p *T
	var c chan int
	var a any = "text"
	var i any = T{1}
	arr := []int{1, 2, 3}
	forms := []struct {
		name string
		f    func()
	}{
		{"index out of range", func() { _ = arr[five] }},
		{"slice bounds", func() { _ = arr[1:five] }},
		{"slice bounds low over high", func() { _ = arr[five-2 : five-4] }},
		{"write to a nil map", func() { m["a"] = 1 }},
		{"divide by zero", func() { _ = five / zero }},
		{"nil pointer", func() { _ = p.a }},
		{"assertion to a concrete type", func() { _ = a.(int) }},
		{"assertion to an interface", func() { _ = i.(error) }},
		{"assertion of a nil interface", func() { var n any; _ = n.(int) }},
		{"panic(nil)", func() { panic(nil) }},
		{"close of a nil channel", func() { close(c) }},
		{"close of a closed channel", func() { d := make(chan int); close(d); close(d) }},
		{"send on a closed channel", func() { d := make(chan int, 1); close(d); d <- 1 }},
		{"make with a negative length", func() { _ = make([]int, five-9) }},
		{"array conversion of a short slice", func() { _ = [4]int(arr) }},
		{"a string, for comparison", func() { panic("plain") }},
		{"a user error value", func() { panic(T{2}) }},
	}
	for _, f := range forms {
		r := catch(f.f)
		out = append(out, look(f.name, r))
		kept = append(kept, r)
	}
	// the same question again, and from eight goroutines at once
	done := make(chan string, 8)
	for g := 0; g < 8; g++ {
		go func() { done <- look("index out of range, a goroutine", catch(func() { _ = arr[five] })) }()
	}
	first := <-done
	same := true
	for g := 1; g < 8; g++ {
		if <-done != first {
			same = false
		}
	}
	out = append(out, first, "eight goroutines agree: "+yn(same))
	return
}

func later(out []string, kept []any) {
	for _, s := range out {
		os.Stdout.WriteString(s + "\n")
	}
	os.Stdout.WriteString("---- the kept values, asked again after the output began\n")
	names := []string{"index", "slice", "slice2", "map", "divide", "nil", "assert", "assert2", "assert3", "nil panic", "close nil", "close closed", "send closed", "make", "array", "string", "user"}
	for i, r := range kept {
		os.Stdout.WriteString(look(names[i], r) + "\n")
	}
	out2, _ := gather()
	same := len(out2) == len(out)
	for i := range out2 {
		if same && out2[i] != out[i] {
			same = false
		}
	}
	os.Stdout.WriteString("gathered again, the same: " + yn(same) + "\n")
}

func main() {
	out, kept := gather()
	later(out, kept)
}
