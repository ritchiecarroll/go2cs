namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Box<T> {
    internal T v;
}

public static @string Kind<_>(this Box<_> b, nint _) { return "box"; }

public static nint Count<_>(this ref Box<_> b) {
    nint n = 0;
    foreach (var _ᴛ1 in range(3)) {
        n++;
    }
    _ = n;
    return n;
}

partial struct Pair<K, V> {
    internal K k;
    internal V v;
}

public static @string Name<_, _>(this Pair<_, _> p) { return "pair"; }

public static V Value<_, V>(this Pair<_, V> p) { return p.v.ΔCopy(); }

internal static void main() {
    var b = new Box<@string>("x");
    fmt.Println(b.Kind(1), b.Count());
    var f = new Box<float64>(2.5D);
    fmt.Println(f.Kind(2), f.Count());
    var p = new Pair<@string, nint>("a", 7);
    fmt.Println(p.Name(), p.Value());
    var q = new Pair<nint, @string>(1, "seven");
    fmt.Println(q.Name(), q.Value());
}

} // end main_package
