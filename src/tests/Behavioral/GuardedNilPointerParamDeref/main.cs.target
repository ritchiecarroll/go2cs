namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint digits(nint @base, ref nint invalid) {
    nint n = 0;
    for (nint i = 0; i < 5; i++) {
        if (i >= @base && invalid == 0) {
            invalid = i;
        }
        n++;
    }
    return n;
}

internal static void main() {
    nint x = 0;
    nint c1 = digits(3, ref x);
    fmt.Println(c1, x);
    nint c2 = digits(10, ref ((ж<nint>)default).DerefOrNull());
    fmt.Println(c2);
    bools();
}

internal static bool and(ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return Ꮡp != nil && p == true;
}

internal static bool or(ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return Ꮡp == nil || p == true;
}

internal static bool paren(ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return Ꮡp != nil && p == true;
}

internal static bool not(ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return Ꮡp != nil && !p;
}

internal static @string chain(bool ok, ж<bool> Ꮡp, ж<bool> Ꮡq) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    switch (ᐧ) {
    case {} when ok && (Ꮡp != nil && p == true || Ꮡq != nil && q == true): {
        return "set";
    }
    case {} when ok && Ꮡp != nil && p == false: {
        return "clear";
    }}

    return "none";
}

internal static bool flagged(bool ok, ref bool p) { return ok && p == true; }

partial struct flag /*bool*/;

internal static bool on(this ж<flag> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    return Ꮡf != nil && (bool)(f);
}

internal static flag named(ж<flag> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    return ((flag)((bool)(Ꮡf != nil)  &&  (bool)f));
}

partial struct switches {
    internal bool async, generator;
}

internal static partial @string lower(ref bool isAsync, ж<bool> ᏑisGenerator, ж<bool> Ꮡprefer) {
    ref var isGenerator = ref ᏑisGenerator.DerefOrNull();
    ref var prefer = ref Ꮡprefer.DerefOrNull();

    if (isAsync && (Ꮡprefer == nil || prefer == true)) {
        @string name = "async";
        if (ᏑisGenerator != nil && isGenerator == true) {
            name = "asyncGenerator";
            isGenerator = false;
        }
        [GoFunc("lower.func1")] bool again() => ᏑisGenerator != nil && ᏑisGenerator.Value;
        isAsync = false;
        return fmt.Sprint(name, " ", again());
    }
    return "plain";
}

internal static slice<@string> /*out*/ places(bool ok, ж<bool> Ꮡp, ж<bool> Ꮡq) { slice<@string> @out = default; GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    defer([GoFunc("places.func1")] (bool v) => {
        var evalᴛ1 = fmt.Sprint("deferred ", v);
        @out = append(@out, evalᴛ1);
    }, Ꮡp != nil && Ꮡp.Value, ref ᒐ);
    if (Ꮡp != nil && p == true) {
        @out = append(@out, (@string)"if");
    }
    if (!(Ꮡp != nil && p == true)) {
        @out = append(@out, (@string)"not");
    }
    if (ok && Ꮡq != nil && p == true) {
        @out = append(@out, (@string)"both");
    }
    if (Ꮡp != nil && p == true && q == true) {
        @out = append(@out, (@string)"p then q");
    }
    for (nint i = 0; Ꮡp != nil && p == true && i < 2; i++) {
        @out = append(@out, (@string)"for");
    }
    while (Ꮡp != nil && p == true) {
        Ꮡp = default; p = ref Ꮡp.DerefOrNull();
    }
    if ((Ꮡp == nil || p == true) == ok) {
        @out = append(@out, (@string)"equal");
    }
    var evalᴛ2 = Ꮡq == nil || q == true;
    var evalᴛ3 = Ꮡp == nil || p == true;
    var evalᴛ4 = fmt.Sprint(evalᴛ2, evalᴛ3);
    @out = append(@out, evalᴛ4);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

internal static bool repoint(ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var first = Ꮡp != nil && p == true;
    ref var t = ref heap<bool>(true, out var Ꮡt);
    Ꮡp = Ꮡt; p = ref Ꮡp.DerefOrNull();
    return !first && Ꮡp != nil && p == true;
}

internal static bool generic<T>(ж<T> Ꮡp)
    where T : /* ~bool */ new()
{
    ref var p = ref Ꮡp.DerefOrNull();

    return Ꮡp != nil && builtin.TypeToBool(p);
}

internal static void bools() {
    ref var yes = ref heap<bool>(out var Ꮡyes);
    yes = true;
    ref var no = ref heap<bool>(out var Ꮡno);
    no = false;
    foreach (var (_, p) in range(slice<ж<bool>>([default, Ꮡyes, Ꮡno]))) {
        fmt.Println(and(p), or(p), paren(p), not(p), chain(true, p, nil), chain(true, nil, p), flagged(p != nil, ref (p).DerefOrNull()), repoint(p), generic(p));
    }
    fmt.Println(places(true, nil, nil), places(false, Ꮡno, nil), places(true, Ꮡyes, Ꮡno), places(false, nil, Ꮡyes));
    ref var on = ref heap<flag>(out var Ꮡon);
    on = (flag)true;
    ref var off = ref heap<flag>(out var Ꮡoff);
    off = (flag)false;
    foreach (var (_, f) in range(slice<ж<flag>>([default, Ꮡon, Ꮡoff]))) {
        fmt.Println(f.on(), named(f), generic(f));
    }
    foreach (var (_, s) in range(slice<switches>([new(true, true), new(true, false), new(false, true)]))) {
        ref var w = ref heap<switches>(s, out var Ꮡw);
        fmt.Println(lower(ref w.async, Ꮡw.Ꮡgenerator, nil), w);
        w = s;
        fmt.Println(lower(ref w.async, nil, Ꮡyes), w);
        w = s;
        fmt.Println(lower(ref w.async, Ꮡw.Ꮡgenerator, Ꮡno), w);
    }
}

} // end main_package
