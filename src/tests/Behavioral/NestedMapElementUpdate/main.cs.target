namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct counts /*map[@string, nint]*/;
partial struct table /*map[@string, counts]*/;
partial struct Set /*map[nint, bool]*/;

partial struct point {
    internal nint x, y;
}

partial struct holder {
    internal map<@string, map<@string, nint>> byName;
}

internal static map<@string, nint> names(this ref holder h, @string k) { return h.byName[k]; }

internal static slice<@string> trace;

internal static @string key(@string k) {
    trace = append(trace, k);
    return k;
}

internal static nint one() {
    trace = append(trace, (@string)"value");
    return 1;
}

internal static void bump<M, K, V>(map<@string, M> ms, K k)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
    where V : /* ~int */ IAdditionOperators<V, V, V>, ISubtractionOperators<V, V, V>, IMultiplyOperators<V, V, V>, IDivisionOperators<V, V, V>, IIncrementOperators<V>, IDecrementOperators<V>, IUnaryNegationOperators<V, V>, IModulusOperators<V, V, V>, IBitwiseOperators<V, V, V>, IShiftOperators<V, int, V>, IEqualityOperators<V, V, bool>, IComparisonOperators<V, V, bool>, new()
{
    k = k.ΔCopy();

    ms["g"][k]++;
    ms["g"][k] += builtin.ConvertToType<V>(2);
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string bumpedˢ = "bumped"u8;

internal static void main() {
    var m = new map<@string, map<@string, nint>>{["a"] = new map<@string, nint>{}, ["b"] = new map<@string, nint>{["x"] = 5}};
    var inner = m["b"];
    builtin.MapRef(m["a"])["x"]++;
    builtin.MapRef(m["a"])["y"] += 4;
    builtin.MapRef(m["b"])["x"]--;
    builtin.MapRef(m["b"])["x"] <<= 2;
    builtin.MapRef(m["b"])["z"] |= (nint)(6);
    fmt.Println(m, inner);

    var t = new table(new map<@string, counts>{["t"] = new map<@string, nint>{}});
    builtin.MapRef(t["t"])["n"]++;
    builtin.MapRef(t["t"])["n"] *= 10;
    fmt.Println(t);

    var three = new map<nint, map<nint, map<nint, @string>>>{[1] = new map<nint, map<nint, @string>>{[2] = new map<nint, @string>{[3] = "a"}}};
    builtin.MapRef(three[1][2])[3] += "b"u8;
    builtin.MapRef(three[1][2])[4] += "c"u8;
    fmt.Println(three);

    var evalᴛ1 = key("a");
    var evalᴛ2 = key("w");
    var evalᴛ3 = one();
    builtin.MapRef(m[evalᴛ1])[evalᴛ2] += evalᴛ3;
    fmt.Println(m["a"]["w"], trace);

    var h = Ꮡ(new holder(byName: m));
    builtin.MapRef(h.names("a"))["w"]++;
    builtin.MapRef(h.names("a"))["v"] = 9;
    builtin.MapRef(h.byName["b"])["h"]++;
    any v = inner;
    builtin.MapRef(v._<map<@string, nint>>())["any"]++;
    builtin.MapRef(v._<map<@string, nint>>())["set"] = 3;
    var tʗ1 = t;
    builtin.MapRef(func([GoFunc("main.func1")] counts () => {
        return tʗ1["t"];
    })())["call"] -= 2;
    fmt.Println(m, t);

    (builtin.MapRef(m["a"])["p"], builtin.MapRef(m["b"])["q"]) = (1, 2);
    (builtin.MapRef(m["a"])["p"], builtin.MapRef(m["b"])["q"]) = (m["b"]["q"], m["a"]["p"]);
    for (nint i = 0; i < 3; builtin.MapRef(m["a"])["for"]++) {
        i++;
    }
    foreach (var (_, vᴛ1) in range(slice<nint>([7, 8]))) {
        builtin.MapRef(m["a"])["range"] = vᴛ1;

    }
    fmt.Println(m);

    var s = slice<counts>([new map<@string, nint>{}, new map<@string, nint>{}]);
    s[1]["s"]++;
    var sets = new map<@string, Set>{["s"] = new map<nint, bool>{}};
    (builtin.MapRef(sets["s"])[1], builtin.MapRef(sets["s"])[2]) = (true, false);
    var pts = new map<nint, map<nint, ж<point>>>{[1] = new map<nint, ж<point>>{[1] = Ꮡ(new point(1, 2))}};
    pts[1][1].x++;
    pts[1][1].y += 5;
    fmt.Println(s, sets, pts[1][1].Value);

    var g = new map<@string, map<point, nint>>{["g"] = new map<point, nint>{}};
    bump<map<point, nint>, point, nint>(g, new point(1, 2));
    bump<counts, @string, nint>(new map<@string, counts>{["g"] = t["t"]}, bumpedˢ);
    fmt.Println(g, t);

    var mʗ1 = m;
    @try("nil inner", [GoFunc("main.func2")] () => {
        builtin.MapRef(mʗ1["none"])["x"]++;
    });
    var mʗ2 = m;
    @try("nil inner, two", [GoFunc("main.func3")] () => {
        (builtin.MapRef(mʗ2["none"])["x"], builtin.MapRef(mʗ2["a"])["ok"]) = (1, 2);
    });
    fmt.Println(len(m), m["a"]["ok"]);
}

} // end main_package
