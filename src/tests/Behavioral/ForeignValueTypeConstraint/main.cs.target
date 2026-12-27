namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = ForeignValueTypeConstraint.lib_package;
using ForeignValueTypeConstraint;

partial class main_package {

public delegate nint Func(nint _);

public static partial nint Serve(this Func h, nint v) { return h(v); }

partial struct own /*num:nint*/;

internal static @string String(this own o) { return fmt.Sprint("own", (nint)o); }

internal static slice<time.Duration> values() { return [3, 4]; }

internal static partial @string deeper(Func<@string, @string> f) { return f("x"); }

internal static partial void main() { GoFrame ᒐ = default; try {
    fmt.Println(lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(time.Second)), lib.Describe((own)2), lib.Describe<fmt.Stringer>(new time_WeekdayᴠStringer(time.Monday)));
    var d = lib.Pick(true, time.Second, time.Minute);
    fmt.Println(d + 1, lib.Pick(false, (own)1, (own)2));
    fmt.Println(lib.Join<fmt.Stringer>(builtin.widen<time.Month, fmt.Stringer>(slice<time.Month>([1, 2]), elemᴛ0 => new time_MonthᴠStringer(elemᴛ0))), lib.Variadic<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour)), lib.Variadic<fmt.Stringer>(builtin.widen<time.Duration, fmt.Stringer>(slice<time.Duration>([1, 2]), elemᴛ0 => new time_DurationᴠStringer(elemᴛ0)).ꓸꓸꓸ));
    var (a, b, s) = (lib.Both<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour)) switch { var ᴛr => (ᴛr.Item1._<time.Duration>(), ᴛr.Item2._<time.Duration>(), ᴛr.Item3) });
    fmt.Println(a.Seconds(), b.Hours(), s);
    fmt.Println(lib.Kind<fmt.Stringer>(new time_DurationᴠStringer(time.Second)), lib.Kind((own)1));
    fmt.Println(lib.Run<lib.Server>(new FuncᴠServer(new Func([GoFunc("main.func1")] (nint v) => v + 1)), 1), lib.Run<lib.Server>(new lib_HandlerFuncᴠServer(new lib.HandlerFunc([GoFunc("main.func2")] (nint v) => v * 2)), 4));

    lib.Set<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>> set = default;
    set.Add(time.Second);
    set.Add(time.Second);
    fmt.Println(set.Len());
    fmt.Println(lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(5)), lib.Variadic<fmt.Stringer>(builtin.widen<time.Duration, fmt.Stringer>(values(), elemᴛ0 => new time_DurationᴠStringer(elemᴛ0)).ꓸꓸꓸ), lib.Variadic<fmt.Stringer>());
    fmt.Println(deeper([GoFunc("main.func3")] (@string sΔ1) => sΔ1 + lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(((time.Duration)(int64)len(sΔ1))))));
    ref var x = ref heap<time.Duration>(out var Ꮡx);
    (x, _, _) = (lib.Both<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour)) switch { var ᴛr => (ᴛr.Item1._<time.Duration>(), ᴛr.Item2._<time.Duration>(), ᴛr.Item3) });
    lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(x));
    _ = lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(lib.Pick(true, x, x)));
    @string sΔ2 = lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(x)); if (sΔ2 != ""u8) {
        fmt.Println(sΔ2);
    }
    defer(lib.Describe<fmt.Stringer>, new time_DurationᴠStringer(x), ref ᒐ);
    goǃ(ᴛ1 => lib.Describe<fmt.Stringer>(ᴛ1), new time_DurationᴠStringer(x));
    fmt.Println(lib.Describe<DurationжStringerᴾ>(Ꮡx));
    fmt.Println(lib.Zero<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(), lib.Zero<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(), lib.Zero<own, lib.fmtꓸStringerΔshapeDyn<own>>());
    fmt.Println(lib.Assert<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x), lib.Assert<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(x), lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x) > 1, lib.Load<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(Ꮡx));
    var c = new channel<time.Duration>(1);
    c.ᐸꟷ(x);
    fmt.Println(lib.Receive<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(c), lib.Keys<time.Duration, lib.Keys_SΔshapeDyn<time.Duration>>(new map<time.Duration, nint>{[time.Second] = 2, [time.Hour] = 3}));
    fmt.Println(lib.SameUtil<lib.Keyed>(new time_DurationᴠKeyed(time.Second), new time_DurationᴠKeyed(time.Minute)), lib.SameUtil<lib.Keyed>(new time_DurationᴠKeyed(x), new time_DurationᴠKeyed(x)), lib.IdentUtil<fmt.Stringer>(new time_DurationᴠStringer(x)));
    fmt.Println(lib.Size<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x), lib.Bits<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x), lib.Data<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x, (time.Duration)1), lib.SizeUtil<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(x), lib.Counted<fmt.Stringer>(new time_DurationᴠStringer(x)), lib.Size<own, lib.fmtꓸStringerΔshapeDyn<own>>((own)1));
    middle();
    handed();
    based();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
