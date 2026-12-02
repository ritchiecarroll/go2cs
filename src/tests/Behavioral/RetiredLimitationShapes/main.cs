namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static void @try(@string name, Func<@string> f) {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("try.func1")] () => {
            var r = recover(); if (r != nil) {
                fmt.Printf("%s: PANIC %v\n"u8, name, r);
            }
        }, ref ᒐ);

        var evalᴛ1 = f();
        fmt.Printf("%s: %s\n"u8, name, evalᴛ1);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

partial struct dirent {
    internal uint64 ino;
    internal array<int8> name = new(8);
}

partial struct wrap {
    /*embed*/ internal dirent dirent;
    internal nint tag;
}

internal static ж<dirent> kept = Ꮡ(new dirent(ino: 3, name: array<int8>(8, [(int8)'c', (int8)'a', (int8)'l', (int8)'l'])));

internal static ж<dirent> get() { return kept; }

internal static @string trim(slice<byte> b) {
    foreach (var (i, c) in range(b)) {
        if (c == 0) {
            return (@string)(b.slice(0, i));
        }
    }

    return (@string)b;
}

internal static @string promoted() {
    ref var w = ref heap(new wrap(), out var Ꮡw);
    w.name.Assign(array<int8>(8, [(int8)'p', (int8)'r', (int8)'o', (int8)'m']));
    var name = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡw.of(wrap.Ꮡname)), 0, 8);
    name[0] = (byte)'P';
    return trim(name) + " "u8 + fmt.Sprint(w.name[0]);
}

internal static @string sliceElement() {
    var ds = slice<dirent>([new(name: array<int8>(8, [(int8)'z'])), new(name: array<int8>(8, [(int8)'e', (int8)'l', (int8)'e', (int8)'m']))]);
    var name = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(ds, 1).Ꮡname), 0, 8);
    name[0] = (byte)'E';
    return trim(name) + " "u8 + fmt.Sprint(ds[1].name[0]);
}

internal static @string callResult() {
    var name = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(get().Ꮡname), 0, 8);
    name[0] = (byte)'C';
    return trim(name) + " "u8 + fmt.Sprint(len(name), get().name[0]);
}

internal static @string unsafeSliceOver() {
    var b = new slice<byte>(16);
    var u = @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, uint64>(), 2);
    u[0] = 0x0101010101010101UL;
    u[1] = 0x0202020202020202UL;
    b[15] = 9;
    return fmt.Sprint(b[0], b[8], u[1] >> 56);
}

internal static nint g;

internal static (nint, nint) two() {
    g++;
    return (1, 2);
}

internal static nint sum(nint a, nint b) {
    g++;
    return a + b;
}

internal static @string spreadBesideRead() {
    g = 0;
    var (ᴛ1, ᴛ2) = two();
    var evalᴛ1 = sum(ᴛ1, ᴛ2);
    nint y = g + evalᴛ1;
    return fmt.Sprint(y);
}

internal static void main() {
    @try("array view of a promoted field", promoted);
    @try("array view of a field of a slice element", sliceElement);
    @try("array view of a field of a call's result", callResult);
    @try("unsafe.Slice of uint64 over a byte slice", unsafeSliceOver);
    @try("a read beside a spread call", spreadBesideRead);
}

} // end main_package
