namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct id<T> /*num:nint*/;

partial struct named /*@string*/;

internal static @string Get(this named n) { return (@string)n; }

internal partial struct kinds_LN<T> /*num:nint*/;

internal partial struct kinds_LS<T> /*[]T*/;

internal partial struct kinds_LA<T> /*[2]T*/;

internal partial struct kinds_LC<T> /*chan T*/;

internal partial struct kinds_LM<K, V> /*map[K, V]*/;

[GoLocalName("LF")] internal delegate T kinds_LF<T>(T _);

internal static partial void kinds() {
    kinds_LN<@string> n = (kinds_LN<@string>)3;
    var s = new kinds_LS<nint>(new nint[]{1, 2}.slice());
    s = append(s, (nint)3);
    var a = new kinds_LA<@string>(new @string[]{"p", "q"}.array());
    var b = a.Clone();
    b[0] = "r";
    var c = new kinds_LC<nint>(1);
    c.ᐸꟷ(4);
    var m = new kinds_LM<@string, nint>(new map<@string, nint>{["k"] = 1});
    m["j"] = 2;
    var f = new kinds_LF<nint>([GoFunc("kinds.func1")] (nint i) => i * 2);

    var evalᴛ1 = len(s);
    var evalᴛ2 = ᐸꟷ<nint>(c);
    var evalᴛ3 = len(m);
    var evalᴛ4 = f(21);
    fmt.Println((nint)n + 1, s, evalᴛ1, a[0], b[0], evalᴛ2, m["k"] + m["j"], evalᴛ3, evalᴛ4);
}

internal partial struct structs_LP<T> /*dyn*/ {
    public T X;
    internal ж<structs_LP<T>> next;
}

internal partial struct structs_LW<T> /*structs_LP<T>*/;

internal partial interface structs_LI<T> /*dyn*/ {
    T Get();
}

internal static partial void structs() {
    var p = Ꮡ(new structs_LP<@string>(X: "a"));
    p.next = Ꮡ(new structs_LP<@string>(X: "b"));
    var w = new structs_LW<nint>(new structs_LP<nint>(X: 6));
    var ps = slice<structs_LP<nint>>([new(X: 1), new(X: 2)]);
    var mp = new map<@string, ж<structs_LP<nint>>>{["z"] = Ꮡ(new structs_LP<nint>(X: 3))};
    mp["z"].X++;
    structs_LP<bool> z = default;
    structs_LI<@string> i = ((named)(@string)"n");

    [GoFunc("structs.func1")] nint /*r*/ sum(slice<structs_LP<nint>> all) {
        nint r = default;
        foreach (var (_, v) in range(all)) {
            r += v.X;
        }
        return r;
    }

    var evalᴛ1 = z.next == nil;
    var evalᴛ2 = sum(ps);
    var evalᴛ3 = i.Get();
    fmt.Println(p.next.X, w.X, ps[1].X, mp["z"].X, z.X, evalᴛ1, evalᴛ2, evalᴛ3, ((structs_LP<nint>)w).X);

    foreach (var (_, e) in range(slice<any>([new structs_LP<nint>(X: 7), new structs_LP<@string>(X: "s"), w]))) {
        switch (e.type()) {
        case structs_LP<nint> v: {
            fmt.Println("int", v.X);
            break;
        }
        case structs_LP<@string> v: {
            fmt.Println("string", v.X);
            break;
        }
        default: {
            var v = e;
            var (_, ok) = e._<structs_LW<nint>>(ᐧ);
            fmt.Println("other", ok);
            break;
        }}
    }
}

internal partial struct again_LS<A, B> /*dyn*/ {
    public A First;
    public slice<B> Second;
}

internal partial interface again_LI<K, V> /*dyn*/ {
    V Get();
}

internal static partial void again() {
    var s = new again_LS<@string, nint>("x", [5]);
    again_LI<nint, @string> i = ((named)(@string)"o");
    var evalᴛ1 = i.Get();
    fmt.Println(s.First, s.Second[0], evalᴛ1);
}

internal partial struct within_L<T, K> /*dyn*/ {
    public K ΔK;
}

internal static void within<T>(T v) {
    var l = new within_L<T, T>(v.ΔCopy());
    var n = Ꮡ(new within_L<T, nint>(ΔK: 4));
    n.ΔK++;
    fmt.Println((l.ΔK.ΔCopy()).OrTypedNilOf(), n.ΔK);
}

internal static void main() {
    kinds();
    structs();
    again();
    within((@string)"w");
}

} // end main_package
