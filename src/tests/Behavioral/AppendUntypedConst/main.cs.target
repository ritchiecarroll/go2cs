namespace go;

using fmt = fmt_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static UntypedInt marker => 0xFFFD;

partial struct words /*[]uint16*/;

internal static void main() {
    slice<uint16> a = default;
    a = append(a, (uint16)(marker));
    a = append(a, (uint16)7, (uint16)8);
    uint16 v = 9;
    a = append(a, v);
    fmt.Println(len(a), a[0], a[1], a[2], a[3]);

    words w = default;
    w = append(w, (uint16)(marker), (uint16)1);
    fmt.Println(w[0], w[1]);

    slice<nint> ints = default;
    ints = append(ints, (nint)(-1));
    ints = append(ints, (nint)(+2));
    ints = append(ints, (nint)(~0));
    fmt.Println(ints[0], ints[1], ints[2]);

    slice<any> anys = default;
    var data = slice<byte>([7, 8, 9]);
    anys = append(anys.slice(0, len(anys), len(anys)), (any)(data));
    anys = append(anys, (any)((nint)5));
    fmt.Println(len(anys), len(anys[0]._<slice<byte>>()), anys[1]);

    appendStringConsts();
    appendOtherConsts();
    appendDefinedValues();
    appendAsValues();
    appendFuncLiterals("a", "b");
    appendIntegerArithmetic();
}

partial struct tags /*[]@string*/;

partial struct label /*@string*/;

partial struct labels /*[]label*/;

internal static readonly @string blank = ""u8;
internal static readonly @string fallback = "none"u8;

internal static tags kept;

internal static void appendStringConsts() {
    tags t = default;
    @string x = "x";
    t = append(t, (@string)"");
    t = append(t, (@string)@"");
    t = append(t, (@string)(""u8));
    t = append(t, (@string)"a", (@string)"");
    t = append(t, (@string)("b"u8 + "c"u8));
    t = append(t, blank);
    t = append(t, x, (@string)"");
    t = append(t, x, (@string)("d" + "e"));
    kept = append(kept, (@string)"");
    fmt.Printf("%d %q %d\n"u8, len(t), t, len(kept));

    labels l = default;
    l = append(l, (label)((@string)""));
    l = append(l, (label)((@string)"x"));
    l = append(l, (label)((@string)"y"), (label)((@string)"z"));
    l = append(l, (label)(fallback));
    l = append(l, (label)((@string)("p"u8 + "q"u8)));
    l = append(l, (label)(blank), (label)(@string)"r");
    fmt.Printf("%d %q\n"u8, len(l), l);
}

partial struct count /*num:nint*/;

partial struct counts /*[]count*/;

partial struct nums /*[]nint*/;

partial struct wides /*[]uint64*/;

partial struct small /*[]int8*/;

partial struct flag /*bool*/;

partial struct flags /*[]flag*/;

partial struct temps /*[]float64*/;

partial struct list<T> /*[]T*/;

internal static UntypedInt seven => 7;

internal static void appendOtherConsts() {
    counts c = default;
    c = append(c, (count)(1 + 2));
    c = append(c, (count)(seven * 2), (count)(3 + 4));
    c = append(c, (count)9, (count)((count)(nint)(1 << 3)));
    fmt.Printf("%T %v\n"u8, c, c);

    nums n = default;
    n = append(n, (nint)(1 << 3));
    n = append(n, n[0], (nint)(seven + 1));
    n = append(n, (nint)(5), (nint)((rune)'a' + 1));
    fmt.Printf("%T %v\n"u8, n, n);

    wides w = default;
    w = append(w, (uint64)(1 + 2), (uint64)1 << 63);
    fmt.Printf("%T %v %v\n"u8, w, w, append(slice<uint64>([1]), (uint64)(1 + 2)));

    small s = default;
    s = append(s, (int8)(1 + 2), (int8)(5), (int8)(-seven));
    fmt.Printf("%T %v\n"u8, s, s);

    flags f = default;
    f = append(f, (flag)(true));
    f = append(f, (flag)(len(n) > 2), ((flag)(!(bool)f[0])), (flag)(seven < 3));
    fmt.Printf("%T %v\n"u8, f, f);

    temps t = default;
    t = append(t, 1.5D * 2D, (float64)(/* seven / 2.0 */ 3.5D), (float64)1D);
    fmt.Printf("%T %v\n"u8, t, t);

    list<label> g = default;
    g = append(g, (label)((@string)"g"), (label)((@string)""));
    var h = append((list<nint>)default, (nint)(1 + 2), (nint)(seven));
    fmt.Printf("%T %q %T %v\n"u8, g, g, h, h);
}

partial struct row /*[]@string*/;

partial struct rows /*[]slice<@string>*/;

partial struct ages /*[]map<@string, nint>*/;

partial struct byName /*map[@string, nint]*/;

partial struct pointsᴛ1 /*dyn*/ {
    public nint X, Y;
}

partial struct points /*[]pointsᴛ1*/;

partial struct point {
    public nint X, Y;
}

partial struct calls /*[]Func<nint>*/;

internal static partial void appendDefinedValues() {
    var r = new row(new @string[]{"a", ""}.slice());
    rows rs = default;
    rs = append(rs, (slice<@string>)(r));
    rs = append(rs, (slice<@string>)(new row(new @string[]{"b"}.slice())), slice<@string>(["c"]), (slice<@string>)(default));
    rs[0][1] = "shared";
    fmt.Printf("%T %q %q\n"u8, rs, rs, r);

    var @as = append((ages)default, (map<@string, nint>)(new byName(new map<@string, nint>{["x"] = 1})), new map<@string, nint>{["y"] = 2});
    fmt.Printf("%T %v\n"u8, @as, @as);

    var ps = append((points)default, (pointsᴛ1)(new point(1, 2)), new pointsᴛ1(3, 4));
    fmt.Printf("%T %v\n"u8, ps, ps);

    var cs = append((calls)default, (Func<nint>)([GoFunc("appendDefinedValues.func1")] () => 1), (Func<nint>)([GoFunc("appendDefinedValues.func2")] () => seven));
    fmt.Printf("%T %d %d\n"u8, cs, cs[0](), cs[1]());
}

internal static void appendAsValues() {
    foreach (var (_, v) in range(slice<any>([append((labels)default, (label)((@string)"a")), append((tags)default, (@string)"a"), append((nums)default, (nint)(1 + 2)), append((flags)default, (flag)(true)),
        append((rows)default, (slice<@string>)(new row(new @string[]{"r"}.slice()))), append(slice<@string>(default), ""u8), append(slice<label>(default), (@string)"a", (label)((@string)""))]))) {
        switch (v.type()) {
        case labels vΔ1: {
            fmt.Println("labels", len(vΔ1));
            break;
        }
        case tags vΔ1: {
            fmt.Println("tags", len(vΔ1));
            break;
        }
        case nums vΔ1: {
            fmt.Println("nums", vΔ1[0]);
            break;
        }
        case flags vΔ1: {
            fmt.Println("flags", vΔ1[0]);
            break;
        }
        case rows vΔ1: {
            fmt.Println("rows", vΔ1[0]);
            break;
        }
        default: {
            var vΔ1 = v;
            fmt.Printf("%T %q\n"u8, vΔ1, vΔ1);
            break;
        }}
    }
}

internal delegate nint step(nint _);

partial struct chain /*[]step*/;

partial struct cleanups /*[]Func<error>*/;

partial struct lookups /*[]Func<@string, (nint, error)>*/;

partial struct makers /*[]Func<fmt.Stringer>*/;

partial struct verdict /*bool*/;

partial struct checks /*[]Func<verdict>*/;

partial struct setups /*[]Func<@string, (Func<@string>, error)>*/;

partial struct done {
    internal @string name;
}

internal static @string Error(this done d) { return "done "u8 + d.name; }

internal static @string String(this done d) { return d.name; }

internal static partial void appendFuncLiterals(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.slice();

    chain c = default;
    c = append(c, (step)([GoFunc("appendFuncLiterals.func1")] (nint x) => x + 1));
    c = append(c, (step)([GoFunc("appendFuncLiterals.func2")] (nint _) => seven), (step)([GoFunc("appendFuncLiterals.func3")] (nint x) => x * 10));
    nint total = 1;

    foreach (var (_, s) in range<step>(c)) {
        total = s(total);
    }

    fmt.Printf("%T %d\n"u8, c, total);

    cleanups cs = default;

    foreach (var (_, name) in range(names)) {
        cs = append(cs, (Func<error>)([GoFunc("appendFuncLiterals.func4")] () => {
            fmt.Println("clean", name);
            return default;
        }));
    }

    cs = append(cs, (Func<error>)([GoFunc("appendFuncLiterals.func5")] () => new done("last")), (Func<error>)([GoFunc("appendFuncLiterals.func6")] () => {
        throw panic("never called");
    }));

    foreach (var (_, clean) in range<Func<error>>(cs.slice(0, len(cs) - 1))) {
        var err = clean(); if (err != nil) {
            fmt.Println(err);
        }
    }

    var ls = append((lookups)default, (Func<@string, (nint, error)>)([GoFunc("appendFuncLiterals.func7")] (@string k) => (len(k), default)));

    ls = append(ls, (Func<@string, (nint, error)>)([GoFunc("appendFuncLiterals.func8")] (@string k) => {
        if (k == ""u8) {
            return (0, new done("empty"));
        }

        return (1, default);
    }));

    foreach (var (_, look) in range<Func<@string, (nint, error)>>(ls)) {
        var (n, err) = look("");
        fmt.Println(n, err);
    }

    var ms = append(new makers(new Func<fmt.Stringer>[]{}.slice()), (Func<fmt.Stringer>)([GoFunc("appendFuncLiterals.func9")] () => new done("made")), (Func<fmt.Stringer>)([GoFunc("appendFuncLiterals.func10")] () => default));
    fmt.Println(ms[0](), ms[1]() == nil);

    var namesʗ1 = names;
    var ks = append((checks)default, (Func<verdict>)([GoFunc("appendFuncLiterals.func11")] () => len(namesʗ1) > 1));

    ks = append(ks, (Func<verdict>)([GoFunc("appendFuncLiterals.func12")] () => (total == 7)), (Func<verdict>)([GoFunc("appendFuncLiterals.func13")] () => true));
    fmt.Printf("%T %v %v %v\n"u8, ks, ks[0](), ks[1](), ks[2]());

    error failed = default;
    var failedʗ1 = failed;
    var ss = append((setups)default, (Func<@string, (Func<@string>, error)>)([GoFunc("appendFuncLiterals.func14")] (@string name) => ([GoFunc("appendFuncLiterals.func14.1")] () => "cleaned "u8 + name, failedʗ1)));
    var failedʗ2 = failed;
    ss = append(ss, (Func<@string, (Func<@string>, error)>)([GoFunc("appendFuncLiterals.func15")] (@string name) => {
        var recvʗ1 = new done(name);
        return ([GoWrapper("done.String-fm")] () => recvʗ1.String(), failedʗ2);
    }));

    foreach (var (_, setup) in range<Func<@string, (Func<@string>, error)>>(ss)) {
        var (clean, err) = setup("up");
        fmt.Println(clean(), err);
    }

    foreach (var (_, v) in range(new any[]{append(new chain(new step[]{}.slice()), (step)([GoFunc("appendFuncLiterals.func16")] (nint x) => x)), append(new cleanups(new Func<error>[]{}.slice()), (Func<error>)([GoFunc("appendFuncLiterals.func17")] () => default))}.slice())) {
        fmt.Printf("%T\n"u8, v);
    }
}

partial struct readings /*[]float64*/;

internal static void appendIntegerArithmetic() {
    readings r = default;
    r = append(r, (float64)(3 / 2), (float64)(1 << 3), (float64)(7 % 4));
    r = append(r, (float64)((rune)'b' - (rune)'a'), (float64)(-(7 / 2)), 3 / 2 + 0.5D, 1D + 2D);
    fmt.Printf("%T %v %v\n"u8, r, r, append(new readings(new float64[]{}.slice()), (float64)(1 << 3)));
}

} // end main_package
