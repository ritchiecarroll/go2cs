global using Local = go.go.gilib_package.Limiter;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = global::go.go.gilib_package;
using gilib = global::go.go.gilib_package;
using global::go.go;

partial class main_package {

partial interface Lookup<K, V> {
    (V, bool) Get(K k);
}

partial struct Names /*Lookup<@string, nint>*/;

partial struct Ints /*global::go.go.gilib_package.TypedLimiter<nint>*/;

partial struct table /*map[@string, nint]*/;

internal static (nint, bool) Get(this table t, @string k) {
    var (v, ok) = t[k, ꟷ];
    return (v, ok);
}

internal static nint use(lib.TypedLimiter<any> l, any item) { return l.When(item); }

internal static @string kind(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<Names>(out var _): {
        return "names";
    }
    default: {
        return "other";
    }}

}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object podAˢ = (@string)"pod/a"u8;

internal static void main() {
    var l = lib.NewLimiter();
    any key = podAˢ;
    fmt.Println(l.When(key), l.When(key), use(gilib_LimiterᴠTypedLimiter.ᐧFrom(l), key));
    l.Forget(key);
    fmt.Println(l.When(key));

    lib.TypedLimiter<any> typed = gilib_LimiterᴠTypedLimiter.ᐧFrom(l);
    lib.Limiter back = gilib_TypedLimiterᴠLimiter.ᐧFrom(typed);
    Local loc = back;
    fmt.Println(loc.When(key), AreEqual(back, l), typed != nil);

    var ints = ((Ints)new gilib_CounterжInts(lib.NewCounter<nint>()));
    fmt.Println(ints.When(7), ints.When(7), ints.When(8));

    Names n = new table(new map<@string, nint>{["a"] = 1});
    var (v, ok) = n.Get((@string)"a");
    var (_, found) = n.Get((@string)"b");
    fmt.Println(v, ok, found, kind(n), kind((nint)3));

    fmt.Println(reflect.TypeFor<lib.Limiter>().Name(), reflect.TypeFor<Names>().Name(), reflect.TypeFor<Ints>().String());
}

} // end main_package
