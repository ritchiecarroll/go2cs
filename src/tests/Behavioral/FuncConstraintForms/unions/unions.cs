namespace go.FuncConstraintForms;

using fmt = fmt_package;

partial class unions_package {

partial interface Num<ΔT> {
    //  Type constraints: int | string | func() int
    // Derived operators: none
}

internal static partial @string show<F>(F f)
    /* where F : int | func() int */
{
    switch (((any)(f).OrTypedNilOf()).type()) {
    case nint v: {
        return fmt.Sprint("int ", v);
    }
    case {} Δv when Δv._ᶠ<Func<nint>>(out var v): {
        return fmt.Sprint("func ", v());
    }}
    return "?";
}
internal static F id<F>(F f)
    /* where F : Num = int | string | func() int */
{ return f; }
internal static slice<F> pair<F>(F a, F b)
    /* where F : Num = int | string | func() int */
{ return [a, b]; }
internal static @string list<F>(F f)
    /* where F : ~[]int | ~func() int */
{ return fmt.Sprintf("%T"u8, (f).OrTypedNilOf()); }

partial struct Box<F>
    /* where F : Num = int | string | func() int */
{
    internal F v;
}

internal static F Get⁔<F>(/*this*/ Box<F> b)
    /* where F : Num = int | string | func() int */
{ return b.v; }

internal static F zero<F>()
    /* where F : Num = int | string | func() int */
{
    F z = builtin.GoZero<F>();
    return z;
}

internal static void ptr<F>(ref F p, F f)
    /* where F : Num = int | string | func() int */
{ p = f; }

public delegate nint My();

internal static partial void opt<T, F>(T t, F f)
    /* where F : func(T) | string */
{
    t = t.ΔCopy();

    switch (((any)(f).OrTypedNilOf()).type()) {
    case {} Δg when Δg._ᶠ<Action<T>>(out var g, ""): {
        g(t);
        break;
    }
    case @string g: {
        fmt.Println(g, (t).OrTypedNilOf());
        break;
    }}
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

public static partial void Run() {
    fmt.Println(show<nint>(3), show([GoFunc("Run.func1")] nint () => 4));
    fmt.Println(id<nint>(5), id((@string)"s"), id([GoFunc("Run.func2")] nint () => 6)());
    fmt.Println(len(pair((nint)1, (nint)2)), pair([GoFunc("Run.func3")] nint () => 1, [GoFunc("Run.func4")] nint () => 9)[1]());
    fmt.Println(list(slice<nint>([1])), list(default(My)!), list([GoFunc("Run.func5")] nint () => 0));
    fmt.Println(new Box<nint>(8).Get(), new Box<Func<nint>>([GoFunc("Run.func6")] () => 10).Get()());
    fmt.Println(zero<nint>(), zero<Func<nint>>() == nil);
    ref var f = ref heap<Func<nint>>(out var Ꮡf);
    ptr(ref f, [GoFunc("Run.func7")] nint () => 11);
    fmt.Println(f());
    opt<nint, Action<nint>>(1, [GoFunc("Run.func8")] (nint n) => {
        fmt.Println("n", n);
    });
    opt(true, textˢ);
}

} // end unions_package
