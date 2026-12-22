namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct point {
    internal int64 x, y;
}

internal static @string String(this point p) { return fmt.Sprint(p.x, "/", p.y); }
// type _ [16 - unsafe.Sizeof(point{})]byte
// type _ [unsafe.Sizeof(point{}) - 16]byte
// type _ point // a comment beside it
// type _ struct { point; n int // a comment inside it }
// type _ int
// type _ = point
// type _ interface{ String() string }
// type _ func(point) string
// type _ map[string]*point
// type _[T any] struct{ item T }

internal partial struct local_pair /*dyn*/ {
    internal point a, b;
}

internal static @string local() {
    // type _ int
    // type _ struct{ n int }

    return fmt.Sprint(new local_pair(new point(1, 2), new point(3, 4)));
}

internal static void main() {
    _ = new point(5, 6);
    fmt.Println(new point(7, 8), local());
}

} // end main_package
