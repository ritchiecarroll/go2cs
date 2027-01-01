global using Names = go.main_package.Lookup<go.@string, nint>;
global using Ints = go.go.gilib_package.TypedLimiter<nint>;
global using Local = go.go.gilib_package.TypedLimiter<object>;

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

partial struct table /*map[@string, nint]*/;

internal static (nint, bool) Get(this table t, @string k) {
    var (v, ok) = t[k, ꟷ];
    return (v, ok);
}

internal static partial nint use(lib.TypedLimiter<any> l, any item) { return l.When(item); }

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

internal static partial void main() {
    var l = lib.NewLimiter();
    any key = podAˢ;
    fmt.Println(l.When(key), l.When(key), use(l, key));
    l.Forget(key);
    fmt.Println(l.When(key));

    lib.TypedLimiter<any> typed = l;
    gilibꓸLimiter back = typed;
    Local loc = back;
    fmt.Println(loc.When(key), AreEqual(back, l), typed != nil);

    var ints = ((Ints)new gilib_CounterжTypedLimiter<nint>(lib.NewCounter<nint>()));
    fmt.Println(ints.When(7), ints.When(7), ints.When(8));

    Names n = new table(new map<@string, nint>{["a"] = 1});
    var (v, ok) = n.Get((@string)"a");
    var (_, found) = n.Get((@string)"b");
    fmt.Println(v, ok, found, kind(n), kind((nint)3));

    var lt = reflect.TypeFor<global::go.go.gilib_package.Limiterᴅ>();
    fmt.Println(AreEqual(lt, reflect.TypeOf(global::go.golib.DeclaredType.Of(((ж<gilibꓸLimiter>)nil), typeof(ж<global::go.go.gilib_package.Limiterᴅ>))).Elem()), lt.Kind(), lt.NumMethod(), reflect.TypeFor<Namesᴅ>().NumMethod());
}

} // end main_package
