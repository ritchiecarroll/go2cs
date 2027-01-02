namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸreflectꓸSelectCase = variadic<reflect_package.SelectCase>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

public delegate (@string, error) Fn(nint _Δp0, params ꓸꓸꓸstring _ʗp);

public static partial @string Name(this Fn f) {
    var (s, _) = f(1, "n");
    return "Fn "u8 + s;
}

public delegate nint H(nint _);

public static partial nint Do(this H h, nint x) { return h(x); }

partial interface Doer {
    nint Do(nint _);
}

public delegate T G<T>(T _);

public static partial T Twice<T>(this G<T> g, T x) { return g(g(x)); }

partial struct S_In /*dyn*/ {
    public nint Z;
}

partial struct S_In2 /*dyn*/ {
    internal nint z;
}

partial struct S {
    public Fn F;
    public H H;
    public Func<nint, nint> U;
    public G<@string> G;
    public S_In In;
    public S_In2 In2;
}

internal static partial void @try(@string n, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(n, "PANIC", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct C /*chan nint*/;
partial struct CR /*<-chan @string*/;
partial struct GC<T> /*chan T*/;
partial struct Pt {
    public nint X;
}

public static nint Len(this C c) { return len(c); }

internal static partial void sel(params ꓸꓸꓸreflectꓸSelectCase casesʗp) {
    var cases = casesʗp.slice();

    var casesʗ1 = cases;
    @try("select", [GoFunc("sel.func1")] () => {
        var (i, v, ok) = reflect.Select(casesʗ1);
        if (v.IsValid()) {
            fmt.Println(i, v, v.Type(), ok);
        } else {
            fmt.Println(i, ok);
        }
    });
}

internal static partial void selects() {
    [GoFunc("selects.func1")] reflect.SelectCase rc(any cΔ1) => new reflect.SelectCase(Dir: reflect.SelectRecv, Chan: reflect.ValueOf(cΔ1));
    [GoFunc("selects.func2")] reflect.SelectCase sd(any cΔ2, any v) => new reflect.SelectCase(Dir: reflect.SelectSend, Chan: reflect.ValueOf(cΔ2), Send: reflect.ValueOf(v));
    var def = new reflect.SelectCase(Dir: reflect.SelectDefault);
    var c = new C(2);
    sel(rc(c), def);
    c.ᐸꟷ(4);
    sel(rc(c), def);
    sel(def, sd(c, (nint)7));
    fmt.Println(c.Len(), ᐸꟷ<nint>(c));
    sel(sd(c, (nint)8));
    sel(rc(c));
    close<nint>(c);
    sel(rc(c));
    sel(sd(c, (nint)8));
    var s = new channel<@string>(1);
    s.ᐸꟷ("x");
    sel(rc((CR)s), rc((C)default));
    sel(rc((C)default), sd((C)default, (nint)1), def);
    var g = new GC<Pt>(1);
    sel(sd(g, new Pt(3)));
    sel(rc(g));
    var u = new C(0);
    var uʗ1 = u;
    goǃ([GoFunc("selects.func3")] () => {
        uʗ1.ᐸꟷ(11);
    });
    sel(rc((C)default), rc(u));
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    var sdʗ1 = sd;
    var uʗ2 = u;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("selects.func4")] () => {
        sel(sdʗ1(uʗ2, (nint)12));
        doneʗ1.ᐸꟷ(true);
    });
    nint x = ᐸꟷ<nint>(u);
    ᐸꟷ(done);
    fmt.Println(x);
    var p = new channel<nint>(1);
    p.ᐸꟷ(1);
    sel(rc(p));
}

internal partial struct main_i /*dyn*/ {
    public nint A;
}

internal static void main() { GoFrame ᒐ = default; try {
    defer(selects, ref ᒐ);
    var inc = [GoFunc("main.func1")] (slice<reflect.Value> a) => slice<reflect.Value>([reflect.ValueOf((nint)a[0].Int() + 1)]);
    @try("pkg", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        var t = reflect.TypeOf(new S());
        foreach (var i in range(t.NumField())) {
            fmt.Printf("%s %q %q %v\n"u8, t.Field(i).Name, t.Field(i).Type.PkgPath(), t.Field(i).Type.Name(), t.Field(i).Type);
        }
        fmt.Printf("%q %q\n"u8, reflect.TypeOf(new main_i()).PkgPath(), reflect.TypeOf(slice<S>([])).PkgPath());
    });
    var incʗ1 = inc;
    @try("H", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        var v = reflect.MakeFunc(reflect.TypeFor<H>(), incʗ1);
        fmt.Println(v.Type(), v.NumMethod());
        fmt.Println(v.Interface()._ᶠ<H>()(1));
    });
    var incʗ2 = inc;
    @try("H2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        var v = reflect.MakeFunc(reflect.TypeFor<H>(), incʗ2);
        fmt.Println(v.Interface()._<Doer>().Do(4), v.Method(0).Call(slice<reflect.Value>([reflect.ValueOf((nint)7)]))[0]);
    });
    var incʗ3 = inc;
    @try("H3", [GoFunc("main.func5")] () => {
        var v = reflect.MakeFunc(reflect.TypeFor<H>(), incʗ3);
        fmt.Println(v.Call(slice<reflect.Value>([reflect.ValueOf((nint)7)]))[0]);
        fmt.Printf("%T\n"u8, v.Interface());
    });
    @try("Fn", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => {
        var v = reflect.MakeFunc(reflect.TypeFor<Fn>(), [GoFunc("main.func6.1")] (slice<reflect.Value> a) => {
            var evalᴛ1 = a[1].Len();
            return slice<reflect.Value>([reflect.ValueOf(fmt.Sprint(a[0], a[1], evalᴛ1)), reflect.Zero(reflect.TypeFor<error>())]);
        });
        var f = v.Interface()._ᶠ<Fn>();
        var (ᴛ1, ᴛ2) = f(3, "a", "b");
        fmt.Println(ᴛ1, ᴛ2);
        fmt.Println(f.Name());
    });
    @try("G", [GoFunc("main.func7")] () => {
        var v = reflect.MakeFunc(reflect.TypeFor<G<@string>>(), [GoFunc("main.func7.1")] (slice<reflect.Value> a) => slice<reflect.Value>([reflect.ValueOf(a[0].String() + "!")]));
        fmt.Println(v.Interface()._ᶠ<G<@string>>().Twice((@string)"x"), v.Type());
    });
    var incʗ4 = inc;
    @try("set", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
        ref var s = ref heap(new S(), out var Ꮡs);
        var v = reflect.ValueOf(Ꮡs).Elem();
        foreach (var (_, i) in range(slice<nint>([1, 2]))) {
            v.Field(i).Set(reflect.MakeFunc(v.Field(i).Type(), incʗ4));
        }
        fmt.Println(Ꮡs.Value.H(1), Ꮡs.Value.H.Do(2), Ꮡs.Value.U(3));
        v.Field(3).Set(reflect.MakeFunc(v.Field(3).Type(), [GoFunc("main.func8.1")] (slice<reflect.Value> a) => a));
        fmt.Println(Ꮡs.Value.G.Twice((@string)"q"));
    });
    var incʗ5 = inc;
    @try("u", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => {
        fmt.Println(reflect.MakeFunc(reflect.TypeFor<Func<nint, nint>>(), incʗ5).Interface()._ᶠ<Func<nint, nint>>()(5));
        fmt.Println(reflect.MakeFunc(reflect.TypeFor<Func<nint, nint>>(), incʗ5).Convert(reflect.TypeFor<H>()).Interface()._ᶠ<H>().Do(5));
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
