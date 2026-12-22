package main

import "fmt"

type message interface{ describe() string }

// Every generic type of System and System.Numerics (net10.0), declared here with a type-parameter count the framework
// has too: a delegate, a struct, a class or an interface there, a struct here. A generic type whose instantiation
// converts to an interface inside a generic function is recorded by its definition, `typeof(Action<>)`, at file scope,
// where a bare name with that count is ambiguous with the framework's: CS0104.

type Action[A any] struct {
	a A
}

func (v Action[A]) describe() string { return fmt.Sprint("Action ", v.a) }

type ArraySegment[A any] struct {
	a A
}

func (v *ArraySegment[A]) describe() string { return fmt.Sprint("ArraySegment ", v.a) }

type Comparison[A any] struct {
	a A
}

func (v Comparison[A]) describe() string { return fmt.Sprint("Comparison ", v.a) }

type Converter[A, B any] struct {
	a A
	b B
}

func (v *Converter[A, B]) describe() string { return fmt.Sprint("Converter ", v.a) }

type EventHandler[A any] struct {
	a A
}

func (v EventHandler[A]) describe() string { return fmt.Sprint("EventHandler ", v.a) }

type Func[A, B any] struct {
	a A
	b B
}

func (v *Func[A, B]) describe() string { return fmt.Sprint("Func ", v.a) }

type IAdditionOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v IAdditionOperators[A, B, C]) describe() string { return fmt.Sprint("IAdditionOperators ", v.a) }

type IAdditiveIdentity[A, B any] struct {
	a A
	b B
}

func (v *IAdditiveIdentity[A, B]) describe() string { return fmt.Sprint("IAdditiveIdentity ", v.a) }

type IBinaryFloatingPointIeee754[A any] struct {
	a A
}

func (v IBinaryFloatingPointIeee754[A]) describe() string {
	return fmt.Sprint("IBinaryFloatingPointIeee754 ", v.a)
}

type IBinaryInteger[A any] struct {
	a A
}

func (v *IBinaryInteger[A]) describe() string { return fmt.Sprint("IBinaryInteger ", v.a) }

type IBinaryNumber[A any] struct {
	a A
}

func (v IBinaryNumber[A]) describe() string { return fmt.Sprint("IBinaryNumber ", v.a) }

type IBitwiseOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v *IBitwiseOperators[A, B, C]) describe() string { return fmt.Sprint("IBitwiseOperators ", v.a) }

type IComparable[A any] struct {
	a A
}

func (v IComparable[A]) describe() string { return fmt.Sprint("IComparable ", v.a) }

type IComparisonOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v *IComparisonOperators[A, B, C]) describe() string {
	return fmt.Sprint("IComparisonOperators ", v.a)
}

type IDecrementOperators[A any] struct {
	a A
}

func (v IDecrementOperators[A]) describe() string { return fmt.Sprint("IDecrementOperators ", v.a) }

type IDivisionOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v *IDivisionOperators[A, B, C]) describe() string {
	return fmt.Sprint("IDivisionOperators ", v.a)
}

type IEqualityOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v IEqualityOperators[A, B, C]) describe() string { return fmt.Sprint("IEqualityOperators ", v.a) }

type IEquatable[A any] struct {
	a A
}

func (v *IEquatable[A]) describe() string { return fmt.Sprint("IEquatable ", v.a) }

type IExponentialFunctions[A any] struct {
	a A
}

func (v IExponentialFunctions[A]) describe() string { return fmt.Sprint("IExponentialFunctions ", v.a) }

type IFloatingPoint[A any] struct {
	a A
}

func (v *IFloatingPoint[A]) describe() string { return fmt.Sprint("IFloatingPoint ", v.a) }

type IFloatingPointConstants[A any] struct {
	a A
}

func (v IFloatingPointConstants[A]) describe() string {
	return fmt.Sprint("IFloatingPointConstants ", v.a)
}

type IFloatingPointIeee754[A any] struct {
	a A
}

func (v *IFloatingPointIeee754[A]) describe() string {
	return fmt.Sprint("IFloatingPointIeee754 ", v.a)
}

type IHyperbolicFunctions[A any] struct {
	a A
}

func (v IHyperbolicFunctions[A]) describe() string { return fmt.Sprint("IHyperbolicFunctions ", v.a) }

type IIncrementOperators[A any] struct {
	a A
}

func (v *IIncrementOperators[A]) describe() string { return fmt.Sprint("IIncrementOperators ", v.a) }

type ILogarithmicFunctions[A any] struct {
	a A
}

func (v ILogarithmicFunctions[A]) describe() string { return fmt.Sprint("ILogarithmicFunctions ", v.a) }

type IMinMaxValue[A any] struct {
	a A
}

func (v *IMinMaxValue[A]) describe() string { return fmt.Sprint("IMinMaxValue ", v.a) }

type IModulusOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v IModulusOperators[A, B, C]) describe() string { return fmt.Sprint("IModulusOperators ", v.a) }

type IMultiplicativeIdentity[A, B any] struct {
	a A
	b B
}

func (v *IMultiplicativeIdentity[A, B]) describe() string {
	return fmt.Sprint("IMultiplicativeIdentity ", v.a)
}

type IMultiplyOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v IMultiplyOperators[A, B, C]) describe() string { return fmt.Sprint("IMultiplyOperators ", v.a) }

type INumber[A any] struct {
	a A
}

func (v *INumber[A]) describe() string { return fmt.Sprint("INumber ", v.a) }

type INumberBase[A any] struct {
	a A
}

func (v INumberBase[A]) describe() string { return fmt.Sprint("INumberBase ", v.a) }

type IObservable[A any] struct {
	a A
}

func (v *IObservable[A]) describe() string { return fmt.Sprint("IObservable ", v.a) }

type IObserver[A any] struct {
	a A
}

func (v IObserver[A]) describe() string { return fmt.Sprint("IObserver ", v.a) }

type IParsable[A any] struct {
	a A
}

func (v *IParsable[A]) describe() string { return fmt.Sprint("IParsable ", v.a) }

type IPowerFunctions[A any] struct {
	a A
}

func (v IPowerFunctions[A]) describe() string { return fmt.Sprint("IPowerFunctions ", v.a) }

type IProgress[A any] struct {
	a A
}

func (v *IProgress[A]) describe() string { return fmt.Sprint("IProgress ", v.a) }

type IRootFunctions[A any] struct {
	a A
}

func (v IRootFunctions[A]) describe() string { return fmt.Sprint("IRootFunctions ", v.a) }

type IShiftOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v *IShiftOperators[A, B, C]) describe() string { return fmt.Sprint("IShiftOperators ", v.a) }

type ISignedNumber[A any] struct {
	a A
}

func (v ISignedNumber[A]) describe() string { return fmt.Sprint("ISignedNumber ", v.a) }

type ISpanParsable[A any] struct {
	a A
}

func (v *ISpanParsable[A]) describe() string { return fmt.Sprint("ISpanParsable ", v.a) }

type ISubtractionOperators[A, B, C any] struct {
	a A
	b B
	c C
}

func (v ISubtractionOperators[A, B, C]) describe() string {
	return fmt.Sprint("ISubtractionOperators ", v.a)
}

type ITrigonometricFunctions[A any] struct {
	a A
}

func (v *ITrigonometricFunctions[A]) describe() string {
	return fmt.Sprint("ITrigonometricFunctions ", v.a)
}

type IUnaryNegationOperators[A, B any] struct {
	a A
	b B
}

func (v IUnaryNegationOperators[A, B]) describe() string {
	return fmt.Sprint("IUnaryNegationOperators ", v.a)
}

type IUnaryPlusOperators[A, B any] struct {
	a A
	b B
}

func (v *IUnaryPlusOperators[A, B]) describe() string { return fmt.Sprint("IUnaryPlusOperators ", v.a) }

type IUnsignedNumber[A any] struct {
	a A
}

func (v IUnsignedNumber[A]) describe() string { return fmt.Sprint("IUnsignedNumber ", v.a) }

type IUtf8SpanParsable[A any] struct {
	a A
}

func (v *IUtf8SpanParsable[A]) describe() string { return fmt.Sprint("IUtf8SpanParsable ", v.a) }

type Lazy[A any] struct {
	a A
}

func (v Lazy[A]) describe() string { return fmt.Sprint("Lazy ", v.a) }

type Memory[A any] struct {
	a A
}

func (v *Memory[A]) describe() string { return fmt.Sprint("Memory ", v.a) }

type Nullable[A any] struct {
	a A
}

func (v Nullable[A]) describe() string { return fmt.Sprint("Nullable ", v.a) }

type Predicate[A any] struct {
	a A
}

func (v *Predicate[A]) describe() string { return fmt.Sprint("Predicate ", v.a) }

type Progress[A any] struct {
	a A
}

func (v Progress[A]) describe() string { return fmt.Sprint("Progress ", v.a) }

type ReadOnlyMemory[A any] struct {
	a A
}

func (v *ReadOnlyMemory[A]) describe() string { return fmt.Sprint("ReadOnlyMemory ", v.a) }

type ReadOnlySpan[A any] struct {
	a A
}

func (v ReadOnlySpan[A]) describe() string { return fmt.Sprint("ReadOnlySpan ", v.a) }

type Span[A any] struct {
	a A
}

func (v *Span[A]) describe() string { return fmt.Sprint("Span ", v.a) }

type TotalOrderIeee754Comparer[A any] struct {
	a A
}

func (v TotalOrderIeee754Comparer[A]) describe() string {
	return fmt.Sprint("TotalOrderIeee754Comparer ", v.a)
}

type Tuple[A, B any] struct {
	a A
	b B
}

func (v *Tuple[A, B]) describe() string { return fmt.Sprint("Tuple ", v.a) }

type ValueTuple[A, B any] struct {
	a A
	b B
}

func (v ValueTuple[A, B]) describe() string { return fmt.Sprint("ValueTuple ", v.a) }

type Vector[A any] struct {
	a A
}

func (v *Vector[A]) describe() string { return fmt.Sprint("Vector ", v.a) }

type WeakReference[A any] struct {
	a A
}

func (v WeakReference[A]) describe() string { return fmt.Sprint("WeakReference ", v.a) }

func genericMessages[T any](v T) []message {
	return []message{
		Action[T]{a: v},
		&ArraySegment[T]{a: v},
		Comparison[T]{a: v},
		&Converter[T, T]{a: v},
		EventHandler[T]{a: v},
		&Func[T, T]{a: v},
		IAdditionOperators[T, T, T]{a: v},
		&IAdditiveIdentity[T, T]{a: v},
		IBinaryFloatingPointIeee754[T]{a: v},
		&IBinaryInteger[T]{a: v},
		IBinaryNumber[T]{a: v},
		&IBitwiseOperators[T, T, T]{a: v},
		IComparable[T]{a: v},
		&IComparisonOperators[T, T, T]{a: v},
		IDecrementOperators[T]{a: v},
		&IDivisionOperators[T, T, T]{a: v},
		IEqualityOperators[T, T, T]{a: v},
		&IEquatable[T]{a: v},
		IExponentialFunctions[T]{a: v},
		&IFloatingPoint[T]{a: v},
		IFloatingPointConstants[T]{a: v},
		&IFloatingPointIeee754[T]{a: v},
		IHyperbolicFunctions[T]{a: v},
		&IIncrementOperators[T]{a: v},
		ILogarithmicFunctions[T]{a: v},
		&IMinMaxValue[T]{a: v},
		IModulusOperators[T, T, T]{a: v},
		&IMultiplicativeIdentity[T, T]{a: v},
		IMultiplyOperators[T, T, T]{a: v},
		&INumber[T]{a: v},
		INumberBase[T]{a: v},
		&IObservable[T]{a: v},
		IObserver[T]{a: v},
		&IParsable[T]{a: v},
		IPowerFunctions[T]{a: v},
		&IProgress[T]{a: v},
		IRootFunctions[T]{a: v},
		&IShiftOperators[T, T, T]{a: v},
		ISignedNumber[T]{a: v},
		&ISpanParsable[T]{a: v},
		ISubtractionOperators[T, T, T]{a: v},
		&ITrigonometricFunctions[T]{a: v},
		IUnaryNegationOperators[T, T]{a: v},
		&IUnaryPlusOperators[T, T]{a: v},
		IUnsignedNumber[T]{a: v},
		&IUtf8SpanParsable[T]{a: v},
		Lazy[T]{a: v},
		&Memory[T]{a: v},
		Nullable[T]{a: v},
		&Predicate[T]{a: v},
		Progress[T]{a: v},
		&ReadOnlyMemory[T]{a: v},
		ReadOnlySpan[T]{a: v},
		&Span[T]{a: v},
		TotalOrderIeee754Comparer[T]{a: v},
		&Tuple[T, T]{a: v},
		ValueTuple[T, T]{a: v},
		&Vector[T]{a: v},
		WeakReference[T]{a: v},
	}
}

func main() {
	for _, m := range genericMessages(7) {
		fmt.Println(m.describe())
	}

	for _, m := range genericMessages("text") {
		fmt.Println(m.describe())
	}
}
