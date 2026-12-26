global using anyKey = object;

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

    global::go.golib.GoValueAssign.CopyInto(ref m["x"][k], v);
    global::go.golib.GoValueAssign.CopyInto(ref m["x"][k], m["x"][k, builtin.GoZero<V>]);
    _ = v;
}

partial struct failure {
    internal nint code;
}

internal static @string Error(this ref failure f) { return fmt.Sprint("failure ", f.code); }

partial struct tally {
    internal nint n;
}

internal static nint get(this tally t) { return t.n; }

internal static UntypedInt limit => 7;

internal static void values() {
    var config = new map<@string, map<@string, any>>{["server"] = new map<@string, any>{}};
    config["server"].Set("port", (nint)8080);
    config["server"].Set("ratio", 0.5D);
    config["server"].Set("letter", (rune)'x');
    config["server"].Set("name", (@string)"n");
    config["server"].Set("on", true);
    config["server"].Set("limit", (nint)(limit));
    config["server"].Set("shift", (nint)(1 << 3));
    config["server"].Set("none", default);
    config["server"].Set("nil", (ж<failure>)nil);
    var (port, ok) = config["server"]["port"]._<nint>(ᐧ);
    fmt.Println(port, ok, AreEqual(config["server"]["port"], ((any)(nint)8080)), config["server"]["none"] == nil, config["server"]["nil"] == nil);
    foreach (var (_, k) in range(slice<@string>(["port", "ratio", "letter", "name", "on", "limit", "shift", "nil"]))) {
        fmt.Printf("%s %T, "u8, k, config["server"][k]);
    }
    fmt.Println();

    var failures = new map<@string, map<nint, error>>{["x"] = new map<nint, error>{}};
    failures["x"].Set(1, new failureжerror(Ꮡ(new failure(1))));
    var evalᴛ1 = errors.New("two");
    failures["x"].Set(2, evalᴛ1);
    failures["x"].Set(3, default);
    ref var f = ref heap<ж<failure>>(out var Ꮡf);
    var evalᴛ2 = failures["x"][3] == nil;
    var evalᴛ3 = errors.As(failures["x"][1], Ꮡf);
    fmt.Println(failures["x"][1], failures["x"][2], evalᴛ2, evalᴛ3, f.code);

    var n = (byte)250;
    var narrow = new map<@string, map<nint, byte>>{["x"] = new map<nint, byte>{}};
    narrow["x"].Set(1, (byte)(n + 10));
    narrow["x"].Set(2, (byte)(n << 1));
    narrow["x"].Set(3, (byte)'c');

    var Δarray = array<nint>([1, 2]);
    var arrays = GoReflect.WithMapElemDims(new map<@string, map<nint, array<nint>>>{["x"] = GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2)}, 2);
    arrays["x"].Set(1, Δarray.Clone());
    Δarray[0] = 9;

    var t = new tally(1);
    var calls = slice<map<@string, Func<nint>>>([new map<@string, Func<nint>>{}]);
    var tʗ1 = t;
        calls[0].Set("get", () => tʗ1.get());
    t.n = 2;

    var receive = new map<@string, map<nint, /*<-*/channel<nint>>>{["x"] = new map<nint, /*<-*/channel<nint>>{}};
    receive["x"].Set(1, new channel<nint>(3).AsRecvOnly());
    fmt.Println(narrow, arrays.OrTypedNil(2L), calls[0]["get"](), cap(receive["x"][1]));
    fmt.Printf("%T\n"u8, (receive["x"][1]).AsRecvOnly());
}

partial struct named /*num:nint*/;

internal static @string Error(this named n) { return fmt.Sprint("named ", (nint)n); }

internal static void byPointer(map<@string, map<ж<failure>, nint>> m, ж<failure> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    m["p"].Set(Ꮡf, f.code);
    builtin.MapRef(m["p"])[Ꮡf]++;
}

internal static void keys() {
    var (nested, single) = (new map<@string, map<any, @string>>{["a"] = new map<any, @string>{}}, new map<any, @string>{});
    (builtin.MapRef(nested["a"])[(nint)2], single[(nint)2]) = ("", "");
    nested["a"].Set((nint)2, "int");
    single[(nint)2] = "int";
    nested["a"].Set((nint)(limit), "constant");
    single[(nint)(limit)] = "constant";
    nested["a"].Set((nint)(limit + 1), "sum");
    single[(nint)(limit + 1)] = "sum";
    nested["a"].Set((nint)(1 << 4), "shift");
    single[(nint)(1 << 4)] = "shift";
    nested["a"].Set((rune)'x', "rune");
    single[(rune)'x'] = "rune";
    nested["a"].Set((@string)"s", "string");
    single[(@string)"s"] = "string";
    nested["a"].Set((int32)2, "int32");
    single[(int32)2] = "int32";
    foreach (var (_, key) in range(slice<any>([(nint)2, (nint)7, (nint)8, (nint)16, (rune)'x', (@string)"s", (int32)2]))) {
        fmt.Print(nested["a"][key], " ", nested["a"][key] == single[key], ", ");
    }
    fmt.Println(len(nested["a"]), len(single));

    var counted = new map<@string, map<anyKey, nint>>{["a"] = new map<anyKey, nint>{}};
    counted["a"].Set((nint)2, 1);
    builtin.MapRef(counted["a"])[(nint)2]++;
    builtin.MapRef(counted["a"])[(nint)2] += 5;
    var f = Ꮡ(new failure(7));
    var pointers = new map<@string, map<ж<failure>, nint>>{["p"] = new map<ж<failure>, nint>{}};
    byPointer(pointers, f);
    var failures = slice<map<error, nint>>([new map<error, nint>{}]);
    failures[0].Set(new failureжerror(f), 1);
    failures[0].Set(((named)3), 2);
    fmt.Println(counted["a"][(nint)2], len(counted["a"]), pointers["p"][f], failures[0][new failureжerror(f)], failures[0][((named)3)], len(failures[0]));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string setˢ = "set"u8;

internal partial struct main_anon /*dyn*/ {
    internal nint a;
}

internal static void main() { GoFrame ᒐ = default; try {
    values();
    keys();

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
