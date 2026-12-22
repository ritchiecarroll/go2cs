namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;
using lib = ForeignValueSlice.lib_package;
using mid = ForeignValueSlice.mid_package;
using ForeignValueSlice;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct P {
    internal nint n;
}

public static @string String(this ref P p) { return fmt.Sprint("P", p.n); }

partial struct V {
    internal nint n;
}

public static @string String(this V v) { return fmt.Sprint("V", v.n); }

public delegate nint H(nint _);

public static partial nint Serve(this H h, nint v) { return h(v) * 10; }

public delegate @string Text(nint _);

public static partial @string String(this Text t) { return t(3); }

public delegate nint Double(nint _);

public static partial nint Map(this Double d, nint v) { return d(v); }

internal static partial @string apply(Func<time.Duration, @string> f, time.Duration d) { return f(d); }

internal static slice<@string> /*out*/ each<T>(slice<T> xs, Func<T, @string> f) {
    slice<@string> @out = default;

    foreach (var (_, x) in range(xs)) {
        @out = append(@out, f(x));
    }
    return @out;
}

internal static map<@string, Func<time.Duration, @string>> table = new map<@string, Func<time.Duration, @string>>{["show"] = global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0))), ["lit"] = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] (time.Duration d) => lib.Lit<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(d, d)};

internal static Func<time.Month, time.Month> get() { return global::go.golib.GoFuncValue.Of<Func<time.Month, time.Month>>("ForeignValueSlice/lib.Same[time.Month]", [GoWrapper("Same[...]", "ForeignValueSlice/lib")] (time.Month ᴛ0) => lib.Same<fmt.Stringer>(new time_MonthᴠStringer(ᴛ0))._<time.Month>()); }

internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println(lib.Lit<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second, time.Minute), lib.Lit<ж<P>, lib.fmtꓸStringerΔshapeDyn<ж<P>>>(Ꮡ(new P(1)), Ꮡ(new P(2))), lib.Lit<V, lib.fmtꓸStringerΔshapeDyn<V>>(new V(1), new V(2)));
    fmt.Println(lib.Outer<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second), lib.OuterTwo<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(time.March), lib.Outer<ж<P>, lib.fmtꓸStringerΔshapeDyn<ж<P>>>(Ꮡ(new P(3))));
    fmt.Println(lib.Zeros(time.Second, 2), lib.Zeros(new V(4), 2));
    fmt.Println(lib.Switch(time.Second), lib.Switch(new V(4)));
    fmt.Println(lib.Inline<time.Duration, lib.Inline_SΔshapeDyn<time.Duration>>(time.Second, time.Second), lib.Inline<time.Duration, lib.Inline_SΔshapeDyn<time.Duration>>(time.Second, time.Minute), lib.Inline<V, lib.Inline_SΔshapeDyn<V>>(new V(1), new V(1)));
    fmt.Println(lib.Nested(time.Second), lib.Nested(Ꮡ(new P(1))));

    fmt.Println(apply(global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0))), time.Second), apply(global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0))), time.Minute));
    fmt.Println(each<time.Month>(slice<time.Month>([time.May, time.June]), global::go.golib.GoFuncValue.Of<Func<time.Month, @string>>("ForeignValueSlice/lib.Show[time.Month]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Month ᴛ0) => lib.Show<fmt.Stringer>(new time_MonthᴠStringer(ᴛ0)))), each<time.Month>(slice<time.Month>([time.May]), global::go.golib.GoFuncValue.Of<Func<time.Month, @string>>("ForeignValueSlice/lib.Show[time.Month]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Month ᴛ0) => lib.Show<fmt.Stringer>(new time_MonthᴠStringer(ᴛ0)))));
    fmt.Println(table["show"](time.Hour), table["lit"](time.Hour), get()(time.April));
    Func<time.Month, time.Month, (time.Month, @string)> two = global::go.golib.GoFuncValue.Of<Func<time.Month, time.Month, (time.Month, @string)>>("ForeignValueSlice/lib.Two[time.Month]", [GoWrapper("Two[...]", "ForeignValueSlice/lib")] (time.Month ᴛ0, time.Month ᴛ1) => (lib.Two<fmt.Stringer>(new time_MonthᴠStringer(ᴛ0), new time_MonthᴠStringer(ᴛ1)) switch { var ᴛr => (ᴛr.Item1._<time.Month>(), ᴛr.Item2) }));
    var (m, s) = two(time.May, time.June);
    fmt.Println(m, s);
    var j = global::go.golib.GoFuncValue.Of<Func<slice<time.Month>, @string>>("ForeignValueSlice/lib.Join[time.Month]", [GoWrapper("Join[...]", "ForeignValueSlice/lib")] (slice<time.Month> ᴛ0) => lib.Join<fmt.Stringer>(builtin.widen<time.Month, fmt.Stringer>(ᴛ0, elemᴛ0 => new time_MonthᴠStringer(elemᴛ0))));
    fmt.Println(j([1, 2]), j(default));
    Funcꓸꓸꓸ<@string, time.Month, @string> many = global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<@string, time.Month, @string>>("ForeignValueSlice/lib.Many[time.Month]", [GoWrapper("Many[...]", "ForeignValueSlice/lib")] (@string ᴛ0, variadic<time.Month> ᴛ1) => lib.Many<fmt.Stringer>(ᴛ0, builtin.widen<time.Month, fmt.Stringer>(ᴛ1.slice(), elemᴛ1 => new time_MonthᴠStringer(elemᴛ1)).ꓸꓸꓸ));
    fmt.Println(many(","), many(",", 3, 4), many(";"u8, slice<time.Month>([5, 6]).ꓸꓸꓸ));
    var @do = global::go.golib.GoFuncValue.Of<Action<time.Duration>>("ForeignValueSlice/lib.Do[time.Duration]", [GoWrapper("Do[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Do<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));
    @do(time.Second);
    funcTypes();
    containers();
    values();
    var doʗ1 = @do;
    defer(doʗ1, time.Minute, ref ᒐ);
    fmt.Printf("%T %T\n"u8, (@do).OrTypedNilFunc(), (two).OrTypedNilFunc());
    var a = global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));
    var b = global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));
    fmt.Println(reflect.ValueOf((a).OrTypedNilFunc()).Pointer() == reflect.ValueOf((b).OrTypedNilFunc()).Pointer(), reflect.TypeOf((a).OrTypedNilFunc()));
    var @out = lib.Outer<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>;
    var lit = lib.Lit<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>;
    fmt.Println(@out(time.Second), lit(time.Second, time.Hour));
    var r = global::go.golib.GoFuncValue.Of<Func<H, nint, nint>>("ForeignValueSlice/lib.Run[ForeignValueSlice.H]", [GoWrapper("Run[...]", "ForeignValueSlice/lib")] (H ᴛ0, nint ᴛ1) => lib.Run<lib.Server>(new HᴠServer(ᴛ0), ᴛ1));

    fmt.Println(r([GoFunc("main.func1")] (nint v) => v + 1, 2), lib.Run<lib.Server>(new lib_HandlerFuncᴠServer(new lib.HandlerFunc([GoFunc("main.func2")] (nint v) => v + 1)), 2));

    fmt.Println(lib.RunAll<H, HᴠlibꓸServerΔshape>(2, new H([GoFunc("main.func3")] (nint v) => v + 1)), lib.RunAll<lib.HandlerFunc, libꓸHandlerFuncᴠlibꓸServerΔshape>(2, new lib.HandlerFunc([GoFunc("main.func4")] (nint v) => v + 1)));
    var fv = lib.Show<V>;
    var fp = global::go.golib.GoFuncValue.Of<Func<ж<P>, @string>>("ForeignValueSlice/lib.Show[*ForeignValueSlice.P]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (ж<P> ᴛ0) => lib.Show<PжStringerᴾ>(ᴛ0));
    fmt.Println(fv(new V(7)), fp(Ꮡ(new P(8))));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void funcTypes() {
    var t = new Text([GoFunc("funcTypes.func1")] (nint n) => fmt.Sprint("t", n));
    fmt.Println(lib.Names<Text, TextᴠlibꓸfmtꓸStringerΔshape>(t), lib.Names<mid.Name, midꓸNameᴠlibꓸfmtꓸStringerΔshape>(new mid.Name([GoFunc("funcTypes.func2")] () => "x")));
    fmt.Println(mid.Of("q"), mid.Pass<time.Duration, mid.Pass_SΔshapeDyn<time.Duration>, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Minute), mid.Pass<Text, TextᴠmidꓸPass_SΔshape, TextᴠlibꓸfmtꓸStringerΔshape>(t), mid.Value()(time.Hour));
    fmt.Println(lib.MapAll<Double, nint, DoubleᴠlibꓸMapperΔshape>(new Double([GoFunc("funcTypes.func3")] (nint v) => v * 2), slice<nint>([1, 2])));
    fmt.Println(lib.MapAll<lib.MapFunc<@string>, @string, libꓸMapFuncᴠlibꓸMapperΔshape<@string>>(new lib.MapFunc<@string>([GoFunc("funcTypes.func4")] (@string v) => v + "!"u8), slice<@string>(["a"])));
    fmt.Println(lib.Local<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second, time.Minute), lib.Local<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(), lib.Local<Text, TextᴠlibꓸfmtꓸStringerΔshape>(t));
    Funcꓸꓸꓸ<Text, nint> f = lib.Local<Text, TextᴠlibꓸfmtꓸStringerΔshape>;
    fmt.Println(f(t, t));
}

internal static void containers() {
    fmt.Println(lib.Printed<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second), lib.Printed<V, lib.KeyedΔshapeDyn<V>>(new V(1)), lib.Printed<mid.Level, lib.KeyedΔshapeDyn<mid.Level>>((mid.Level)2));
    var (ᴛ1, ᴛ2) = lib.Cleared<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.Sent<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second), lib.Sent<V, lib.fmtꓸStringerΔshapeDyn<V>>(new V(2)), lib.Sent<Text, TextᴠlibꓸfmtꓸStringerΔshape>(new Text([GoFunc("containers.func1")] (nint n) => fmt.Sprint("t", n))));
    fmt.Println(lib.Wrapped<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second), lib.Wrapped<V, lib.fmtꓸStringerΔshapeDyn<V>>(new V(3)), lib.Indexed<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second), lib.Indexed<mid.Level, lib.KeyedΔshapeDyn<mid.Level>>((mid.Level)4));
    fmt.Println(mid.Twice<time.Duration, mid.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second), mid.Twice<mid.Level, mid.fmtꓸStringerΔshapeOf<mid.Level>>((mid.Level)5));
}

internal static Func<time.Duration, @string> topShow = global::go.golib.GoFuncValue.Of<Func<time.Duration, @string>>("ForeignValueSlice/lib.Show[time.Duration]", [GoWrapper("Show[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Show<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));

internal static partial void values() {
    fmt.Println(topShow(time.Second), mid.ShowDur(time.Minute), mid.ShowLevel(3));
    fmt.Println(mid.Table["show"](time.Second), mid.Table["print"](time.Second));
    fmt.Println(each<mid.Level>(slice<mid.Level>([1, 2]), lib.Show<mid.Level>), apply(mid.ShowDur, time.Hour));
    fmt.Println(level(lib.Same<mid.Level>, 6));
    var label = ((Func<lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>, @string>)(global::go.ForeignValueSlice.libᴛNamed.Label));
    var put = ((Action<ж<lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>>, time.Duration>)(global::go.ForeignValueSlice.libᴛNamed.Put));
    ref var n = ref heap<lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>>(new lib.Named<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(V: 1), out var Ꮡn);
    put(Ꮡn, time.Minute);
    fmt.Println(label(n), n.Label(), ((Func<lib.Named<mid.Level, lib.fmtꓸStringerΔshapeDyn<mid.Level>>, @string>)(global::go.ForeignValueSlice.libᴛNamed.Label))(new lib.Named<mid.Level, lib.fmtꓸStringerΔshapeDyn<mid.Level>>(V: 7)));
}

internal static partial mid.Level level(Func<mid.Level, mid.Level> f, mid.Level l) { return f(l); }

} // end main_package
