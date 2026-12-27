global using renamed = go.fmt_package.Stringer;

namespace go.ForeignValueTypeConstraint.lib;

using fmt = fmt_package;
using lib = go.ForeignValueTypeConstraint.lib_package;
using named = go.ForeignValueTypeConstraint.lib.named_package;
using go.ForeignValueTypeConstraint;
using go.ForeignValueTypeConstraint.lib;

partial class hand_package {

public partial interface stringish {
    @string String();
}

public partial interface wide :
    fmt.Stringer
{
    nint Extra();
}

public partial interface Pointer_PT<T> /*dyn*/ :
    fmt.Stringer
{
    //  Type constraints: *T
    // Derived operators: none
}

public static partial @string Pointer<T>(T vʗp)
    /* where PT : *T (erased: PT renders as ж<T>) */
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    return lib.Name<fmt.Stringer>(((any)(Ꮡv).OrTypedNilOf())?._<fmt.Stringer>());
}

public static partial @string Nil<T>()
    /* where PT : *T (erased: PT renders as ж<T>) */
{
    return lib.Name<fmt.Stringer>(((any)(((ж<T>)default)).OrTypedNilOf())?._<fmt.Stringer>());
}

public partial interface Pointers_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    @string String();
}

public static (@string, ж<T>) Pointers<T, PTΔPointers_PT, PTΔlibꓸStringer>(params variadic<T> vsʗp)
    /* where PT : Pointers_PT<T> (erased: PT renders as ж<T>) */
    where PTΔPointers_PT : struct, Pointers_PTΔshape<ж<T>, T>
    where PTΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<ж<T>>
{
    var vs = vsʗp.slice();

    var ps = slice<ж<T>>([]);

    foreach (var i in range(len(vs))) {
        ps = append(ps, (ж<T>)(Ꮡ(vs, i)));
    }

    var (n, last) = lib.Last<ж<T>, PTΔlibꓸStringer>(ps);

    return (fmt.Sprint(n, lib.Variadic<ж<T>, PTΔlibꓸStringer>(ps.ꓸꓸꓸ), lib.Variadic<ж<T>, PTΔlibꓸStringer>(ps[0], ps[1])), last);
}

public partial interface Written_S /*dyn*/ {
    @string String();
}

public static partial @string Written<S>(S s)
    where S : Written_S
{ return lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()); }

public static @string Local<S, SΔstringish, SΔlibꓸStringer>(S s)
    where SΔstringish : struct, stringishΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return lib.Name<fmt.Stringer>(((any)(s.ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>()) + lib.Variadic<S, SΔlibꓸStringer>(s.ΔCopy(), s.ΔCopy());
}

public static partial @string Wide<S>(S s)
    where S : wide
{
    s = s.ΔCopy();

    return fmt.Sprint(lib.Name(s), s.Extra());
}

public partial interface Number_S<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

public static @string Number<S, SΔNumber_S>(S s)
    where S : /* interface{~int | ~int64} */ IAdditionOperators<S, S, S>, ISubtractionOperators<S, S, S>, IMultiplyOperators<S, S, S>, IDivisionOperators<S, S, S>, IIncrementOperators<S>, IDecrementOperators<S>, IUnaryNegationOperators<S, S>, IModulusOperators<S, S, S>, IBitwiseOperators<S, S, S>, IShiftOperators<S, int, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
    where SΔNumber_S : struct, Number_SΔshape<S>
{
    return fmt.Sprint(lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()), s + builtin.ConvertToType<S>(1));
}

public static partial S Back<S, SΔstringish, SΔlibꓸStringer>(slice<S> ss)
    where SΔstringish : struct, stringishΔshape<S>
    where SΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<S>
{ return lib.First<S, SΔlibꓸStringer>(ss); }

public static Func<S, @string> Value<S, SΔstringish>()
    where SΔstringish : struct, stringishΔshape<S>
{ return global::go.golib.GoFuncValue.Of<Func<S, @string>>("ForeignValueTypeConstraint/lib.Name[S]", [GoWrapper("Name[...]", "ForeignValueTypeConstraint/lib")] (S ᴛ0) => lib.Name<fmt.Stringer>(((any)(ᴛ0).OrTypedNilOf())?._<fmt.Stringer>())); }

partial struct Holder<S> {
    public S V;
}

internal static partial @string Name⁔<S>(/*this*/ Holder<S> h) { return lib.Name<fmt.Stringer>(((any)(h.V.ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>()); }

public partial interface nested :
    renamed
{
}

public static partial @string Renamed<S>(S s)
    where S : renamed
{ return lib.Name(s); }

public static partial @string Nested<S>(S s)
    where S : nested
{ return lib.Name(s); }

public partial interface big :
    fmt.Stringer
{
    nint Extra();
}

public static @string Big<S>(S s)
    where S : big
{
    s = s.ΔCopy();

    return lib.Name(s) + " "u8 + named.Own<named.Namer>(((any)(s).OrTypedNilOf())?._<named.Namer>());
}

public static named.Namer BigAs<S>(S s)
    where S : big
{
    s = s.ΔCopy();

    return ((any)(s).OrTypedNilOf())?._<named.Namer>();
}

} // end hand_package
