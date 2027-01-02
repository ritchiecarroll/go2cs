global using Row = go.FuncConstraintForms.across.lib_package.Rowᴛ1;

namespace go.FuncConstraintForms.across;

using fmt = fmt_package;

partial class lib_package {

partial interface Handler {
    //  Type constraints: ~func(string) error
    // Derived operators: none
    @string Name();
}

public static partial @string Serve<H, HΔHandler>(H h, @string s)
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    var err = global::go.golib.GoFuncConversion.As<Func<@string, error>>(h)(s);
    return fmt.Sprint(HΔHandler.Name(h), " ", err);
}

public static slice<@string> /*out*/ ServeAll<H, HΔHandler>(@string s, params variadic<H> hsʗp)
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
{
    slice<@string> @out = default;
    var hs = hsʗp.sslice();

    foreach (var (_, h) in range(hs)) {
        @out = append(@out, Serve<H, HΔHandler>(h, s));
    }
    return @out;
}

partial interface Opt<T> {
    //  Type constraints: ~func(*T)
    // Derived operators: none
    @string String();
}

public static partial @string Apply<T, O, OΔOpt>(ж<T> t, params variadic<O> optsʗp)
    where O : /* interface{~func(*T)} */ global::System.Delegate
    where OΔOpt : struct, OptΔshape<O, T>
{
    var opts = optsʗp.sslice();

    @string s = "";
    foreach (var (_, o) in range(opts)) {
        global::go.golib.GoFuncConversion.As<Action<ж<T>>>(o)(t);
        s += OΔOpt.String(o);
    }
    return s;
}

partial interface IntOrFn<ΔT> {
    //  Type constraints: ~int | ~func() int
    // Derived operators: none
}

public static partial nint Value<V>(V v)
    /* where V : IntOrFn = ~int | ~func() int */
{
    switch (((any)(v).OrTypedNilOf()).type()) {
    case nint x: {
        return x;
    }
    case {} Δx when Δx._ᶠ<Func<nint>>(out var x): {
        return x();
    }}
    return -1;
}

public static (V, ж<V>, slice<V>, map<@string, V>) Keep<V>(V vʗp)
    /* where V : IntOrFn = ~int | ~func() int */
{
    ref var v = ref heap(vʗp, out var Ꮡv);

    return (v, Ꮡv, slice<V>([v]), new map<@string, V>{["v"] = v});
}

public partial struct Rowᴛ1 /*dyn*/ {
    public nint ID;
    public @string Name;
}

public static partial nint /*n*/ Each<F>(F f)
    where F : /* ~func(struct{ID int; Name string}) bool */ global::System.Delegate
{
    nint n = default;

    foreach (var i in range(4)) {
        if (global::go.golib.GoFuncConversion.As<Func<Rowᴛ1, bool>>(f)(new Rowᴛ1(i, "r"))) {
            n++;
        }
    }
    return n;
}

} // end lib_package
