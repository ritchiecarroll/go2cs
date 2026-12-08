namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

public partial struct pair {
    public nint A;
    internal @string b;
}

partial class P /*ж<pair>*/;

partial struct P2 /*P*/;

partial struct P3 /*P2*/;

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%s: %s\n"u8, name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var p = ref heap<pair>(new pair(A: 3, b: "x"), out var Ꮡp);
    var pp = Ꮡp;

    @try("1 P2(nil) in any", [GoFunc("main.func1")] () => {
        P2 n2 = default;
        any v = (n2 ?? (P2)nil);
        var (q, ok) = v._<P2>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil);
    });
    var ppʗ1 = pp;
    @try("2 P2 over a live pointer, field write", [GoFunc("main.func2")] () => {
        var q = new P2(ppʗ1);
        q.A = 4;
        return fmt.Sprint(q != nil, " ", (ж<pair>)(q) == ppʗ1, " ", Ꮡp.Value.A);
    });
    var ppʗ2 = pp;
    @try("3 conversions between P and P2", [GoFunc("main.func3")] () => {
        P np = ppʗ2;
        var q = (P2)np;
        var back = (P)q;
        return fmt.Sprint(back == np, " ", (ж<pair>)(back) == ppʗ2);
    });
    var ppʗ3 = pp;
    @try("4 P3 (depth 2) over a live pointer", [GoFunc("main.func4")] () => {
        var r = (P3)new P2(ppʗ3);
        r.A = 5;
        any v = (r ?? (P3)nil);
        var (_, ok) = v._<P3>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (ж<pair>)(r) == ppʗ3, " ", Ꮡp.Value.A);
    });
    @try("5 nil P2 and P3 compare nil", [GoFunc("main.func5")] () => {
        P2 n2 = default;
        P3 n3 = default;
        return fmt.Sprint(n2 == nil, " ", n3 == nil, " ", ((P)n2) == nil);
    });
    var ppʗ4 = pp;
    @try("6 reflect kind and elem", [GoFunc("main.func6")] () => {
        var t = reflect.TypeOf(new P2(ppʗ4));
        return fmt.Sprint(t.Kind(), " ", t.Elem().Name(), " ", reflect.ValueOf(new P2(ppʗ4)).Elem().Field(0).Int());
    });
}

} // end main_package
