namespace go;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static ж<syscall.LazyDLL> modkernel32 = syscall.NewLazyDLL("kernel32.dll");
internal static ж<syscall.LazyProc> procLstrlenA = modkernel32.NewProc("lstrlenA");

internal static readonly ж<slice<byte>> Ꮡshort = new StaticBox<slice<byte>>(slice<byte>("abc\x00"u8));
internal static ref slice<byte> @short => ref ((StaticBox<slice<byte>>)Ꮡshort).ValueSlot;
internal static readonly ж<slice<byte>> Ꮡlong = new StaticBox<slice<byte>>(slice<byte>("abcdef\x00"u8));
internal static ref slice<byte> @long => ref ((StaticBox<slice<byte>>)Ꮡlong).ValueSlot;

internal static uintptr first(uintptr r1, uintptr r2, syscall.Errno e) { return r1; }

internal static (bool, nint) both(bool ok) { return (ok, 0); }

internal static bool toLong(ref ж<byte> p) {
    p = Ꮡ(@long, 0);
    return true;
}

internal static uintptr strlen(ж<byte> b) {

    var ᴋ0 = b;
    var (r, _, _) = syscall.SyscallN(procLstrlenA.Addr(), (uintptr)ᴋ0);
    System.GC.KeepAlive(ᴋ0);
    return r;
}

internal static bool andVar() {
    ref var b = ref heap<ж<byte>>(Ꮡ(@short, 0), out var Ꮡb);

    var ᴋ1 = false ? b : default;
    var (ok, _) = both(toLong(ref b) && (syscall.SyscallN(procLstrlenA.Addr(), (uintptr)(ᴋ1 = b)) is var (ᴛ1, ᴛ2, ᴛ3) && first(ᴛ1, ᴛ2, ᴛ3) == 6));
    System.GC.KeepAlive(ᴋ1);
    return ok;
}

internal static bool andDefine() {
    ref var b = ref heap<ж<byte>>(Ꮡ(@short, 0), out var Ꮡb);
    var ᴋ2 = false ? b : default;
        var ok = toLong(ref b) && (syscall.SyscallN(procLstrlenA.Addr(), (uintptr)(ᴋ2 = b)) is var (ᴛ4, ᴛ5, ᴛ6) && first(ᴛ4, ᴛ5, ᴛ6) == 6);
    System.GC.KeepAlive(ᴋ2);
    return ok;
}

[GoLazy] partial class lazyᴛwords { internal static readonly ж<slice<slice<byte>>> Ꮡwords = new StaticBox<slice<slice<byte>>>([slice<byte>("a\x00"u8), slice<byte>("bb\x00"u8), slice<byte>("ccc\x00"u8), slice<byte>("\x00"u8), slice<byte>("e\x00"u8), slice<byte>("f\x00"u8),
    slice<byte>("g\x00"u8), slice<byte>("h\x00"u8), slice<byte>("i\x00"u8), slice<byte>("j\x00"u8), slice<byte>("k\x00"u8)]); }
internal static ref slice<slice<byte>> words => ref ((StaticBox<slice<slice<byte>>>)Ꮡwords).ValueSlot;

internal static nint forCond() {
    nint n = 0;
    var b = Ꮡ(words[0], 0);
    var ᴋ3 = false ? b : default;
        while (n < 10 && (syscall.SyscallN(procLstrlenA.Addr(), (uintptr)(ᴋ3 = b)) is var (ᴛ7, ᴛ8, ᴛ9) && first(ᴛ7, ᴛ8, ᴛ9) != 0)) {
        n++;
        System.GC.KeepAlive(ᴋ3);
        b = Ꮡ(words[n], 0);
    }
    return n;
}

internal static nint forSpill() {
    nint n = 0;
    var b = Ꮡ(words[0], 0);
    for (;;) {
        var ᴋ4 = b;
        var (ᴛ10, ᴛ11, ᴛ12) = syscall.SyscallN(procLstrlenA.Addr(), (uintptr)ᴋ4);
        if (!(first(ᴛ10, ᴛ11, ᴛ12) != 0 && n < 10)) break;
        n++;
        System.GC.KeepAlive(ᴋ4);
        b = Ꮡ(words[n], 0);
    }
    return n;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object nonemptyˢ = (@string)"nonempty"u8;

internal static any /*msg*/ panicEmpty(ж<byte> b) { any msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panicEmpty.func1")] () => {
        var r = recover(); if (r != nil) {
            msg = r;
        }
    }, ref ᒐ);
    var ᴋ5 = b;
    
    var (ᴛ13, ᴛ14, ᴛ15) = syscall.SyscallN(procLstrlenA.Addr(), (uintptr)ᴋ5);
    if (first(ᴛ13, ᴛ14, ᴛ15) == 0) {
        System.GC.KeepAlive(ᴋ5);
        throw panic("empty");
    }
    msg = nonemptyˢ;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static any /*msg*/ panicAnd(nint i, ж<byte> b) { any msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panicAnd.func1")] () => {
        var r = recover(); if (r != nil) {
            msg = r;
        }
    }, ref ᒐ);
    var ᴋ6 = false ? b : default;
        if (i >= 0 && (syscall.SyscallN(procLstrlenA.Addr(), (uintptr)(ᴋ6 = b)) is var (ᴛ16, ᴛ17, ᴛ18) && first(ᴛ16, ᴛ17, ᴛ18) == 0)) {
        System.GC.KeepAlive(ᴋ6);
        throw panic("empty");
    }
    msg = nonemptyˢ;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static void main() {
    fmt.Println(strlen(Ꮡ(@short, 0)), strlen(Ꮡ(@long, 0)));
    fmt.Println(andVar(), andDefine());
    fmt.Println(forCond(), forSpill());
    fmt.Println(panicEmpty(Ꮡ(@short, 0)), panicEmpty(Ꮡ(words[3], 0)), panicAnd(0, Ꮡ(@long, 0)), panicAnd(0, Ꮡ(words[3], 0)));
}

} // end main_package
