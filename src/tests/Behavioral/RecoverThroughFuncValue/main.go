// Go's recover works only in the deferred function itself. Here the recover is in a function literal that reaches the
// deferred call through a func value: deferred itself it recovers, called by the deferred function it reads nil and the
// panic goes on.
//
// Each case runs 40 times in each of 4 rounds, and every answer is counted. Do not reduce that: a case that runs once
// runs only the code the JIT makes first. The JIT compiles a method again, optimized, after 30 calls and a pause of
// 100 ms without new methods, which the wait after each round gives it, and optimized code leaves no frame for a
// function whose last act is the call. A check of the caller alone was right in the first round and wrong in the last.
package main

import (
	"fmt"
	"time"
)

type hook func()

type holder struct {
	f func()
	h hook
}

type box[T any] struct{ v T }

// inner is what the case's recover read.
var inner any

var stored func()

func called() {
	f := func() { inner = recover() }
	defer func() { f() }()
	panic("called")
}

func deferred() {
	f := func() { inner = recover() }
	defer f()
	panic("deferred")
}

func twoLevels() {
	f := func() { inner = recover() }
	g := func() { f() }
	defer g()
	panic("two levels")
}

func fieldCalled() {
	s := holder{f: func() { inner = recover() }}
	defer func() { s.f() }()
	panic("field called")
}

func fieldDeferred() {
	s := holder{f: func() { inner = recover() }}
	defer s.f()
	panic("field deferred")
}

func definedCalled() {
	var f hook = func() { inner = recover() }
	defer func() { f() }()
	panic("defined type called")
}

func definedDeferred() {
	var f hook = func() { inner = recover() }
	defer f()
	panic("defined type deferred")
}

func definedFieldDeferred() {
	s := holder{h: func() { inner = recover() }}
	defer s.h()
	panic("defined type field deferred")
}

func convertedDeferred() {
	f := func() { inner = recover() }
	defer hook(f)()
	panic("converted deferred")
}

func resultCalled() {
	f := func() any { return recover() }
	defer func() { inner = f() }()
	panic("result called")
}

func resultDeferred() {
	f := func() any { inner = recover(); return inner }
	defer f()
	panic("result deferred")
}

func resultReturned() {
	f := func() any { return recover() }
	defer f()
	panic("result returned")
}

func argumentsCalled() {
	f := func(n int, s string) { inner = fmt.Sprint(n, s, recover()) }
	defer func() { f(1, "x") }()
	panic("arguments called")
}

func argumentsDeferred() {
	f := func(n int, s string) { inner = fmt.Sprint(n, s, recover()) }
	defer f(1, "x")
	panic("arguments deferred")
}

func genericCalled[T any](v T) {
	f := func() { inner = recover(); _ = v }
	defer func() { f() }()
	panic(fmt.Sprintf("generic called %v", v))
}

func genericDeferred[T any](v T) {
	f := func() { inner = recover(); _ = v }
	defer f()
	panic(fmt.Sprintf("generic deferred %v", v))
}

func (b box[T]) called() {
	f := func() { inner = recover(); _ = b.v }
	defer func() { f() }()
	panic("generic method called")
}

func pass(f func()) { f() }

func throughNamed() {
	f := func() { inner = recover() }
	defer func() { pass(f) }()
	panic("through a named function")
}

func storedCalled() {
	stored = func() { inner = recover() }
	defer func() { stored() }()
	panic("stored called")
}

func storedDeferred() {
	stored = func() { inner = recover() }
	defer stored()
	panic("stored deferred")
}

func deferRecoverCalled() {
	f := func() { defer recover() }
	defer func() { f() }()
	panic("defer recover called")
}

func deferRecoverDeferred() {
	f := func() { defer recover() }
	defer f()
	panic("defer recover deferred")
}

func nested() {
	f := func() { inner = recover() }
	defer f()
	defer func() {
		g := func() { recover() }
		defer g()
		panic("nested")
	}()
	panic("outer of nested")
}

func second() {
	f := func() { inner = recover() }
	defer f()
	defer func() { panic("second") }()
	panic("first")
}

// A named function or method that recovers, deferred through a func value. A method expression's value takes the
// receiver as its first parameter, and an element of a slice or a map is a func value too.
type target struct{ n int }

func (t *target) rec() { inner = fmt.Sprint(t.n, recover()) }

func (t target) val(tag string, more ...int) { inner = fmt.Sprint(t.n, tag, more, recover()) }

func (b *box[T]) rec() { inner = fmt.Sprint(b.v, recover()) }

func free(tag string) { inner = fmt.Sprint(tag, recover()) }

func gfree[T any](v T) { inner = fmt.Sprint(v, recover()) }

type recer interface{ rec() }

type embeds struct{ target }

type taker struct{ f func(*target) }

var packageExpression = (*target).rec

func methodExpression() {
	f := (*target).rec
	defer f(&target{1})
	panic("method expression")
}

func methodExpressionOfValue() {
	f := target.val
	defer f(target{2}, "v", 3, 4)
	panic("method expression of a value")
}

func methodExpressionByPointer() {
	f := (*target).val
	defer f(&target{3}, "p")
	panic("method expression by pointer")
}

func methodExpressionField() {
	t := taker{(*target).rec}
	defer t.f(&target{4})
	panic("method expression in a field")
}

func methodExpressionPackage() {
	defer packageExpression(&target{5})
	panic("method expression in a package variable")
}

func takes(f func(*target)) {
	defer f(&target{6})
	panic("method expression as a parameter")
}

func methodExpressionPromoted() {
	f := (*embeds).rec
	defer f(&embeds{target{7}})
	panic("promoted method expression")
}

func methodExpressionInterface() {
	f := recer.rec
	defer f(&target{8})
	panic("method expression of an interface")
}

func methodExpressionInterfaceDirect() {
	var r recer = &target{13}
	defer recer.rec(r)
	panic("method expression of an interface, deferred")
}

// The same method called through an interface: directly, as a method value, promoted from an embedded one, and of a type
// parameter.
type holdsInterface struct{ recer }

func interfaceMethod() {
	var r recer = &target{14}
	defer r.rec()
	panic("method of an interface")
}

func interfaceMethodValue() {
	var r recer = &target{15}
	f := r.rec
	defer f()
	panic("method value of an interface")
}

func embeddedInterfaceMethod() {
	h := holdsInterface{&target{16}}
	defer h.rec()
	panic("method of an embedded interface")
}

func typeParameterMethod[R recer](r R) {
	defer r.rec()
	panic("method of a type parameter")
}

func typeParameterMethodValue[R recer](r R) {
	f := r.rec
	defer f()
	panic("method value of a type parameter")
}

func methodExpressionGeneric() {
	f := (*box[string]).rec
	defer f(&box[string]{"g"})
	panic("method expression of a generic type")
}

func methodExpressionCalled() {
	f := (*target).rec
	defer func() { f(&target{9}) }()
	panic("method expression called")
}

func sliceElement() {
	fs := []func(string){nil, free}
	defer fs[len(fs)-1]("slice")
	panic("element of a slice")
}

func mapElement() {
	fs := map[string]func(*target){"rec": (*target).rec}
	defer fs["rec"](&target{10})
	panic("element of a map")
}

func genericElement() {
	fs := []func(int){gfree[int]}
	defer fs[0](11)
	panic("generic function in a slice")
}

func genericInstance() {
	defer gfree[string]("i")
	panic("instance of a generic function")
}

// A function that does not recover and calls one that does, deferred through a func value: the recover is not the deferred
// function's own, so it reads nil and the panic goes on.
func helper() { free("helper") }

func helperOf(tag string) { free(tag) }

func (t target) calls() { t.val("calls") }

func helperOfTwo[T any](v T, n int) { gfree(v) }

func helperDeferred() {
	f := helper
	defer f()
	panic("helper deferred")
}

func helperElement() {
	fs := []func(string){helperOf}
	defer fs[0]("element")
	panic("helper in a slice")
}

func helperExpression() {
	f := target.calls
	defer f(target{12})
	panic("method expression of a helper")
}

func helperGeneric() {
	f := helperOfTwo[string]
	defer f("generic", 2)
	panic("generic helper")
}

func helperLiteral() {
	f := func() { free("literal") }
	defer f()
	panic("literal that calls a recoverer")
}

func answer(f func()) (s string) {
	inner = nil
	defer func() { s = fmt.Sprintf("inner %v, outer %v", inner, recover()) }()
	f()
	return
}

func main() {
	cases := []struct {
		name string
		f    func()
	}{
		{"called", called}, {"deferred", deferred}, {"twoLevels", twoLevels},
		{"fieldCalled", fieldCalled}, {"fieldDeferred", fieldDeferred},
		{"definedCalled", definedCalled}, {"definedDeferred", definedDeferred},
		{"definedFieldDeferred", definedFieldDeferred}, {"convertedDeferred", convertedDeferred},
		{"resultCalled", resultCalled}, {"resultDeferred", resultDeferred}, {"resultReturned", resultReturned},
		{"argumentsCalled", argumentsCalled}, {"argumentsDeferred", argumentsDeferred},
		{"genericCalled int", func() { genericCalled(1) }}, {"genericCalled string", func() { genericCalled("s") }},
		{"genericCalled pointer", func() { genericCalled((*int)(nil)) }},
		{"genericDeferred int", func() { genericDeferred(1) }}, {"genericDeferred pointer", func() { genericDeferred((*int)(nil)) }},
		{"box int called", box[int]{1}.called}, {"box pointer called", box[*int]{}.called},
		{"throughNamed", throughNamed}, {"storedCalled", storedCalled}, {"storedDeferred", storedDeferred},
		{"deferRecoverCalled", deferRecoverCalled}, {"deferRecoverDeferred", deferRecoverDeferred},
		{"nested", nested}, {"second", second},
		{"methodExpression", methodExpression}, {"methodExpressionOfValue", methodExpressionOfValue},
		{"methodExpressionByPointer", methodExpressionByPointer}, {"methodExpressionField", methodExpressionField},
		{"methodExpressionPackage", methodExpressionPackage},
		{"methodExpressionParameter", func() { takes((*target).rec) }},
		{"methodExpressionPromoted", methodExpressionPromoted}, {"methodExpressionInterface", methodExpressionInterface},
		{"methodExpressionInterfaceDirect", methodExpressionInterfaceDirect},
		{"interfaceMethod", interfaceMethod}, {"interfaceMethodValue", interfaceMethodValue},
		{"embeddedInterfaceMethod", embeddedInterfaceMethod},
		{"typeParameterMethod", func() { typeParameterMethod(&target{17}) }},
		{"typeParameterMethodValue", func() { typeParameterMethodValue(recer(&target{18})) }},
		{"methodExpressionGeneric", methodExpressionGeneric}, {"methodExpressionCalled", methodExpressionCalled},
		{"sliceElement", sliceElement}, {"mapElement", mapElement},
		{"genericElement", genericElement}, {"genericInstance", genericInstance},
		{"helperDeferred", helperDeferred}, {"helperElement", helperElement}, {"helperExpression", helperExpression},
		{"helperGeneric", helperGeneric}, {"helperLiteral", helperLiteral},
	}
	const rounds, each = 4, 40
	answers := make([]map[string]int, len(cases))
	for i := range answers {
		answers[i] = map[string]int{}
	}
	for range rounds {
		for i, c := range cases {
			for range each {
				answers[i][answer(c.f)]++
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	for i, c := range cases {
		fmt.Println(c.name+":", answers[i])
	}
}
