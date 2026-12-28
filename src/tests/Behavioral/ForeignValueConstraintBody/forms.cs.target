namespace go;

using fmt = fmt_package;
using netip = net.netip_package;
using time = time_package;
using lib = ForeignValueConstraintBody.lib_package;
using ForeignValueConstraintBody;
using net;

partial class main_package {

partial struct @ref {
    internal @string s;
}

internal static @string String(this ref @ref r) { return r.s; }

partial struct holds {
    /*embed*/ public fmt_package.Stringer Stringer;
}

partial struct inner {
    /*embed*/ internal holds holds;
}

partial struct behind {
    /*embed*/ internal ж<holds> holds;
}

partial struct far {
    /*embed*/ public ForeignValueConstraintBody.lib_package.Named Named;
}

internal static @string through<T, TΔKeyed>(T a)
    where TΔKeyed : struct, lib.KeyedΔshape<T>
{
    a = a.ΔCopy();

    return lib.Expr<T, TΔKeyed>(a) + fmt.Sprint(lib.Has<T, TΔKeyed>(slice<T>([a.ΔCopy()]), a));
}

internal static void forms() {
    fmt.Println(lib.Each<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>([GoFunc("forms.func1")] (time.Duration d) => {
        fmt.Println(d + 1);
    }, time.Second));
    fmt.Println(lib.Has<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(slice<time.Duration>([1, 2]), (time.Duration)2), lib.At<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(slice<time.Duration>([1, 2]), (time.Duration)2), lib.Has<netip.Addr, lib.KeyedΔshapeDyn<netip.Addr>>(slice<netip.Addr>([new()]), new netip.Addr()));
    fmt.Println(lib.Expr<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second), lib.Is<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second, (time.Duration)3), lib.Is<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second, (nint)3));
    fmt.Println(lib.Blank<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second), lib.Blank<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>((time.Duration)0), lib.Blank<time.Time, lib.KeyedΔshapeDyn<time.Time>>(new time.Time()));
    fmt.Println(lib.Outer<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Minute), lib.Outer<own, lib.fmtꓸStringerΔshapeDyn<own>>((own)4), lib.Outer<ж<@ref>, lib.fmtꓸStringerΔshapeDyn<ж<@ref>>>(Ꮡ(new @ref("q"))), lib.Outer<label, lib.fmtꓸStringerΔshapeDyn<label>>(new label([GoFunc("forms.func2")] () => "g")));
    fmt.Println(lib.Each<ж<@ref>, lib.fmtꓸStringerΔshapeDyn<ж<@ref>>>([GoFunc("forms.func3")] (ж<@ref> r) => {
        r.s += "!"u8;
    }, Ꮡ(new @ref("p"))), lib.Has<ж<@ref>, lib.KeyedΔshapeDyn<ж<@ref>>>(slice<ж<@ref>>([Ꮡ(new @ref("a"))]), Ꮡ(new @ref("a"))));
    fmt.Println(lib.Names<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>([GoFunc("forms.func4")] time.Duration (nint i) => ((time.Duration)(int64)i) * time.Minute, 3));
    fmt.Println(lib.Apply<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second, [GoFunc("forms.func5")] (ж<time.Duration> d) => {
        d.Value *= 2;
        return "/";
    }));
    fmt.Println(through<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second), through<own, lib.KeyedΔshapeDyn<own>>((own)2), through<ж<@ref>, lib.KeyedΔshapeDyn<ж<@ref>>>(Ꮡ(new @ref("z"))));

    fmt.Stringer a = new time_Durationᴠfmt_Stringer(((time.Duration)time.Second)), b = ((own)1), none = default;
    var f = ((fmt.Stringer)new labelᴠStringer(new label([GoFunc("forms.func6")] () => "f")));
    fmt.Println(lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(a), fmt_StringerᴠSame_T.ᐧFrom(a)), lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(a), fmt_StringerᴠSame_T.ᐧFrom(b)), lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(f), fmt_StringerᴠSame_T.ᐧFrom(f)), lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(none), fmt_StringerᴠSame_T.ᐧFrom(a)), lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(a), fmt_StringerᴠSame_T.ᐧFrom(none)), lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(none), fmt_StringerᴠSame_T.ᐧFrom(none)));
    fmt.Println(lib.Has<fmt.Stringer, lib.KeyedΔshapeDyn<fmt.Stringer>>(slice<fmt.Stringer>([((own)1), new time_Durationᴠfmt_Stringer(time.Second)]), a), lib.Expr<fmt.Stringer, lib.KeyedΔshapeDyn<fmt.Stringer>>(a), lib.Is<fmt.Stringer, lib.KeyedΔshapeDyn<fmt.Stringer>>(a, (own)1), lib.Blank<fmt.Stringer, lib.KeyedΔshapeDyn<fmt.Stringer>>(a), new lib.Box<fmt.Stringer, lib.KeyedΔshapeDyn<fmt.Stringer>>(V: a).Is(b));
    var aʗ1 = a;
    fmt.Println(lib.Same<lib.Same_T>(fmt_StringerᴠSame_T.ᐧFrom(a), fmt_StringerᴠSame_T.ᐧFrom(b)), lib.Names<fmt.Stringer, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>([GoFunc("forms.func7")] fmt.Stringer (nint _) => aʗ1, 2));
    var aʗ2 = a;
    fmt.Println(lib.Apply<fmt.Stringer, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(b, [GoFunc("forms.func8")] (ж<fmt.Stringer> s) => {
        s.ValueSlot = aʗ2;
        return "|";
    }));

    ref var h = ref heap<holds>(new holds(a), out var Ꮡh);
    fmt.Println(lib.Same(h, h), lib.Same(h, new holds(b)), lib.Outer<holds, lib.fmtꓸStringerΔshapeDyn<holds>>(h), lib.Outer<ж<holds>, lib.fmtꓸStringerΔshapeDyn<ж<holds>>>(Ꮡh), lib.Has<holds, lib.KeyedΔshapeDyn<holds>>(slice<holds>([new(b), h]), h));
    fmt.Println(lib.Outer<inner, lib.fmtꓸStringerΔshapeDyn<inner>>(new inner(h)), lib.Outer<behind, lib.fmtꓸStringerΔshapeDyn<behind>>(new behind(Ꮡh)), lib.Outer<far, lib.fmtꓸStringerΔshapeDyn<far>>(new far(new lib.Named(Stringer: b))), lib.Outer<ж<lib.Named>, lib.fmtꓸStringerΔshapeDyn<ж<lib.Named>>>(Ꮡ(new lib.Named(Stringer: a))));
}

} // end main_package
