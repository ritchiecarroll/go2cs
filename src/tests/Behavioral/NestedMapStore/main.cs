namespace go;

using errors = errors_package;
using fmt = fmt_package;
using url = net.url_package;
using time = time_package;
using net;

partial class main_package {

partial struct counts /*map[@string, nint]*/;

partial struct point {
    internal nint x, y;
}

partial struct index {
    internal map<@string, map<@string, nint>> byName;
}

internal static void add(this ref index ix, @string group, @string name) {
    if (ix.byName[group] == nil) {
        ix.byName[group] = new map<@string, nint>{};
    }
    builtin.MapRef(ix.byName[group])[name]++;
    builtin.MapRef(ix.byName[group])["total"] += 2;
}

internal static @string key(@string s) {
    fmt.Print("key ", s, "; ");
    return s;
}

internal static (nint, error) two() { return (7, errors.New("seven")); }

internal static void bump<K, L>(map<K, map<L, nint>> m, K k, L l) {
    k = k.ΔCopy();
    l = l.ΔCopy();

    builtin.MapRef(m[k])[l]++;
    builtin.MapRef(m[k])[l] *= 10;
}

internal static void bumpCore<M>(map<@string, M> m)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ m["x"]["core"u8]++; }

internal static void bumpOuter<M>(M m)
    where M : /* ~map[string]map[string]int */ IMap<@string, map<@string, nint>>, ISupportMake<M>, new()
{ builtin.MapRef(m["x"u8])["outer"] -= 4; }

internal static void setCore<K, V, M>(map<@string, M> m, K k, V v)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    k = k.ΔCopy();
    v = v.ΔCopy();

    m["x"][k] = v.ΔCopy();
    m["x"][k] = m["x"][k, builtin.GoZero<V>].ΔCopy();
    _ = v;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string setˢ = "set"u8;

internal partial struct main_anon /*dyn*/ {
    internal nint a;
}

internal static void main() { GoFrame ᒐ = default; try {
    var m = new map<@string, map<@string, nint>>{["x"] = new map<@string, nint>{["y"] = 1}};
    builtin.MapRef(m["x"])["y"]++;
    builtin.MapRef(m["x"])["new"]--;
    builtin.MapRef(m["x"])["w"] += 5;
    builtin.MapRef(m["x"])["w"] <<= 2;
    builtin.MapRef(m["x"])["w"] &= ~(nint)(4);
    var evalᴛ1 = key("x");
    var evalᴛ2 = key("z");
    builtin.MapRef(m[evalᴛ1])[evalᴛ2]++;
    var evalᴛ3 = key("x");
    var evalᴛ4 = key("z");
    builtin.MapRef(m[evalᴛ3])[evalᴛ4] += 2;
    fmt.Println(m);

    (builtin.MapRef(m["x"])["a"], builtin.MapRef(m["x"])["b"]) = (1, 2);
    (builtin.MapRef(m["x"])["a"], builtin.MapRef(m["x"])["b"]) = (m["x"]["b"], m["x"]["a"]);
    error err = default;
    (builtin.MapRef(m["x"])["t"], err) = two();
    fmt.Println(m, err);
    var seen = new map<@string, map<nint, bool>>{["s"] = new map<nint, bool>{}};
    (_, builtin.MapRef(seen["s"])[1]) = m["x"]["a", ꟷ];
    (_, builtin.MapRef(seen["s"])[2]) = m["none"]["a", ꟷ];
    for (m["x"].Set("i", 0); m["x"]["i"] < 3; builtin.MapRef(m["x"])["i"]++) {
    }
    for (nint i = 0; i < 2; m["x"].Set("p", i)) {
        i++;
    }
    foreach (var (iᴛ1, vᴛ1) in range(slice<nint>([5, 6]))) {
        builtin.MapRef(m["x"])["r"] = iᴛ1;
        builtin.MapRef(m["x"])["v"] = vᴛ1;

    }
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(9);
    var chᴛ1 = ch;
    var selᴛ2 = time.After(time.Minute);
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var mᴛ1): {
        builtin.MapRef(m["x"])["c"] = mᴛ1;
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        break;
    }}
    fmt.Println(m, seen);

    var d = new map<@string, counts>{["x"] = new map<@string, nint>{}};
    builtin.MapRef(d["x"])["n"]++;
    builtin.MapRef(d["x"])["n"] += 3;
    var deep = new map<nint, map<point, map<any, @string>>>{[1] = new map<point, map<any, @string>>{[new(1, 2)] = new map<any, @string>{}}};
    builtin.MapRef(deep[1][new point(1, 2)])[(@string)"s"] += "ab"u8;
    builtin.MapRef(deep[1][new point(1, 2)])[(@string)"t"] += "c"u8;
    builtin.MapRef(deep[1][new point(1, 2)])[(@string)"s"] += "d"u8;
    var small = new map<@string, map<byte, uint8>>{["x"] = new map<byte, uint8>{}};
    builtin.MapRef(small["x"])[(rune)'a']--;
    builtin.MapRef(small["x"])[(rune)'b'] |= (uint8)(6);
    var ratio = new map<rune, map<bool, float64>>{['r'] = new map<bool, float64>{[true] = 3D}};
    builtin.MapRef(ratio[(rune)'r'])[true] /= 2D;
    var anon = new map<@string, map<main_anon, time.Duration>>{["x"] = new map<main_anon, time.Duration>{}};
    builtin.MapRef(anon["x"])[new main_anon(1)] += time.Second;
    fmt.Println(d, deep, small, ratio, anon);

    var ix = Ꮡ(new index(new map<@string, map<@string, nint>>{}));
    ix.add("g", "one");
    ix.add("g", "one");
    ix.add("h", "two");
    fmt.Println(ix.byName);

    bump(m, (@string)"x", (@string)"y");
    bumpCore(d);
    bumpOuter(m);
    setCore<@string, nint, counts>(d, setˢ, 6);
    m["x"].Set("paren", 8);
    var forms = new map<@string, url.Values>{["f"] = new map<@string, slice<@string>>{}};
    (builtin.MapRef(forms["f"])["k"], err) = (slice<@string>(["v"]), default);
    fmt.Println(m, d, forms, err);

    defer([GoFunc("main.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    builtin.MapRef(m["none"])["z"]++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
