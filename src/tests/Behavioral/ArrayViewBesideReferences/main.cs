namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct s2 {
    public uint32 A, B;
    public @string S;
    public uint64 C;
}
partial struct s4 {
    public uint64 A;
    public ж<nint> P;
}
partial struct s5_In /*dyn*/ {
    public uint32 X, Y;
}

partial struct s5 {
    public s5_In In;
    public slice<nint> S;
}
partial struct s6 {
    public array<byte> A = new(8);
    public ж<nint> P;
}

partial struct s7 {
    internal array<Action> _ = new(0);
    public uint16 A;
    public uint16 B;
    public error E;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "PANIC", e);
        }
    }, ref ᒐ);
    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    @try("two numbers", [GoFunc("main.func1")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2, C: 3));
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8);
        fmt.Print(b);
        (b[0], b[4]) = (5, 6);
        fmt.Println(h.A, h.B);
    });
    @try("first number", [GoFunc("main.func2")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2, C: 3));
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 4);
        fmt.Print(b);
        b[0] = 5;
        h.A |= (uint32)(0x100);
        fmt.Println(h.A, b);
    });
    @try("number and pointer", [GoFunc("main.func3")] () => {
        var h = Ꮡ(new s4(A: 1));
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8);
        b[0] = 5;
        fmt.Println(h.A, b);
    });
    @try("nested", [GoFunc("main.func4")] () => {
        var h = Ꮡ(new s5());
        h.In.Y = 4;
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8);
        b[0] = 5;
        fmt.Println(h.In, b);
    });
    @try("array first", [GoFunc("main.func5")] () => {
        var h = Ꮡ(new s6());
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8);
        b[0] = 5;
        fmt.Println(h.A, b);
    });
    @try("words", [GoFunc("main.func6")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        var b = @unsafe.Pointer.View<uint32>(@unsafe.Pointer.FromPinnedBox(h), 0, 2);
        b[0] = 5;
        fmt.Println(h.A, b);
    });
    @try("load", [GoFunc("main.func7")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        fmt.Println(@unsafe.Pointer.LoadArray<byte>(@unsafe.Pointer.FromPinnedBox(h), 8));
    });
    @try("load field", [GoFunc("main.func8")] () => {
        var h = Ꮡ(new s2(C: 7));
        fmt.Println(@unsafe.ArrayPointer<byte>.Load(@unsafe.ArrayPointer<byte>.Of(h.ᏑC, 8)));
    });
    @try("elem", [GoFunc("main.func9")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        fmt.Println(@unsafe.Pointer.ElementRef<byte>(@unsafe.Pointer.FromPinnedBox(h), 4, 8));
    });
    @try("range", [GoFunc("main.func10")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        foreach (var (i, x) in range(@unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8, 8))) {
            fmt.Print(i, x, " ");
        }
        fmt.Println();
    });
    @try("copy from", [GoFunc("main.func11")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        var b = new slice<byte>(8);
        @unsafe.Pointer.CopyFrom<byte>(b, @unsafe.Pointer.FromPinnedBox(h), 0, 8);
        fmt.Println(b);
    });
    @try("append from", [GoFunc("main.func12")] () => {
        var h = Ꮡ(new s2(A: 1, B: 2));
        fmt.Println(appendꓸꓸꓸ(slice<byte>(default), @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8)));
    });
    @try("an element of a slice", [GoFunc("main.func13")] () => {
        var hs = new slice<s2>(3);
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(hs, 1)), 0, 8);
        runtime.GC();
        b[4] = 3;
        hs[1].A = 4;
        var c = @unsafe.Slice(Ꮡ(hs, 1).Reinterpret<s2, uint32>(), 2);
        c[1]++;
        fmt.Println(hs, b, c);
    });
    @try("no size", [GoFunc("main.func14")] () => {
        var h = Ꮡ(new s7(A: 1));
        var b = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 4);
        b[1] = 1;
        fmt.Println(h.A, b);
    });
    @try("kept", [GoFunc("main.func15")] () => {
        slice<slice<byte>> bs = default;
        foreach (var i in range(50)) {
            var h = Ꮡ(new s2(A: (uint32)i));
            h.S = fmt.Sprint(i);
            bs = append(bs, @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 4));
        }
        runtime.GC();
        nint sum = 0;
        foreach (var (_, b) in range(bs)) {
            sum += (nint)b[0];
        }
        fmt.Println(sum);
    });
    @try("string from", [GoFunc("main.func16")] () => {
        var h = Ꮡ(new s2(A: 65, B: 66));
        fmt.Printf("%q\n"u8, (@string)(@unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(h), 0, 8)));
    });
}

} // end main_package
