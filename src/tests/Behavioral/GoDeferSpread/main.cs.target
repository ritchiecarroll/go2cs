namespace go;

using fmt = fmt_package;
using strings = strings_package;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static void sum(channel<nint> c, @string label, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    c.ᐸꟷ(t);
    c.ᐸꟷ(len(xs));
    _ = label;
}

internal static void show(@string prefix, params ꓸꓸꓸstring ssʗp) {
    var ss = ssʗp.slice();

    fmt.Println(prefix, len(ss), strings.Join(ss, ","));
}

internal static void gshow<T>(@string prefix, params variadic<T> xsʗp) {
    var xs = xsʗp.slice();

    fmt.Println(prefix, len(xs), xs);
}

partial struct acc {
    internal @string name;
}

internal static void add(this acc a, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    fmt.Println("value method", a.name, t);
}

internal static void addp(this ref acc a, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    fmt.Println("pointer method", a.name, len(xs));
}

internal static partial void goroutines() {
    var c = new channel<nint>(0);
    var xs = slice<nint>([10, 20, 30]);
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"a", xs);
    fmt.Println("go spread:", ᐸꟷ(c), ᐸꟷ(c));

    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"b", slice<nint>(default));
    fmt.Println("go nil spread:", ᐸꟷ(c), ᐸꟷ(c));

    slice<nint> empty = default;
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"c", empty);
    fmt.Println("go empty spread:", ᐸꟷ(c), ᐸꟷ(c));

    var ys = slice<nint>([1, 2]);
    var start = new channel<EmptyStruct>(0);
    var done = new channel<EmptyStruct>(0);
    var doneʗ1 = done;
    var startʗ1 = start;
    goǃ(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("goroutines.func1")] (params ꓸꓸꓸnint xsΔ1ʗp) => {
        var xsΔ1 = xsΔ1ʗp.slice();
        ᐸꟷ(startʗ1);
        fmt.Println("go literal spread:", len(xsΔ1), xsΔ1);
        close(doneʗ1);
    }))(ᴛ1.ꓸꓸꓸ), ys);
    ys = append(ys, (nint)3);
    close(start);
    ᐸꟷ(done);
    _ = ys;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object deferˢ = (@string)"defer"u8;
private static readonly object fmtˢ = (@string)"fmt"u8;

internal static void deferred() {
    GoFrame ᒐ = default;
    try {
        var ss = slice<@string>(["a", "b"]);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer spread:", ss, ref ᒐ);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer nil spread:", slice<@string>(default), ref ᒐ);

        var tt = slice<@string>(["x", "y"]);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer element write shows:", tt, ref ᒐ);
        tt[0] = "X";
        tt = append(tt, (@string)"z");

        var ints = slice<nint>([4, 5]);
        defer((ᴛ1, ᴛ2) => gshow(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer generic spread:", ints, ref ᒐ);

        ref var a = ref heap<acc>(new acc(name: "first"), out var Ꮡa);
        var aʗ1 = a;
        defer(ᴛ1 => aʗ1.add(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);
        a.name = "second";

        var p = Ꮡ(new acc(name: "ptr"));
        var pʗ1 = p;
        defer(ᴛ1 => pʗ1.addp(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);

        Actionꓸꓸꓸ<@string, @string> f = show;
        var fʗ1 = f;
        defer((ᴛ1, ᴛ2) => fʗ1(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer func value spread:", ss, ref ᒐ);

        var args = slice<any>([deferˢ, fmtˢ, (nint)1]);
        defer(ᴛ1 => fmt.Println(ᴛ1.ꓸꓸꓸ), args, ref ᒐ);

        defer(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("deferred.func1")] (params ꓸꓸꓸnint xsʗp) => {
            var xs = xsʗp.slice();
            fmt.Println("defer literal spread:", xs);
        }))(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);

        fmt.Println("deferred body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void report(this acc a, channel<@string> c, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    c.ᐸꟷ(fmt.Sprint(a.name, " ", len(xs)));
}

partial struct holder {
    internal slice<acc> @as;
    internal map<@string, acc> m;
    internal slice<ж<acc>> ps;
}

internal static acc mk(@string label) {
    fmt.Println("receiver call evaluated:", label);
    return new acc(name: label);
}

internal static Actionꓸꓸꓸ<@string, @string> getf(@string label) {
    fmt.Println("callee call evaluated:", label);
    return show;
}

internal static Actionꓸꓸꓸ<channel<@string>, @string> getw(@string label) {
    fmt.Println("callee call evaluated:", label);
    return [GoFunc("getw.func1")] (channel<@string> c, params ꓸꓸꓸstring ssʗp) => {
        var ss = ssʗp.sslice();
        c.ᐸꟷ(fmt.Sprint("go callee call: ", len(ss)));
    };
}

internal static void deferredOperands() {
    GoFrame ᒐ = default;
    try {
        var xs = slice<nint>([1, 2]);
        var ss = slice<@string>(["p", "q"]);
        ref var h = ref heap<holder>(new holder(@as: [new("as1")], m: new map<@string, acc>{["k"] = new("m1")}, ps: [Ꮡ(new acc(name: "ps1"))]), out var Ꮡh);
        var hʗ1 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ1.@as[0], xs, ref ᒐ);
        h.@as[0] = new acc("as2");
        var hʗ2 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ2.m["k"], xs, ref ᒐ);
        h.m["k"] = new acc("m2");
        var hʗ3 = h;
        defer((ᴛ0, ᴛ1) => ᴛ0.addp(ᴛ1.ꓸꓸꓸ), hʗ3.ps[0], xs, ref ᒐ);
        h.ps[0] = Ꮡ(new acc(name: "ps2"));
        defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), mk("defer"), xs, ref ᒐ);
        defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getf("defer spread"), (@string)"defer callee call spread:", ss, ref ᒐ);
        defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), getf("defer"), (@string)"defer callee call:", (@string)"a", (@string)"b", (@string)"c", ref ᒐ);
        fmt.Println("deferred operands body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goOperands() {
    var xs = slice<nint>([1, 2, 3]);
    var ss = slice<@string>(["p", "q"]);
    var c = new channel<@string>(0);
    var @as = slice<acc>([new("as1")]);
    var asʗ1 = @as;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), asʗ1[0], c, xs);
    @as[0] = new acc("as2");
    fmt.Println("go element receiver:", ᐸꟷ(c));

    var m = new map<@string, acc>{["k"] = new("m1")};
    var mʗ1 = m;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), mʗ1["k"], c, xs);
    m["k"] = new acc("m2");
    fmt.Println("go map receiver:", ᐸꟷ(c));

    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), mk("go"), c, xs);
    fmt.Println("after go call receiver");
    fmt.Println("go call receiver:", ᐸꟷ(c));

    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getw("go spread"), c, ss);
    fmt.Println("after go callee call");
    fmt.Println(ᐸꟷ(c));
}

internal static void main() {
    goroutines();
    deferred();
    deferredOperands();
    goOperands();
}

} // end main_package
