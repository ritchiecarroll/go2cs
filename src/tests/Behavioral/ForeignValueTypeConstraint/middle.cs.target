namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = ForeignValueTypeConstraint.lib_package;
using mid = ForeignValueTypeConstraint.lib.mid_package;
using ForeignValueTypeConstraint;
using ForeignValueTypeConstraint.lib;

partial class main_package {

partial struct small /*num:int16*/;

internal static @string String(this small s) { return fmt.Sprint("small", (int16)s); }

partial struct box {
    internal int64 a, b, c;
}

internal static @string String(this ref box b) { return fmt.Sprint("box", b.a); }

internal static partial void middle() {
    fmt.Println(mid.Report<small, mid.fmtꓸStringerΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>((small)3), mid.Report<ж<box>, mid.fmtꓸStringerΔshapeDyn<ж<box>>, lib.fmtꓸStringerΔshapeDyn<ж<box>>>(Ꮡ(new box(a: 1))), mid.Report<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>((time.Duration)(3000000000L)), mid.Report<fmt.Stringer, mid.fmtꓸStringerΔshapeOf<fmt.Stringer>, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>((fmt.Stringer)((small)4)));
    fmt.Println(mid.All<small, mid.fmtꓸStringerΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>((small)3, (small)5), mid.All<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second, time.Minute));
    fmt.Println(mid.Pick<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(slice<time.Duration>([time.Hour, 2])) + 1, (int16)((int16)mid.Pick<small, mid.fmtꓸStringerΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>(slice<small>([7, 2])) + 1));
    var (ᴛ1, ᴛ2) = mid.Tail<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(slice<time.Duration>([time.Hour, 2]));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = mid.Tail<fmt.Stringer, mid.fmtꓸStringerΔshapeOf<fmt.Stringer>, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(slice<fmt.Stringer>([new time_DurationᴠStringer(time.Hour), default]));
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(mid.Keep<fmt.Stringer, mid.fmtꓸStringerΔshapeOf<fmt.Stringer>, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(slice<fmt.Stringer>([new time_DurationᴠStringer(time.Hour), default])) == nil, mid.Keep<ж<box>, mid.fmtꓸStringerΔshapeDyn<ж<box>>, lib.fmtꓸStringerΔshapeDyn<ж<box>>>(slice<ж<box>>([Ꮡ(new box(a: 1)), default])) == nil, mid.Keep<small, mid.fmtꓸStringerΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>(slice<small>([4])));
    var (name, join, last) = mid.Funcs<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Hour);
    fmt.Println(name(time.Second), join(time.Hour, 1));
    var (ᴛ5, ᴛ6) = last([4, 5]);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(lib.DotSize<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(time.March), lib.DotSize<small, lib.fmtꓸStringerΔshapeDyn<small>>((small)1), lib.From<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(7), lib.RenamedSize<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(time.May), lib.RenamedSize<small, lib.fmtꓸStringerΔshapeDyn<small>>((small)2));
}

} // end main_package
