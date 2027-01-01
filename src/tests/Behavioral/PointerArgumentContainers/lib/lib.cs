namespace go.PointerArgumentContainers;

using System.Runtime.CompilerServices;

partial class lib_package {

partial interface Eq<T> {
    bool Equal(T _);
}

public static partial any Uniq<T, TΔEq>(params variadic<T> xsʗp)
    where TΔEq : struct, EqΔshape<T, T>
{
    var xs = xsʗp.sslice();

    slice<T> @out = default;
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        var dup = false;
        foreach (var (_, y) in range(@out)) {
            dup = dup || TΔEq.Equal(x, y);
        }
        if (!dup) {
            @out = append(@out, x.ΔCopy());
        }
    }
    return @out;
}

public partial interface Hold_T /*dyn*/ {
    @string Name();
}

public static partial any Hold<T, TΔHold_T>(T xʗp)
    where TΔHold_T : struct, Hold_TΔshape<T>
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    return array<any>([TΔHold_T.Name(x), Ꮡx]);
}

public static any Func<T, TΔHold_T>(T x)
    where TΔHold_T : struct, Hold_TΔshape<T>
{
    x = x.ΔCopy();

    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Func[...].func1")] @string (T _) => TΔHold_T.Name(x);
}

partial interface Named {
    @string Name();
}
partial interface Outer<T> 
    /* where T : Named (not a C# clause: a pointer does not implement Named) */{
    T Out();
}

public static bool Is<T, TΔNamed>(any v)
    where TΔNamed : struct, NamedΔshape<T>
{
    var (_, ok) = v._<Outer<T>>(ᐧ);
    return ok;
}

public static @string Which<T, TΔNamed>(any v)
    where TΔNamed : struct, NamedΔshape<T>
{
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<Outer<T>>(out var _): {
        return "outer";
    }}

    return "other";
}

} // end lib_package
