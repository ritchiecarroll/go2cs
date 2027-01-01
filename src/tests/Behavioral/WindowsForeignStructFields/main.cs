namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

public partial struct attribute {
    public ж<uint16> Keyword;
    public uint32 Size;
    public ж<byte> Value;
    public ж<attribute> Next;
}

partial struct credential {
    public uint32 Flags;
    public ж<uint16> Name;
    public syscall.Filetime Written;
    public uint32 BlobSize;
    public ж<byte> Blob;
    public uint32 Count;
    public ж<attribute> Attribute;
    public ж<uint16> User;
    public @unsafe.Pointer Raw;
}

public partial struct named {
    public ж<uint16> Name;
}

partial struct Δrecord {
    public ж<uint16> User;
    /*embed*/ internal named named;
    public named Sub;
}

partial struct holder {
    internal nint n;
    internal ж<credential> cred;
}

internal static ж<syscall.LazyDLL> kernel = syscall.NewLazyDLL("kernel32.dll");
internal static ж<syscall.LazyProc> getHeap = kernel.NewProc("GetProcessHeap");
internal static ж<syscall.LazyProc> alloc = kernel.NewProc("HeapAlloc");
internal static ж<syscall.LazyProc> move = kernel.NewProc("RtlMoveMemory");

internal static uintptr bytes(uintptr n) {
    var (heap, _, _) = getHeap.Call();
    var (address, _, _) = alloc.Call(heap, 8, n);
    return address;
}

internal static ж<uintptr> word(uintptr at) { return @unsafe.Pointer.To<uintptr>((@unsafe.Pointer)at); }
internal static ж<uint32> number(uintptr at) { return @unsafe.Pointer.To<uint32>((@unsafe.Pointer)at); }

internal static uintptr /*a*/ letter(uint16 c) {
    uintptr a = default;

    a = bytes(4);
    (@unsafe.Pointer.To<uint16>((@unsafe.Pointer)a)).Value = c;
    return a;
}

internal static ж<credential> fill() {
    credential layout = default;
    attribute item = default;

    ref var m = ref heap<uintptr>(bytes(/* unsafe.Sizeof(layout) */ (uintptr)72), out var Ꮡm);
    number(m).Value = 7;
    word(m + /* unsafe.Offsetof(layout.Name) */ (uintptr)8).Value = letter('n');
    number(m + /* unsafe.Offsetof(layout.Written) */ (uintptr)16).Value = 10;
    number(m + /* unsafe.Offsetof(layout.BlobSize) */ (uintptr)24).Value = 2;
    word(m + /* unsafe.Offsetof(layout.Blob) */ (uintptr)32).Value = letter('b');
    word(m + /* unsafe.Offsetof(layout.User) */ (uintptr)56).Value = letter('u');
    word(m + /* unsafe.Offsetof(layout.Raw) */ (uintptr)64).Value = m;

    var (first, second) = (bytes(/* unsafe.Sizeof(item) */ (uintptr)32), bytes(/* unsafe.Sizeof(item) */ (uintptr)32));
    word(m + /* unsafe.Offsetof(layout.Attribute) */ (uintptr)48).Value = first;
    word(first).Value = letter('k');
    number(first + /* unsafe.Offsetof(item.Size) */ (uintptr)8).Value = 3;
    word(first + /* unsafe.Offsetof(item.Next) */ (uintptr)24).Value = second;
    word(second).Value = letter('l');

    ref var p = ref heap<ж<credential>>(out var Ꮡp);
    var ᴋ0 = Ꮡp;
    var ᴋ1 = Ꮡm;
    move.Call((uintptr)ᴋ0, (uintptr)ᴋ1, 8);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
    return p;
}

internal static ж<Δrecord> fillRecord() {
    ref var m = ref heap<uintptr>(bytes(24), out var Ꮡm);
    (word(m).Value, word(m + 8).Value, word(m + 16).Value) = (letter('u'), letter('n'), letter('s'));

    ref var p = ref heap<ж<Δrecord>>(out var Ꮡp);
    var ᴋ2 = Ꮡp;
    var ᴋ3 = Ꮡm;
    move.Call((uintptr)ᴋ2, (uintptr)ᴋ3, 8);
    System.GC.KeepAlive(ᴋ2);
    System.GC.KeepAlive(ᴋ3);
    return p;
}

internal static partial bool /*named*/ refused(Action f) { bool named = default; GoFrame ᒐ = default; try {
    defer([GoFunc("refused.func1")] () => {
        var r = recover(); if (r != nil) {
            @string message = fmt.Sprint(r);
            named = strings.Contains(message, "is refused") || strings.Contains(message, "cannot read native memory as") || strings.Contains(message, "holds a managed reference");
        }
    }, ref ᒐ);
    f();
    named = false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return named; }

internal static @string text(ж<uint16> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "nil";
    }
    return (@string)(rune)(p);
}

internal static slice<byte> blob(ж<byte> p, uint32 n) {
    var b = new slice<byte>((nint)(n));
    copy(b, ~Ꮡ(new reflect.SliceHeader(Data: (uintptr)p, Len: (nint)n, Cap: (nint)n)).Reinterpret<reflect.SliceHeader, slice<byte>>());
    return b;
}

internal static nint attributes(ж<credential> p) {
    var list = ~Ꮡ(new reflect.SliceHeader(Data: (uintptr)p.Attribute, Len: (nint)p.Count, Cap: (nint)p.Count)).Reinterpret<reflect.SliceHeader, slice<attribute>>();
    nint n = 0;
    foreach (var _ᴛ1 in range(len(list))) {
        n++;
    }
    return n;
}

internal static @string names(ж<credential> p) { return text(p.Name) + text(p.User); }
internal static @string name(this ж<credential> p) { return text(p.Name); }
internal static void clearName(ж<credential> p) { p.Name = default; }
internal static void setName(ж<credential> p, ж<uint16> q) { p.Name = q; }
internal static void setHeld(ref holder h, ж<uint16> q) { h.cred.Name = q; }
internal static void storeThrough(ref ж<uint16> at, ж<uint16> q) { at = q; }

internal static partial void stored(@string form, @string want, Action<ж<credential>> store) {
    var p = fill();
    store(p);
    fmt.Println("stored", form, names(p) == want, p.Flags, p.BlobSize);
}

internal static void kept(@string form, @string want, Action<ж<credential>> store) {
    var p = fill();
    var pʗ1 = p;
    if (refused([MethodImpl(MethodImplOptions.NoInlining), GoFunc("kept.func1")] () => {
        store(pʗ1);
    })) {
        fmt.Println("kept", form, names(p) == "nu"u8);
    } else {
        fmt.Println("kept", form, names(p) == want);
    }
}

internal static void main() {
    var p = fill();
    var evalᴛ1 = text(p.Name);
    var evalᴛ2 = text(p.User);
    var evalᴛ3 = blob(p.Blob, p.BlobSize);
    fmt.Println(p.Flags, evalᴛ1, evalᴛ2, p.Written.LowDateTime, evalᴛ3, p.Raw == @unsafe.Pointer.FromPinnedBox(p));
    fmt.Println(names(p), p.name(), p.Name == p.Name, p.Name == p.User, p.Name != nil, attributes(p));

    for (var a = p.Attribute; a != nil; a = a.Next) {
        fmt.Println(text(a.Keyword), a.Size, a.GoValue().Value == nil);
    }

    ref var c = ref heap<credential>((p).GoValue(), out var Ꮡc);
    c.Name = default;
    fmt.Println(names(Ꮡc), names(p), c.Flags);

    stored("nil", "nilu", [GoFunc("main.func1")] (ж<credential> pΔ1) => {
        pΔ1.Name = default;
    });
    stored("parameter", "nilu", clearName);
    stored("own pointer", "uu", [GoFunc("main.func2")] (ж<credential> pΔ2) => {
        pΔ2.Name = pΔ2.User;
    });
    stored("swap", "un", [GoFunc("main.func3")] (ж<credential> pΔ3) => {
        (pΔ3.Name, pΔ3.User) = (pΔ3.User, pΔ3.Name);
    });
    stored("two results", "uu", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] (ж<credential> pΔ4) => {
        [GoFunc("main.func4.1")] (ж<uint16>, error) f() => (pΔ4.User, default);
        (pΔ4.Name, _) = f();
    });
    stored("range", "uu", [GoFunc("main.func5")] (ж<credential> pΔ5) => {
        foreach (var (_, vᴛ1) in range(slice<ж<uint16>>([default, pΔ5.User]))) {
            pΔ5.Name = vᴛ1;

        }
    });
    stored("a holder's", "uu", [GoFunc("main.func6")] (ж<credential> pΔ6) => {
        var h = Ꮡ(new holder(cred: pΔ6));
        setHeld(ref (h).DerefOrNull(), h.cred.User);
    });
    stored("literal", "nilu", [GoFunc("main.func7")] (ж<credential> pΔ7) => {
        func([GoFunc("main.func7.1")] () => {
            pΔ7.Name = default;
        })();
    });
    stored("field named Value", "nu", [GoFunc("main.func8")] (ж<credential> pΔ8) => {
        pΔ8.Attribute.Size = 0;
        pΔ8.Attribute = pΔ8.Attribute.Next;
    });
    stored("raw", "nu", [GoFunc("main.func9")] (ж<credential> pΔ9) => {
        pΔ9.Raw = default;
        pΔ9.Flags++;
        pΔ9.BlobSize -= 1;
    });

    var (x, _) = syscall.UTF16PtrFromString("x");
    var xʗ1 = x;
    kept("Go pointer", "xu", [GoFunc("main.func10")] (ж<credential> pΔ10) => {
        setName(pΔ10, xʗ1);
    });
    kept("address", "nilu", [GoFunc("main.func11")] (ж<credential> pΔ11) => {
        var q = pΔ11.ᏑName;
        q.ValueSlot = default;
    });
    kept("address argument", "uu", [GoFunc("main.func12")] (ж<credential> pΔ12) => {
        storeThrough(ref (pΔ12.ᏑName).DerefOrNull(), pΔ12.User);
    });
    kept("Value", "uu", [GoFunc("main.func13")] (ж<credential> pΔ13) => {
        pΔ13.Attribute.Value.Value = pΔ13.User.Reinterpret<uint16, byte>();
        pΔ13.Name = pΔ13.Attribute.GoValue().Value.Reinterpret<byte, uint16>();
    });
    kept("whole struct", "nilnil", [GoFunc("main.func14")] (ж<credential> pΔ14) => {
        pΔ14.Value = new credential(Flags: 1);
    });

    foreach (var (_, sub) in range(slice<bool>([false, true]))) {
        var pΔ15 = fillRecord();
        var done = false;
        var pʗ1 = pΔ15;
        var no = refused([GoFunc("main.func15")] () => {
            if (sub) {
                pʗ1.Sub.Name = pʗ1.User;
                done = text(pʗ1.Sub.Name) == "u"u8;
            } else {
                pʗ1.Name = pʗ1.User;
                done = text(pʗ1.Name) == "u"u8;
            }
        });
        fmt.Println("kept in a struct inside", text(pΔ15.User), done || no);
    }

    var g = Ꮡ(new credential(Name: x, Flags: 1));
    (g.User, g.Name) = (g.Name, g.User);
    fmt.Println(names(g));
    setName(g, x);
    storeThrough(ref (g.ᏑUser).DerefOrNull(), nil);
    fmt.Println(names(g), g.name());
    g.Value = new credential(User: x);
    fmt.Println(names(g), g.Flags, g.Attribute == nil);
}

} // end main_package
