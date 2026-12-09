namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct P /*global::go.unsafe_package.Pointer*/;

partial struct words /*[4]uint16*/;

internal static unsafe void main() {
    ref var x = ref heap(new array<byte>(8), out var Ꮡx);
    P p = (P)@unsafe.Pointer.FromPinnedBox(Ꮡx);

    var s = new slice<byte>(new ReadOnlySpan<byte>((byte*)(uintptr)(p), 4));
    s[0] = 1;
    new slice<byte>(new ReadOnlySpan<byte>((byte*)(uintptr)(p) + 2, 6 - 2))[1] = 3;
    (@unsafe.Pointer.ToArray<byte>(p, 8)).Value[5] = 5;
    (@unsafe.Pointer.ToArray<byte>(p, 2)).Assign(array<byte>([1, 2]));
    copy(@unsafe.Pointer.ToArray<byte>(p, 8).slice(6), slice<byte>([6, 7]));
    fmt.Println("writes:", x, s[1]);

    var w = @unsafe.Pointer.To<words>(p).Value[..];
    w[3] = 0x0909;
    fmt.Println("named array:", x[6], x[7], len(w));

    var three = new slice<byte>(new ReadOnlySpan<byte>((byte*)(uintptr)(p) + 1, 5 - 1)).slice(0, 3 - 1);
    three = append(three, (byte)8);
    fmt.Println("three-index:", len(three), cap(three), x[3]);

    var f = @unsafe.Pointer.ToArray<byte>(p, 8);
    f.ElementRef(4) = 4;
    fmt.Println("kept:", x[4], (@unsafe.Pointer.ToArray<byte>(p, 8)).Value[4]);
}

} // end main_package
