namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface message {
    @string describe();
}

partial struct Action<A> {
    internal A a;
}

internal static @string describe<A>(this Action<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("Action ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct ArraySegment<A> {
    internal A a;
}

internal static @string describe<A>(this ref ArraySegment<A> v) { return fmt.Sprint("ArraySegment ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct Comparison<A> {
    internal A a;
}

internal static @string describe<A>(this Comparison<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("Comparison ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Converter<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref Converter<A, B> v) { return fmt.Sprint("Converter ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct EventHandler<A> {
    internal A a;
}

internal static @string describe<A>(this EventHandler<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("EventHandler ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Func<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref Func<A, B> v) { return fmt.Sprint("Func ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IAdditionOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this IAdditionOperators<A, B, C> v) {
    v = v.ΔClone();

    return fmt.Sprint("IAdditionOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IAdditiveIdentity<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref IAdditiveIdentity<A, B> v) { return fmt.Sprint("IAdditiveIdentity ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IBinaryFloatingPointIeee754<A> {
    internal A a;
}

internal static @string describe<A>(this IBinaryFloatingPointIeee754<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IBinaryFloatingPointIeee754 ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IBinaryInteger<A> {
    internal A a;
}

internal static @string describe<A>(this ref IBinaryInteger<A> v) { return fmt.Sprint("IBinaryInteger ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IBinaryNumber<A> {
    internal A a;
}

internal static @string describe<A>(this IBinaryNumber<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IBinaryNumber ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IBitwiseOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this ref IBitwiseOperators<A, B, C> v) { return fmt.Sprint("IBitwiseOperators ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IComparable<A> {
    internal A a;
}

internal static @string describe<A>(this IComparable<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IComparable ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IComparisonOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this ref IComparisonOperators<A, B, C> v) {
    return fmt.Sprint("IComparisonOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IDecrementOperators<A> {
    internal A a;
}

internal static @string describe<A>(this IDecrementOperators<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IDecrementOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IDivisionOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this ref IDivisionOperators<A, B, C> v) {
    return fmt.Sprint("IDivisionOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IEqualityOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this IEqualityOperators<A, B, C> v) {
    v = v.ΔClone();

    return fmt.Sprint("IEqualityOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IEquatable<A> {
    internal A a;
}

internal static @string describe<A>(this ref IEquatable<A> v) { return fmt.Sprint("IEquatable ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IExponentialFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this IExponentialFunctions<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IExponentialFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IFloatingPoint<A> {
    internal A a;
}

internal static @string describe<A>(this ref IFloatingPoint<A> v) { return fmt.Sprint("IFloatingPoint ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IFloatingPointConstants<A> {
    internal A a;
}

internal static @string describe<A>(this IFloatingPointConstants<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IFloatingPointConstants ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IFloatingPointIeee754<A> {
    internal A a;
}

internal static @string describe<A>(this ref IFloatingPointIeee754<A> v) {
    return fmt.Sprint("IFloatingPointIeee754 ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IHyperbolicFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this IHyperbolicFunctions<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IHyperbolicFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IIncrementOperators<A> {
    internal A a;
}

internal static @string describe<A>(this ref IIncrementOperators<A> v) { return fmt.Sprint("IIncrementOperators ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct ILogarithmicFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this ILogarithmicFunctions<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("ILogarithmicFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IMinMaxValue<A> {
    internal A a;
}

internal static @string describe<A>(this ref IMinMaxValue<A> v) { return fmt.Sprint("IMinMaxValue ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IModulusOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this IModulusOperators<A, B, C> v) {
    v = v.ΔClone();

    return fmt.Sprint("IModulusOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IMultiplicativeIdentity<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref IMultiplicativeIdentity<A, B> v) {
    return fmt.Sprint("IMultiplicativeIdentity ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IMultiplyOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this IMultiplyOperators<A, B, C> v) {
    v = v.ΔClone();

    return fmt.Sprint("IMultiplyOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct INumber<A> {
    internal A a;
}

internal static @string describe<A>(this ref INumber<A> v) { return fmt.Sprint("INumber ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct INumberBase<A> {
    internal A a;
}

internal static @string describe<A>(this INumberBase<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("INumberBase ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IObservable<A> {
    internal A a;
}

internal static @string describe<A>(this ref IObservable<A> v) { return fmt.Sprint("IObservable ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IObserver<A> {
    internal A a;
}

internal static @string describe<A>(this IObserver<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IObserver ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IParsable<A> {
    internal A a;
}

internal static @string describe<A>(this ref IParsable<A> v) { return fmt.Sprint("IParsable ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IPowerFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this IPowerFunctions<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IPowerFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IProgress<A> {
    internal A a;
}

internal static @string describe<A>(this ref IProgress<A> v) { return fmt.Sprint("IProgress ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IRootFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this IRootFunctions<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IRootFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IShiftOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this ref IShiftOperators<A, B, C> v) { return fmt.Sprint("IShiftOperators ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct ISignedNumber<A> {
    internal A a;
}

internal static @string describe<A>(this ISignedNumber<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("ISignedNumber ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct ISpanParsable<A> {
    internal A a;
}

internal static @string describe<A>(this ref ISpanParsable<A> v) { return fmt.Sprint("ISpanParsable ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct ISubtractionOperators<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string describe<A, B, C>(this ISubtractionOperators<A, B, C> v) {
    v = v.ΔClone();

    return fmt.Sprint("ISubtractionOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct ITrigonometricFunctions<A> {
    internal A a;
}

internal static @string describe<A>(this ref ITrigonometricFunctions<A> v) {
    return fmt.Sprint("ITrigonometricFunctions ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IUnaryNegationOperators<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this IUnaryNegationOperators<A, B> v) {
    v = v.ΔClone();

    return fmt.Sprint("IUnaryNegationOperators ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IUnaryPlusOperators<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref IUnaryPlusOperators<A, B> v) { return fmt.Sprint("IUnaryPlusOperators ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct IUnsignedNumber<A> {
    internal A a;
}

internal static @string describe<A>(this IUnsignedNumber<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("IUnsignedNumber ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct IUtf8SpanParsable<A> {
    internal A a;
}

internal static @string describe<A>(this ref IUtf8SpanParsable<A> v) { return fmt.Sprint("IUtf8SpanParsable ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct Lazy<A> {
    internal A a;
}

internal static @string describe<A>(this Lazy<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("Lazy ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Memory<A> {
    internal A a;
}

internal static @string describe<A>(this ref Memory<A> v) { return fmt.Sprint("Memory ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct Nullable<A> {
    internal A a;
}

internal static @string describe<A>(this Nullable<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("Nullable ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Predicate<A> {
    internal A a;
}

internal static @string describe<A>(this ref Predicate<A> v) { return fmt.Sprint("Predicate ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct Progress<A> {
    internal A a;
}

internal static @string describe<A>(this Progress<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("Progress ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct ReadOnlyMemory<A> {
    internal A a;
}

internal static @string describe<A>(this ref ReadOnlyMemory<A> v) { return fmt.Sprint("ReadOnlyMemory ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct ReadOnlySpan<A> {
    internal A a;
}

internal static @string describe<A>(this ReadOnlySpan<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("ReadOnlySpan ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Span<A> {
    internal A a;
}

internal static @string describe<A>(this ref Span<A> v) { return fmt.Sprint("Span ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct TotalOrderIeee754Comparer<A> {
    internal A a;
}

internal static @string describe<A>(this TotalOrderIeee754Comparer<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("TotalOrderIeee754Comparer ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Tuple<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ref Tuple<A, B> v) { return fmt.Sprint("Tuple ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct ValueTuple<A, B> {
    internal A a;
    internal B b;
}

internal static @string describe<A, B>(this ValueTuple<A, B> v) {
    v = v.ΔClone();

    return fmt.Sprint("ValueTuple ", (v.a.ΔCopy()).OrTypedNilOf());
}

partial struct Vector<A> {
    internal A a;
}

internal static @string describe<A>(this ref Vector<A> v) { return fmt.Sprint("Vector ", (v.a.ΔCopy()).OrTypedNilOf()); }

partial struct WeakReference<A> {
    internal A a;
}

internal static @string describe<A>(this WeakReference<A> v) {
    v = v.ΔClone();

    return fmt.Sprint("WeakReference ", (v.a.ΔCopy()).OrTypedNilOf());
}

internal static slice<message> genericMessages<T>(T v) {
    return [new Action<T>(a: v.ΔCopy()), new ArraySegmentжmessage<T>(Ꮡ(new ArraySegment<T>(a: v.ΔCopy()))), new Comparison<T>(a: v.ΔCopy()), new Converterжmessage<T, T>(Ꮡ(new Converter<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new EventHandler<T>(a: v.ΔCopy()), new Funcжmessage<T, T>(Ꮡ(new Func<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new IAdditionOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()), new IAdditiveIdentityжmessage<T, T>(Ꮡ(new IAdditiveIdentity<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new IBinaryFloatingPointIeee754<T>(a: v.ΔCopy()), new IBinaryIntegerжmessage<T>(Ꮡ(new IBinaryInteger<T>(a: v.ΔCopy()))), new IBinaryNumber<T>(a: v.ΔCopy()), new IBitwiseOperatorsжmessage<T, T, T>(Ꮡ(new IBitwiseOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()))), new IComparable<T>(a: v.ΔCopy()), new IComparisonOperatorsжmessage<T, T, T>(Ꮡ(new IComparisonOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()))), new IDecrementOperators<T>(a: v.ΔCopy()), new IDivisionOperatorsжmessage<T, T, T>(Ꮡ(new IDivisionOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()))), new IEqualityOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()), new IEquatableжmessage<T>(Ꮡ(new IEquatable<T>(a: v.ΔCopy()))), new IExponentialFunctions<T>(a: v.ΔCopy()), new IFloatingPointжmessage<T>(Ꮡ(new IFloatingPoint<T>(a: v.ΔCopy()))), new IFloatingPointConstants<T>(a: v.ΔCopy()), new IFloatingPointIeee754жmessage<T>(Ꮡ(new IFloatingPointIeee754<T>(a: v.ΔCopy()))), new IHyperbolicFunctions<T>(a: v.ΔCopy()), new IIncrementOperatorsжmessage<T>(Ꮡ(new IIncrementOperators<T>(a: v.ΔCopy()))), new ILogarithmicFunctions<T>(a: v.ΔCopy()), new IMinMaxValueжmessage<T>(Ꮡ(new IMinMaxValue<T>(a: v.ΔCopy()))), new IModulusOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()), new IMultiplicativeIdentityжmessage<T, T>(Ꮡ(new IMultiplicativeIdentity<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new IMultiplyOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()), new INumberжmessage<T>(Ꮡ(new INumber<T>(a: v.ΔCopy()))), new INumberBase<T>(a: v.ΔCopy()), new IObservableжmessage<T>(Ꮡ(new IObservable<T>(a: v.ΔCopy()))), new IObserver<T>(a: v.ΔCopy()), new IParsableжmessage<T>(Ꮡ(new IParsable<T>(a: v.ΔCopy()))), new IPowerFunctions<T>(a: v.ΔCopy()), new IProgressжmessage<T>(Ꮡ(new IProgress<T>(a: v.ΔCopy()))), new IRootFunctions<T>(a: v.ΔCopy()), new IShiftOperatorsжmessage<T, T, T>(Ꮡ(new IShiftOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()))), new ISignedNumber<T>(a: v.ΔCopy()), new ISpanParsableжmessage<T>(Ꮡ(new ISpanParsable<T>(a: v.ΔCopy()))), new ISubtractionOperators<T, T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>(), c: golib.GoTypeArgZero.Of<T>()), new ITrigonometricFunctionsжmessage<T>(Ꮡ(new ITrigonometricFunctions<T>(a: v.ΔCopy()))), new IUnaryNegationOperators<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()), new IUnaryPlusOperatorsжmessage<T, T>(Ꮡ(new IUnaryPlusOperators<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new IUnsignedNumber<T>(a: v.ΔCopy()), new IUtf8SpanParsableжmessage<T>(Ꮡ(new IUtf8SpanParsable<T>(a: v.ΔCopy()))), new Lazy<T>(a: v.ΔCopy()), new Memoryжmessage<T>(Ꮡ(new Memory<T>(a: v.ΔCopy()))), new Nullable<T>(a: v.ΔCopy()), new Predicateжmessage<T>(Ꮡ(new Predicate<T>(a: v.ΔCopy()))), new Progress<T>(a: v.ΔCopy()), new ReadOnlyMemoryжmessage<T>(Ꮡ(new ReadOnlyMemory<T>(a: v.ΔCopy()))), new ReadOnlySpan<T>(a: v.ΔCopy()), new Spanжmessage<T>(Ꮡ(new Span<T>(a: v.ΔCopy()))), new TotalOrderIeee754Comparer<T>(a: v.ΔCopy()), new Tupleжmessage<T, T>(Ꮡ(new Tuple<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()))), new ValueTuple<T, T>(a: v.ΔCopy(), b: golib.GoTypeArgZero.Of<T>()), new Vectorжmessage<T>(Ꮡ(new Vector<T>(a: v.ΔCopy()))), new WeakReference<T>(a: v.ΔCopy())
    ];
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

internal static partial void main() {
    foreach (var (_, m) in range(genericMessages<nint>(7))) {
        fmt.Println(m.describe());
    }

    foreach (var (_, m) in range(genericMessages(textˢ))) {
        fmt.Println(m.describe());
    }
}

} // end main_package
