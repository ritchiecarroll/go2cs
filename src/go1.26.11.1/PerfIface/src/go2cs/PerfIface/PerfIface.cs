namespace go;

using fmt = fmt_package;
using time = time_package;
using static main_package;

partial class main_package {

partial interface Shape {
    nint Area();
    nint Perimeter();
}

partial struct Rect {
    internal nint w, h;
}
partial struct Circle {
    internal nint r;
}
partial struct Tri {
    internal nint a, b, c;
}

} partial class mainᴛRect {

public static nint Area(this Rect r) { return r.w * r.h; }
public static nint Perimeter(this Rect r) { return 2 * (r.w + r.h); }

} partial class mainᴛCircle {

public static nint Area(this Circle c) { return 3 * c.r * c.r; }
public static nint Perimeter(this Circle c) { return 6 * c.r; }

} partial class mainᴛTri {

public static nint Area(this Tri t) { return t.a * t.b / 2; }
public static nint Perimeter(this Tri t) { return t.a + t.b + t.c; }

} partial class main_package {

internal static nint run(nint n) {
    var shapes = slice<Shape>([new Rect(3, 4), new Circle(2), new Tri(6, 3, 7), new Rect(1, 9), new Circle(5), new Tri(4, 4, 6)]);
    nint total = 0;

    for (nint i = 0; i < n; i++) {
        var s = shapes[i % len(shapes)];

        total += s.Area();
        total += s.Perimeter();

        var (c, ok) = s._<Circle>(ᐧ); if (ok) {
            total += c.r;
        }

        switch (s.type()) {
        case Rect v: {
            total += v.w;
            break;
        }
        case Circle v: {
            total += v.r;
            break;
        }
        case Tri v: {
            total += v.c;
            break;
        }}
    }

    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(20000000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
