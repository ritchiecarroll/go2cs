global using meterBase = go.main_package.@base<go.main_package.meters>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct meters /*num:int32*/;
partial struct span {
    internal int64 from, to;
}

partial interface units<ΔT> {
    //  Type constraints: meters | span
    // Derived operators: none
}

partial interface sum<T> 
    /* where T : units = meters | span (not a C# clause) */{
    T Add(T _);
    nint Sign();
}

internal static meters Add(this meters m, meters o) { return m + o; }
internal static span Add(this span s, span o) { return new span(s.from + o.from, s.to + o.to); }
internal static nint Sign(this meters m) { return (nint)m; }
internal static nint Sign(this span s) { return (nint)(s.to - s.from); }

partial struct head {
    internal nint n;
}

internal static nint Len(this ref head h) { return h.n; }

partial interface base_T<T> /*dyn*/ :
    sum<T>
{
    //  Type constraints: units
    // Derived operators: none
}

partial struct @base<T>
    where T : base_T<T>, new()
{
    /*embed*/ internal head head;
    internal slice<T> values;
}

internal static ж<@base<T>> newBase<T>(params variadic<T> vʗp)
    where T : base_T<T>, new()
{
    var v = vʗp.slice();

    var a = Ꮡ(new @base<T>(values: v));
    a.n = len(v);
    return a;
}

internal static T Value<T>(this ref @base<T> a, nint i)
    where T : base_T<T>, new()
{ return a.values[i].ΔCopy(); }

internal static partial T /*s*/ Sum<T>(this ref @base<T> a)
    where T : base_T<T>, new()
{
    T s = builtin.GoZero<T>();

    for (nint i = 0; i < a.head.Len(); i++) {
        s = s.Add(a.Value(i));
    }
    return s;
}

internal static bool equal<T>(ж<@base<T>> Ꮡl, ж<@base<T>> Ꮡr)
    where T : base_T<T>, new()
{
    ref var l = ref Ꮡl.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    for (nint i = 0; i < Ꮡl.of(@base<T>.Ꮡhead).Len(); i++) {
        if (!AreEqual(l.Value(i), r.Value(i))) {
            return false;
        }
    }
    return true;
}

internal static void local() {
    ж<meterBase> a = newBase((meters)1, (meters)2, (meters)3), b = newBase((meters)1, (meters)2, (meters)4);
    var c = newBase(new span(5, 6), new span(1, 3));
    fmt.Println(equal(a, a), equal(a, b), equal(c, c));
    fmt.Println(a.Sum(), b.Sum(), c.Sum(), a.Sum().Sign(), c.Sum().Sign());
}

} // end main_package
