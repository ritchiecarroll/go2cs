namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Set<T> {
    internal slice<T> vals;
}

public static nint Len<T>(this Set<T> s) { return len(s.vals); }

partial struct Pair<K, V> {
    internal K k;
    internal V v;
}

public delegate @string Func<T>(T _);

internal static partial @string kind(any v) {
    switch (v.type()) {
    case Set<any> x: {
        return fmt.Sprint("set of any ", x.Len());
    }
    case ж<Set<any>> _:
    case slice<Set<any>> _: {
        var x = v;
        return "over a set of any";
    }
    case Pair<@string, any> x: {
        return fmt.Sprint("pair ", x.v);
    }
    case Set<nint> x: {
        return "set of int";
    }
    case {} Δx when Δx._ᶠ<Func<any>>(out var x): {
        return "func "u8 + x((nint)1);
    }}
    return "other";
}

internal static @string typeOf<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %v"u8, (@new<T>().ValueSlot).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static bool has<T>(any v) {
    var (_, ok) = v._<T>(ᐧ, []);
    return ok;
}

partial interface named {
    nint Len();
}

internal partial interface main_type /*dyn*/ {
    nint Len();
}

internal static void main() {
    any v = new Set<any>([(nint)1, (@string)"a"]);
    var (s, ok) = v._<Set<any>>(ᐧ);
    fmt.Println(ok, s.Len());
    (_, ok) = v._<Set<any>>(ᐧ);
    fmt.Println(ok, kind(v), "|", kind(new Set<nint>()));

    ref var w = ref heap<Set<any>>(new Set<any>([(nint)1]), out var Ꮡw);
    any a = w;
    (_, ok) = a._<Set<any>>(ᐧ);
    var (_, ok2) = a._<ж<Set<any>>>(ᐧ);
    var (_, ok3) = ((any)slice<Set<any>>([]))._<slice<Set<any>>>(ᐧ);
    var (_, ok4) = ((any)new map<@string, Set<any>>{})._<map<@string, Set<any>>>(ᐧ);
    fmt.Println(ok, ok2, ok3, ok4);
    fmt.Printf("%T %T\n"u8, a, v);

    fmt.Println(kind(Ꮡw), kind(slice<Set<any>>([w])), kind(new Pair<@string, any>("k", (nint)2)), kind(new Func<any>([GoFunc("main.func1")] (any x) => fmt.Sprint(x))));
    var p = @new<Set<any>>();
    p.Value = new Set<any>(vals: [(nint)3]);
    var c = new channel<Set<any>>(1);
    c.ᐸꟷ(p.Value);
    var m = new map<@string, Pair<nint, any>>();
    m["a"] = new Pair<nint, any>(1, (@string)"x");
    var evalᴛ1 = ᐸꟷ(c);
    var evalᴛ2 = (evalᴛ1).Len();
    var evalᴛ3 = kind((Set<any>)(p.Value));
    fmt.Println(evalᴛ2, m["a"].v, evalᴛ3);
    fmt.Println(typeOf<any>((nint)5), has<Set<any>>(v), has<any>(v), has<Set<any>>(new Set<nint>()));

    any n = new Set<main_type>([w]);
    (_, ok) = n._<Set<main_type>>(ᐧ);
    (_, ok2) = n._<Set<named>>(ᐧ);
    (_, ok3) = n._<Set<any>>(ᐧ);
    fmt.Println(ok, ok2, ok3);
}

} // end main_package
