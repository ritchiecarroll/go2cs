namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct node {
    internal nint kind;
    internal slice<byte> data;
    internal nint next;
    internal nint child;
}

internal static @unsafe.Pointer stride(@unsafe.Pointer ptr, uintptr size, nint offset) {
    return @unsafe.Add(ptr, (uintptr)((nint)size * offset));
}

partial struct rec {
    public nint ID;
    public slice<@string> Tags;
    public int64 N;
}

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static @unsafe.Pointer add(@unsafe.Pointer p, uintptr x, @string whySafe) {
    return @unsafe.Add(p, x);
}

internal static partial void typedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src);

internal static void pin(@string label, @string refusal, Func<(any, any)> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("pin.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (strings.Contains(s, refusal)) {
                fmt.Printf("%-52s ok\n"u8, label);
                return;
            }
            fmt.Printf("%-52s %s\n"u8, label, s);
        }
    }, ref ᒐ);
    var (got, want) = f();
    if (fmt.Sprint(got) != fmt.Sprint(want)) {
        fmt.Printf("%-52s WRONG: got %v, want %v\n"u8, label, got, want);
        return;
    }
    fmt.Printf("%-52s ok\n"u8, label);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    @string noAddrArith = "unsafe pointer arithmetic on a managed pointer with no address";
    @string noAddrDeref = "dereference of a managed pointer with no address";

    var ns = slice<node>([new(kind: 1, child: 2), new(kind: 2, data: slice<byte>("x"u8)), new(kind: 3)]);
    var nsʗ1 = ns;
    pin("go-toml stride to a later slice element", noAddrArith, [GoFunc("main.func1")] () => {
        var n = Ꮡ(nsʗ1, 0);
        var c = @unsafe.Pointer.To<node>(stride(@unsafe.Pointer.FromPinnedBox(n), /* unsafe.Sizeof(node{}) */ (uintptr)48, n.child));
        return (c.kind, (nint)3);
    });

    ref var v = ref heap<any>(out var Ꮡv);

    v = new rec(ID: 41, Tags: ["a"], N: 7);
    var t = reflect.TypeOf(new rec());
    var (idOff, nOff) = (t.Field(0).Offset, t.Field(2).Offset);
    [GoFunc("main.func2")] @unsafe.Pointer data() => (Ꮡv.Reinterpret<any, eface>()).Value.data;

    var dataʗ1 = data;
    pin("json-iterator int field read through *int64", noAddrDeref, [GoFunc("main.func3")] () => (~@unsafe.Pointer.To<int64>(add(dataʗ1(), idOff, "same as non-reflect &v.field")), (int64)41));
    var dataʗ2 = data;
    pin("boundary: the same int field read through *int", noAddrDeref, [GoFunc("main.func4")] () => (~@unsafe.Pointer.To<nint>(add(dataʗ2(), idOff, "same as non-reflect &v.field")), (nint)41));
    var dataʗ3 = data;
    pin("boundary: an int64 field read through *int64", noAddrDeref, [GoFunc("main.func5")] () => (~@unsafe.Pointer.To<int64>(add(dataʗ3(), nOff, "same as non-reflect &v.field")), (int64)7));
}

} // end main_package
