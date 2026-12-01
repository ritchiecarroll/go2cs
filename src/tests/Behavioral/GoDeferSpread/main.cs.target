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
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3), c, (@string)"a", xs.ꓸꓸꓸ);
    fmt.Println("go spread:", ᐸꟷ(c), ᐸꟷ(c));

    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3), c, (@string)"b", slice<nint>(default).ꓸꓸꓸ);
    fmt.Println("go nil spread:", ᐸꟷ(c), ᐸꟷ(c));

    slice<nint> empty = default;
    goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3), c, (@string)"c", empty.ꓸꓸꓸ);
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
    }))(ᴛ1), ys.ꓸꓸꓸ);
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
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2), (@string)"defer spread:", ss.ꓸꓸꓸ, ref ᒐ);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2), (@string)"defer nil spread:", slice<@string>(default).ꓸꓸꓸ, ref ᒐ);

        var tt = slice<@string>(["x", "y"]);
        defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2), (@string)"defer element write shows:", tt.ꓸꓸꓸ, ref ᒐ);
        tt[0] = "X";
        tt = append(tt, (@string)"z");

        var ints = slice<nint>([4, 5]);
        defer((ᴛ1, ᴛ2) => gshow(ᴛ1, ᴛ2), (@string)"defer generic spread:", ints.ꓸꓸꓸ, ref ᒐ);

        ref var a = ref heap<acc>(new acc(name: "first"), out var Ꮡa);
        var aʗ1 = a;
        defer(ᴛ1 => aʗ1.add(ᴛ1), ints.ꓸꓸꓸ, ref ᒐ);
        a.name = "second";

        var p = Ꮡ(new acc(name: "ptr"));
        var pʗ1 = p;
        defer(ᴛ1 => pʗ1.addp(ᴛ1), ints.ꓸꓸꓸ, ref ᒐ);

        Actionꓸꓸꓸ<@string, @string> f = show;
        var fʗ1 = f;
        defer((ᴛ1, ᴛ2) => fʗ1(ᴛ1, ᴛ2), (@string)"defer func value spread:", ss.ꓸꓸꓸ, ref ᒐ);

        var args = slice<any>([deferˢ, fmtˢ, (nint)1]);
        defer(ᴛ1 => fmt.Println(ᴛ1), args.ꓸꓸꓸ, ref ᒐ);

        defer(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("deferred.func1")] (params ꓸꓸꓸnint xsʗp) => {
            var xs = xsʗp.slice();
            fmt.Println("defer literal spread:", xs);
        }))(ᴛ1), ints.ꓸꓸꓸ, ref ᒐ);

        fmt.Println("deferred body done");
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void main() {
    goroutines();
    deferred();
}

} // end main_package
