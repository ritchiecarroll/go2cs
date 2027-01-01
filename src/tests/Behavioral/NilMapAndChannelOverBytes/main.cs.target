namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct rec {
    public uint64 N;
    public channel<nint> C;
    public uint64 A;
    public map<@string, nint> M;
    public uint64 B;
    public /*<-*/channel<@string> R = /*<-*/channel<@string>.RecvOnly;
    public uint32 D;
}

public partial struct table /*map[nint, @string]*/;

public partial struct pipe /*chan slice<byte>*/;

partial struct named {
    public table T;
    public pipe P;
    public uint64 E;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);
    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var raw = slice<uint64>([11, 0, 12, 0, 13, 0, 14]);
    var r = Ꮡ(raw, 0).Reinterpret<uint64, rec>();
    var (pm, pc, pr) = (r.ᏑM, r.ᏑC, r.ᏑR);

    var pmʗ1 = pm;
    @try("map", [GoFunc("main.func1")] () => {
        fmt.Println(pmʗ1.ValueSlot == nil, len(pmʗ1.ValueSlot), (pmʗ1.ValueSlot)["x"], pmʗ1.ValueSlot);
    });
    var pmʗ2 = pm;
    @try("map entries", [GoFunc("main.func2")] () => {
        foreach ((_, _) in pmʗ2.ValueSlot) {
            fmt.Print("one ");
        }
        delete(pmʗ2.ValueSlot, "x"u8);
        var (_, ok) = (pmʗ2.ValueSlot)["x", ꟷ];
        fmt.Println(ok);
    });
    var pmʗ3 = pm;
    @try("nil map store", [GoFunc("main.func3")] () => {
        (pmʗ3.ValueSlot)["x"] = 1;
    });
    var pcʗ1 = pc;
    var prʗ1 = pr;
    @try("channel", [GoFunc("main.func4")] () => {
        fmt.Println(pcʗ1.ValueSlot == nil, len(pcʗ1.ValueSlot), cap(pcʗ1.ValueSlot), prʗ1.ValueSlot == nil, len(prʗ1.ValueSlot));
    });
    var pcʗ2 = pc;
    var prʗ2 = pr;
    @try("select", [GoFunc("main.func5")] () => {
        var selᴛ1 = pcʗ2.ValueSlot;
        var selᴛ2 = prʗ2.ValueSlot;
        switch (builtin.trySelect(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out var v): {
            fmt.Println(v);
            break;
        }
        case 1 when selᴛ2.ꟷᐳ(out var s): {
            fmt.Println(s);
            break;
        }
        default: {
            fmt.Println("none");
            break;
        }}
    });
    var pcʗ3 = pc;
    @try("close", [GoFunc("main.func6")] () => {
        close(pcʗ3.ValueSlot);
    });
    var pcʗ4 = pc;
    var pmʗ4 = pm;
    var prʗ3 = pr;
    @try("copies", [GoFunc("main.func7")] () => {
        var (m, c, d) = (pmʗ4.ValueSlot, pcʗ4.ValueSlot, prʗ3.ValueSlot);
        runtime.GC();
        fmt.Println(m == nil, c == nil, d == nil, len(c), cap(d));
    });
    var pcʗ5 = pc;
    var pmʗ5 = pm;
    var prʗ4 = pr;
    var rawʗ1 = raw;
    @try("stores", [GoFunc("main.func8")] () => {
        (pmʗ5.ValueSlot, pcʗ5.ValueSlot, prʗ4.ValueSlot) = (default, default, default);
        pcʗ5.ValueSlot = default;
        fmt.Println(rawʗ1);
    });

    var words = slice<uint64>([0, 0, 21]);
    var n = Ꮡ(words, 0).Reinterpret<uint64, named>();
    var (pt, pp) = (n.ᏑT, n.ᏑP);
    var nʗ1 = n;
    var ppʗ1 = pp;
    var ptʗ1 = pt;
    var wordsʗ1 = words;
    @try("named", [GoFunc("main.func9")] () => {
        fmt.Println(ptʗ1.ValueSlot == nil, len(ptʗ1.ValueSlot), (ptʗ1.ValueSlot)[1] == "", ppʗ1.ValueSlot == nil, len(ppʗ1.ValueSlot));
        (ptʗ1.ValueSlot, ppʗ1.ValueSlot) = (default, default);
        fmt.Println(wordsʗ1, nʗ1.E);
    });

    ref var word = ref heap(new uintptr(), out var Ꮡword);
    @try("alone", [GoFunc("main.func10")] () => {
        var (m, c) = (Ꮡword.Reinterpret<uintptr, map<@string, nint>>(), Ꮡword.Reinterpret<uintptr, channel<nint>>());
        fmt.Println(m.ValueSlot == nil, len(m.ValueSlot), c.ValueSlot == nil, len(c.ValueSlot), Ꮡword.Value);
    });
}

} // end main_package
