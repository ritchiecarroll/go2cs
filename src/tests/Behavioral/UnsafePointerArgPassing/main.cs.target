namespace go;

using fmt = fmt_package;
using slices = slices_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static void add⁔(/*this*/ ref counter c, uintptr d) { c.n += (nint)d; }

internal static partial @unsafe.Pointer add(@unsafe.Pointer p, uintptr x) {
    return @unsafe.Add(p, x);
}

internal static bool contains(slice<@unsafe.Pointer> path, @unsafe.Pointer item) { return slices.Contains(path, item); }

internal static bool same<T>(T a, T b) { return AreEqual(a, b); }

internal static void main() {
    ref var @base = ref heap(new int64(), out var Ꮡbase);
    @base = 100;
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡbase);

    @unsafe.Pointer q = add(p, 16);
    @unsafe.Pointer r = add(p, 0);

    fmt.Println((uintptr)q - (uintptr)p == 16);
    fmt.Println((uintptr)r == (uintptr)p);

    var path = slice<@unsafe.Pointer>([q, p]);
    fmt.Println(contains(path[..1], p), contains(path, p), slices.Index(path, p), same(p, r), same(p, q));

    var c = Ꮡ(new counter());
    c.add(3);
    c.add(4);
    fmt.Println(c.n);
}

} // end main_package
