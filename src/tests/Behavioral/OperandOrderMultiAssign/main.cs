namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    define();
    arrays();
    generic<array<nint>, ᴀ2>("array", array<nint>([1, 2]), array<nint>([3, 4]));
    generic<cell, ᴀnone>("struct", new cell(1, array<nint>([2, 3])), new cell(4, array<nint>([5, 6])));
    generic<@string, ᴀnone>("text", (@string)"a", (@string)"b");
    several();
    words();
}

internal static partial void define() {
    nint b = 1;
    [GoFunc("define.func1")] nint setB() {
        b = 10;
        return 2;
    }
    var evalᴛ1 = setB();
    nint m1 = b;
    nint m2 = evalᴛ1;
    fmt.Println("define:", m1, m2);

    b = 1;
    nint n1 = default, n2 = default;
    var evalᴛ2 = setB();
    (n1, n2) = (b, evalᴛ2);
    fmt.Println("assign:", n1, n2);

    nint x = 1;
    nint y = 5;
    [GoFunc("define.func2")] nint setY() {
        x = 10;
        return y;
    }
    (x, y) = (setY(), x);
    fmt.Println("swap through a call:", x, y);
}

} // end main_package
