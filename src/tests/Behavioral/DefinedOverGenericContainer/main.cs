namespace go;

using fmt = fmt_package;
using lib = DefinedOverGenericContainer.lib_package;
using DefinedOverGenericContainer;

partial class main_package {

partial struct list<T> /*[]T*/;

partial struct grid<T> /*[]slice<T>*/;

partial struct dict<K, V> /*map[K, V]*/;

partial struct arr<T> /*[3]T*/;

partial struct ints /*list<nint>*/;

partial struct board /*grid<nint>*/;

partial struct wrap<U> /*list<U>*/;

partial struct words /*wrap<@string>*/;

partial struct ages /*dict<@string, nint>*/;

partial struct swap<V, K> /*dict<K, V>*/;

partial struct flags /*swap<bool, @string>*/;

partial struct triple /*arr<nint>*/;

partial struct names /*global::go.DefinedOverGenericContainer.lib_package.List<@string>*/;

partial struct entries /*global::go.DefinedOverGenericContainer.lib_package.List<global::go.DefinedOverGenericContainer.lib_package.Entry>*/;

partial struct outer<U> /*global::go.DefinedOverGenericContainer.lib_package.List<U>*/;

partial struct hop /*outer<nint>*/;

partial struct scores /*global::go.DefinedOverGenericContainer.lib_package.Dict<@string, nint>*/;

partial struct window /*global::go.DefinedOverGenericContainer.lib_package.Arr<nint>*/;

internal static @string join(this names n) {
    @string s = "";
    foreach (var (i, v) in range<@string>(n)) {
        s += fmt.Sprint(i, v, ";");
    }
    return s;
}

internal static nint /*sum*/ total(hop o) {
    nint sum = default;

    foreach (var (_, v) in range<nint>(o)) {
        sum += v;
    }
    return sum;
}

internal static void main() {
    var @is = new ints(new nint[]{1, 2, 3}.slice());
    @is[1] = 5;
    @is = append(@is, (nint)4);
    fmt.Println(@is, len(@is), @is[1..3], (((list<nint>)@is))[0]);

    var b = new board(2);
    b[1] = [7, 8];
    fmt.Println(len(b), b[0] == nil, b[1][1]);

    var w = new wrap<nint>(new nint[]{9}.slice());
    var ws = new words(new @string[]{"x", "y"}.slice());
    ws[0] += "z"u8;
    fmt.Println(w[0], ws[0], len(ws));

    var a = new ages(new map<@string, nint>{["k"] = 1});
    a["k"]++;
    a["z"] = 2;
    var (v, ok) = a["none", ꟷ];
    fmt.Println(len(a), a["k"], v, ok);
    delete(a, "z"u8);
    fmt.Println(len((dict<@string, nint>)a));

    var f = new flags(new map<@string, bool>{["on"] = true});
    f["off"] = false;
    fmt.Println(len(f), f["on"], f["off"]);

    var t = new triple(new nint[]{1, 2, 3}.array());
    var u = t.Clone();
    u[2] = 30;
    fmt.Println(t[2], u[2], len(t));

    var @base = new lib.List<@string>(new @string[]{"a", "b"}.slice());
    var n = (names)@base;
    n[1] = "c";
    var evalᴛ1 = n.join();
    var evalᴛ2 = len(n);
    var evalᴛ3 = ((lib.List<@string>)n).First();
    fmt.Println(@base[1], evalᴛ1, evalᴛ2, evalᴛ3);
    n = append(n, (@string)"d");
    fmt.Println(n, cap(n) >= 3, len(@base));

    var es = new entries(new lib.Entry[]{new(N: 1), new(N: 2)}.slice());
    es[0].N = 10;
    fmt.Println(es[0].N + es[1].N, len(es));

    fmt.Println(new outer<bool>(new bool[]{true}.slice())[0], total(new hop(new nint[]{4, 5, 6}.slice())));

    var sc = new scores(0);
    sc["p"] = 3;
    foreach (var (k, vΔ1) in sc) {
        fmt.Println(k, vΔ1);
    }
    scores none = default;
    fmt.Println(none == nil, len(none), none["q"], (((lib.Dict<@string, nint>)sc))["p"]);

    var win = new window(new nint[]{1, 2, 3}.array());
    win[0] = 11;
    fmt.Println(win[0], len(win), (((lib.Arr<nint>)win))[0]);

    var il = new lib.IList(new nint[]{1, 2}.slice());
    il[1] = 6;
    var evalᴛ4 = len(il);
    var evalᴛ5 = ((lib.List<nint>)il).First();
    fmt.Println(il[1], evalᴛ4, evalᴛ5, new lib.IDict(new map<@string, nint>{["q"] = 3})["q"]);
}

} // end main_package
