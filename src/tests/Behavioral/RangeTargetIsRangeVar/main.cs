namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct s {
    internal nint f;
}

internal static bool view(slice<byte> b) {
    @string s = (@string)b;
    foreach (var (_, vᴛ1) in range(slice<byte>("xyz"u8))) {
        b[0] = vᴛ1;

    }
    return s == "abc"u8;
}

internal static nint /*n*/ hoist(slice<byte> bΔ1, slice<slice<byte>> more) {
    nint n = default;

    if (((sstring)bΔ1) == "abc"u8) {
        n++;
    }
    foreach (var (_, vᴛ1) in range(more)) {
        bΔ1 = vᴛ1;

        if (((sstring)bΔ1) == "def"u8) {
            n += 10;
        }
        if (((sstring)bΔ1) == "abc"u8) {
            n += 100;
        }
    }
    return n;
}

internal static nint /*n*/ hoist2(slice<byte> b) {
    nint n = default;

    foreach (var (_, vᴛ1) in range(slice<byte>("abz"u8))) {
        b[0] = vᴛ1;

        if (((sstring)b) == "abc"u8) {
            n++;
        }
        if (((sstring)b) == "bbc"u8) {
            n += 10;
        }
    }
    return n;
}

internal static partial void main() {
    foreach (var iᴛ1 in range(2)) {
        var i = iᴛ1;
        foreach (var iᴛ2 in range(3)) {
            i = iᴛ2;
        }
        fmt.Println("a", i);
    }
    var (xs, ys) = (slice<nint>([1, 2]), slice<nint>([7, 8, 9]));
    foreach (var (_, vᴛ1) in range(xs)) {
        var n = vᴛ1;

        nint x = default;
        foreach (var (iᴛ3, vᴛ2) in range(ys)) {
            x = iᴛ3;
            n = vᴛ2;

        }
        fmt.Println("b", x, n);
    }
    foreach (var (iᴛ4, vᴛ3) in range(xs)) {
        var i = iᴛ4;
        var n = vᴛ3;

        foreach (var (iᴛ5, vᴛ4) in range(ys)) {
            i = iᴛ5;
            n = vᴛ4;

            if (i == 1) {
                break;
            }
        }
        fmt.Println("c", i, n);
    }
    foreach (var (kᴛ1, vᴛ5) in new map<@string, nint>{["a"] = 1}) {
        var k = kᴛ1;
        var v = vᴛ5;

        foreach (var (kᴛ2, vᴛ6) in new map<@string, nint>{["z"] = 26}) {
            k = kᴛ2;
            v = vᴛ6;

        }
        fmt.Println("d", k, v);
    }
    foreach (var (iᴛ6, rᴛ1) in (@string)"ab") {
        var i = iᴛ6;
        var r = rᴛ1;

        foreach (var (iᴛ7, rᴛ2) in (@string)"xyz") {
            i = iᴛ7;
            r = rᴛ2;

        }
        fmt.Println("e", i, r);
    }
    foreach (var (_, vᴛ7) in range(slice<s>([new(1), new(2)]))) {
        var v = vᴛ7;

        foreach (var iᴛ8 in range(5)) {
            v.f = iᴛ8;
        }
        fmt.Println("f", v);
    }
    var ch = new channel<nint>(2);
    ch.ᐸꟷ(4);
    ch.ᐸꟷ(5);
    close(ch);
    foreach (var iᴛ9 in range(len(xs))) {
        var v = iᴛ9;
        foreach (var iᴛ10 in ch) {
            v = iᴛ10;
        }
        fmt.Println("g", v);
    }
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] void seq(Func<nint, @string, bool> yield) {
        _ = yield(1, "p") && yield(2, "q");
    }
    foreach (var (iᴛ11, vᴛ8) in range(slice<@string>(["m"]))) {
        var i = iᴛ11;
        var w = vᴛ8;

        // for i, w = range seq
        var rangeᴛ1 = new golib.RangeFuncState();
        seq([GoFunc("main-range1")] (nint pᴛ1, @string pᴛ2) => {
            i = pᴛ1;
            w = pᴛ2;
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        fmt.Println("h", i, w);
    }
    foreach (var iᴛ12 in range(2)) {
        var i = iᴛ12;
        [GoFunc("main.func2")] nint f() => i;
        foreach (var iᴛ13 in range(3)) {
            i = iᴛ13;
        }
        var evalᴛ1 = f();
        fmt.Println("i", i, evalᴛ1);
    }
    foreach (var (_, vᴛ9) in range(array<nint>([3, 4]))) {
        var a = vᴛ9;

        foreach (var iᴛ14 in range(len(new nint[]{}.array(4)))) {
            a = iᴛ14;
        }
        fmt.Println("j", a);
    }
    fmt.Println(view(slice<byte>("abc"u8)));
    fmt.Println(hoist(slice<byte>("abc"u8), [slice<byte>("def"u8), slice<byte>("ghi"u8)]));
    fmt.Println(hoist2(slice<byte>("abc"u8)));
}

} // end main_package
