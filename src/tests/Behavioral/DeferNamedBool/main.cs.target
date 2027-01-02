global using alias = bool;

namespace go;

using fmt = fmt_package;
using ꓸꓸꓸflag = variadic<main_package.flag>;

partial class main_package {

partial struct flag /*bool*/;

partial struct name /*@string*/;

internal const bool on = true;

internal static flag typed => true;

partial struct sw {
}

internal static void set(this sw _, flag f) { fmt.Println("set", f); }

internal static void many(this ref sw _, params ꓸꓸꓸflag vʗp) {
    var v = vʗp.slice();

    fmt.Println("many", v);
}

internal static void two(this sw _, flag f, bool b) { fmt.Println("two", f, b); }
internal static void al(this sw _, alias a, name s) { fmt.Println("al", a, s); }

internal static void ptr(this sw _, ж<flag> Ꮡf, flag g) {
    ref var f = ref Ꮡf.DerefOrNull();

    fmt.Println("ptr", f, g);
}

internal static (nint, error) ret(this sw _, flag f) {
    fmt.Println("ret", f);
    return (0, default);
}

internal static void plain(flag f) { fmt.Println("plain", f); }
internal static void gen<T>(T v)
    where T : /* ~bool */ new()
{ fmt.Printf("%T %v\n"u8, v, v); }

partial struct gate {
    internal flag f;
}

internal static void set(this ref gate g, flag f) {
    g.f = f;
    fmt.Println("gate", f);
}

partial interface setter {
    void set(flag f);
}

internal static partial void work(@string s, nint n, flag t) { GoFrame ᒐ = default; try {
    ref var x = ref heap<sw>(new sw(), out var Ꮡx);
    setter i = x;
    ref var f = ref heap<flag>(t, out var Ꮡf);
    var xʗ2 = x;
    
    var xʗ1 = x;
    var fn = [GoWrapper("sw.set-fm")] (flag p1) => xʗ2.set(p1);
    var g = Ꮡ(new gate());
    var gʗ1 = g;
    defer(gʗ1.set, (flag)(false), ref ᒐ);
    var gʗ2 = g;
    defer(gʗ2.set, (flag)(n > 1), ref ᒐ);
    var gʗ3 = g;
    defer(gʗ3.set, (flag)((flag)((bool)!on  ||  (bool)(n == 0))), ref ᒐ);
    var xʗ3 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ3, (bool)on, ref ᒐ);
    var xʗ4 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ4, !on, ref ᒐ);
    var xʗ5 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ5, typed, ref ᒐ);
    var xʗ6 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ6, t, ref ᒐ);
    var xʗ7 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ7, ((flag)(!(bool)t)), ref ᒐ);
    var xʗ8 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ8, ((flag)((bool)(s == "a"u8)  &&  (bool)(n > 1))), ref ᒐ);
    var xʗ9 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ9, ((flag)((bool)(s == "a"u8)  ||  (bool)t)), ref ᒐ);
    var xʗ10 = x;
    defer((ᴛ0, ᴛ1) => ᴛ0.set(ᴛ1), xʗ10, (n < 0), ref ᒐ);
    defer(ᴛ1 => Ꮡx.Value.many(true, false, ᴛ1), t, ref ᒐ);
    defer(() => Ꮡx.Value.many(), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.two(ᴛ1, ᴛ2), Ꮡx.Value, (bool)true, n == 1, ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.al(ᴛ1, ᴛ2), Ꮡx.Value, n == 1, (name)((@string)("a" + "b" + "c")), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.ptr(ᴛ1, ᴛ2), Ꮡx.Value, Ꮡf, n != 1, ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.ret(ᴛ1), Ꮡx.Value, (bool)false, ref ᒐ);
    var iʗ1 = i;
    defer(iʗ1.set, (flag)(true), ref ᒐ);
    var fnʗ1 = fn;
    defer(fnʗ1, (flag)(n == 3), ref ᒐ);
    defer(plain, (flag)((flag)(!(bool)(n > 3))), ref ᒐ);
    defer(() => gen<flag>(true), ref ᒐ);
    defer(gen, t, ref ᒐ);
    defer([GoFunc("work.func1")] (flag fΔ1, name sΔ1) => {
        fmt.Println(fΔ1, sΔ1);
    }, (flag)(n > 1), (name)((@string)("a" + ("b" + "c"))), ref ᒐ);
    f = ((flag)(!(bool)f));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    labels();
    basics();
    work("a", 2, true);
    var c = new channel<flag>(0);
    var cʗ1 = c;
    goǃ([GoFunc("main.func1")] (flag f) => {
        cʗ1.ᐸꟷ(f);
    }, (flag)(1 < 2));
    fmt.Println(ᐸꟷ(c));
    var cʗ2 = c;
    [GoFunc("main.func2")] void send(flag f) {
        cʗ2.ᐸꟷ(f);
    }
    var sendʗ1 = send;
    goǃ(sendʗ1, (flag)(false));
    fmt.Println(ᐸꟷ(c));
}

} // end main_package
