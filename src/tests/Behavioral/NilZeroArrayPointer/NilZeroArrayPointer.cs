namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct z0 /*[0]nint*/;

partial struct t4 /*[4]byte*/;

internal static nint calls;

internal static slice<nint> get(bool nilSlice) {
    calls++;
    if (nilSlice) {
        return default;
    }
    return [];
}

internal static /*[0]*/ ж<array<nint>> ptrUnnamed(slice<nint> s) { return array<nint>.AliasPointer(s, 0); }

internal static ж<z0> ptrNamed(slice<nint> s) { return array<nint>.AliasPointer(s, 0, static ᴛ => (z0)ᴛ); }

internal static void main() {
    slice<nint> nilS = default;
    var empty = slice<nint>([]);
    var backed = new slice<nint>(3);

    fmt.Println("unnamed:", ptrUnnamed(nilS) == nil, ptrUnnamed(empty) == nil, ptrUnnamed(backed) == nil);
    fmt.Println("named:", ptrNamed(nilS) == nil, ptrNamed(empty) == nil, ptrNamed(backed) == nil);

    var p = array<nint>.AliasPointer(get(true), 0);
    var q = array<nint>.AliasPointer(get(false), 0);
    fmt.Println("once:", p == nil, q == nil, calls);

    var r = ptrUnnamed(empty); if (r != nil) {
        fmt.Println("empty deref:", /* len(*r) */ (nint)0, len(r.slice()));
    }

    ж<z0> named = ptrNamed(nilS);
    fmt.Println("named var:", named == nil, named != nil);

    fmt.Println("value:", /* len([0]int(nilS)) */ (nint)0, /* len(z0(nilS)) */ (nint)0, /* len([0]int(empty)) */ (nint)0);

    var buf = new slice<byte>(4);
    var w = Ꮡ(array<byte>.Alias(buf, 4));
    w.Value[0] = 9;
    var nw = Ꮡ((t4)array<byte>.Alias(buf, 4));
    nw.Value[1] = 8;
    fmt.Println("write-through:", buf[0], buf[1], w == nil, nw == nil);

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("recovered:", recover());
        }, ref ᒐ);
        slice<byte> nb = default;
        _ = Ꮡ(array<byte>.Alias(nb, 4));
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
