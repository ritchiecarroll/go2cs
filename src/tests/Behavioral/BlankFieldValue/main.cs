namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct point {
    internal nint x;
    internal nint _;
    internal nint y;
}

partial struct mixed {
    internal @string name;
    internal @string _;
    internal array<nint> __ = new(2);
    internal ж<nint> ___;
    internal any ____;
    internal nint size;
}

partial struct outer {
    internal point _;
    internal point p;
}

partial struct place /*point*/;

partial struct pair<T> {
    internal T first;
    internal T _;
    internal T second;
}

partial struct scored {
    internal nint n;
    [GoName("__")] internal nint __;
}

internal static nint noted(@string s, nint v) {
    fmt.Println("evaluated", s);
    return v;
}

internal partial struct main_type /*dyn*/ {
    internal nint a;
    internal nint _;
}

internal static void main() {
    var (a, b) = (new point(1, 2, 3), new point(1, 9, 3));
    fmt.Println(a, b, a == b, AreEqual(((any)a), ((any)b)));
    fmt.Println(len(new map<point, @string>{[a] = "a", [b] = "b"}));
    fmt.Println(new point(noted("x", 1), noted("blank", 5), noted("y", 3)) == a);

    ref var n = ref heap<nint>(4, out var Ꮡn);
    var m = new mixed("m", "hidden", array<nint>([1, 2]), Ꮡn, (nint)7, 5);
    fmt.Printf("%+v %v\n"u8, m, m == new mixed(name: "m", size: 5));

    var o = new outer(new point(1, 2, 3), new point(4, 5, 6));
    fmt.Println(o, o == new outer(p: new point(x: 4, y: 6)));
    fmt.Println(reflect.ValueOf(a).Field(1).Int(), new main_type(1, 2));

    fmt.Println(new place(new point(1, 2, 3)), new place(new point(1, 2, 3)) == new place(new point(1, 7, 3)), new pair<@string>("a", "b", "c"), new pair<nint>(1, 2, 3) == new pair<nint>(1, 4, 3));
    fmt.Println(new scored(1, 2), new scored(1, 2) == new scored(1, 3), new scored(1, 2).__);

    var list = slice<point>([new(1, 2, 3), new(4, 5, 6)]);
    var p = Ꮡ(new point(7, 8, 9));
    var c = p.Value;
    fmt.Println(list, p.Value, c == p.Value);
}

} // end main_package
