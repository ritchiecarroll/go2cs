namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = ForeignValueTypeConstraint.lib_package;
using hand = ForeignValueTypeConstraint.lib.hand_package;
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

internal static nint Extra(this small s) { return (nint)s * 2; }

partial struct count /*num:nint*/;

internal static @string String(this count c) { return fmt.Sprint("count", (nint)c); }

partial struct opt {
    internal bool set;
}

internal static @string String(this ж<opt> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return fmt.Sprint("opt", Ꮡo != nil && o.set);
}

partial interface text :
    fmt.Stringer
{
    nint Extra();
}

internal partial interface here_S /*dyn*/ {
    @string String();
}

internal static partial @string here<S, SΔhere_S>(S s)
    where SΔhere_S : struct, here_SΔshape<S>
{ return lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()); }

internal static partial void handed() {
    fmt.Println(hand.Pointer<box>(new box(a: 1)), hand.Pointer<opt>(new opt(true)), hand.Nil<opt>());
    var (joined, last) = hand.Pointers<box, hand.Pointers_PTΔshapeDyn<ж<box>, box>, lib.fmtꓸStringerΔshapeDyn<ж<box>>>(new box(a: 1), new box(a: 2, c: 3));
    fmt.Println(joined, last.c);
    fmt.Println(hand.Written((small)3), hand.Written<hand.Written_S>(new time_DurationᴠWritten_S(time.Second)), hand.Written<hand.Written_S>(fmt_StringerᴠWritten_S.ᐧFrom(((fmt.Stringer)((small)4)))));
    fmt.Println(hand.Local<small, hand.stringishΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>((small)3), hand.Local<time.Duration, hand.stringishΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second), hand.Wide((small)4));
    fmt.Println(hand.Number<count, hand.Number_SΔshapeDyn<count>>((count)6));
    fmt.Println(hand.Back<small, hand.stringishΔshapeDyn<small>, lib.fmtꓸStringerΔshapeDyn<small>>(slice<small>([1, 2])) + 1, hand.Back<time.Duration, hand.stringishΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(slice<time.Duration>([1, 2])) + 1);
    fmt.Println(hand.Value<small, hand.stringishΔshapeDyn<small>>()(2), hand.Value<time.Duration, hand.stringishΔshapeDyn<time.Duration>>()(2));
    fmt.Println(new hand.Holder<small>(V: 7).Name(), new hand.Holder<time.Duration>(V: 7).Name(), here<small, here_SΔshapeOf<small>>((small)8), here<time.Duration, timeꓸDurationᴠhere_SΔshape>(time.Hour));
    text t = ((small)9);
    fmt.Println(hand.Written<hand.Written_S>(textᴠWritten_S.ᐧFrom(t)), hand.Local<text, hand.stringishΔshapeDyn<text>, lib.fmtꓸStringerΔshapeDyn<text>>(t), hand.Wide<hand.wide>(textᴠwide.ᐧFrom(t)), hand.Back<text, hand.stringishΔshapeDyn<text>, lib.fmtꓸStringerΔshapeDyn<text>>(slice<text>([t, default])).Extra(), hand.Back<fmt.Stringer, hand.stringishΔshapeDyn<fmt.Stringer>, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(slice<fmt.Stringer>([t, default])));
    fmt.Println(lib.Describe(t), lib.Join<text, lib.fmtꓸStringerΔshapeDyn<text>>(slice<text>([t, ((small)10)])), lib.Pick(false, t, (text)(default)) == nil, lib.Kind(t));
}

} // end main_package
