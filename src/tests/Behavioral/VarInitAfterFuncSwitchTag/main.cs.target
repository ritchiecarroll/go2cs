namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static nint bump(this ref counter c, nint by) {
    c.n += by;
    return c.n;
}

internal static @string viaPointer = func([GoFunc("init.func1")] @string () => {
    @string r = default;
    ref var tag = ref heap<nint>(1, out var Ꮡtag);
    var p = Ꮡtag;

    var tagᴛ1 = tag;
    var matchᴛ1 = false;
    if (tagᴛ1 is 1) { matchᴛ1 = true;
        p.Value = 2;
        r += "one "u8;
    }
    else if (tagᴛ1 is 4) { matchᴛ1 = true;
        r += "four "u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && tagᴛ1 is 5) {
        r += "five "u8;
    }
    else if (tagᴛ1 is 2) { matchᴛ1 = true;
        r += "two "u8;
    }

    return r + fmt.Sprint(tag);
})();

internal static @string viaClosure = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] @string () => {
    @string r = default;
    nint tag = 1;
    [GoFunc("init.func2.1")] void set(nint v) {
        tag = v;
    }

    var tagᴛ2 = tag;
    var matchᴛ2 = false;
    if (tagᴛ2 is 1) { matchᴛ2 = true;
        set(2);
        r += "one "u8;
    }
    else if (tagᴛ2 is 4) { matchᴛ2 = true;
        r += "four "u8;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ2 && tagᴛ2 is 5) {
        r += "five "u8;
    }
    else if (tagᴛ2 is 2) { matchᴛ2 = true;
        r += "two "u8;
    }

    return r + fmt.Sprint(tag);
})();

internal static @string plain = func([GoFunc("init.func3")] @string () => {
    nint tag = 2;

    switch (tag) {
    case 1: {
        return "one";
    }
    case 2: {
        return "two";
    }}

    return "none";
})();

internal static nint onlyCalled = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func4")] nint () => {
    [GoFunc("init.func4.1")] nint @double(nint i) => i * 2;
    return @double(3);
})();

internal static void main() {
    var c = Ꮡ(new counter());
    fmt.Println("viaPointer:", viaPointer);
    fmt.Println("viaClosure:", viaClosure);
    fmt.Println("plain:", plain);
    fmt.Println("onlyCalled:", onlyCalled);
    fmt.Println("bump:", c.bump(2));
}

} // end main_package
