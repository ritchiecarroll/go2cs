namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct holder {
    internal map<@string, nint> m;
}

internal static void main() {
    var b = slice<byte>("foo"u8);

    var m = new map<@string, nint>{};
    foreach (var (iᴛ1, _) in (@string)"abc") {
        m[((@string)b)] = iᴛ1;

    }
    b[0] = (byte)'b';
    fmt.Println(m, m["foo"]);

    foreach (var (_, vᴛ1) in range(slice<nint>([4, 5]))) {
        m[((@string)b)] = vᴛ1;

    }
    b[0] = (byte)'z';
    fmt.Println(m, m["boo"]);

    nint i = 0;
    foreach (var (iᴛ2, vᴛ2) in range(array<nint>([7, 8, 9]))) {
        m[((@string)(b.slice(0, i + 1)))] = iᴛ2;
        m["last"] = vᴛ2;

        i = min(i + 1, 2);
    }
    b[0] = (byte)'y';
    fmt.Println(m);

    var ch = new channel<nint>(2);
    ch.ᐸꟷ(1);
    ch.ᐸꟷ(2);
    close(ch);
    var counts = new map<@string, nint>{};
    foreach (var iᴛ3 in ch) {
        counts[((@string)b)] = iᴛ3;
        b[1]++;
    }
    b[1] = (byte)'o';
    fmt.Println(counts);

    var h = Ꮡ(new holder(new map<@string, nint>{}));
    foreach (var iᴛ4 in range(3)) {
        h.m[((@string)b)] = iᴛ4;
    }
    var arrays = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2);
    foreach (var (_, vᴛ3) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2))) {
        arrays[((@string)b)] = vᴛ3.Clone();

    }
    var names = new map<nint, @string>{};
    foreach (var (kᴛ1, vᴛ4) in new map<@string, @string>{["key"] = "value"}) {
        names[0] = kᴛ1;
        names[1] = vᴛ4;

    }
    var list = slice<nint>([0, 0, 0]);
    foreach (var (iᴛ5, vᴛ5) in range(list)) {
        list[1] = iᴛ5;
        list[2] = vᴛ5;

    }
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ6 in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (Func<nint, bool> yield) => {
        _ = yield(6) && yield(7);
    }, loopᴛ1)) {
        m[((@string)b)] = iᴛ6;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    copy(b, "..."u8);
    fmt.Println(h.Value, arrays.OrTypedNil(2L), names, list, m["yoo"]);
}

} // end main_package
