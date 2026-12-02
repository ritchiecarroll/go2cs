namespace go;

using fmt = fmt_package;

partial class main_package {

public static nint A;
internal static void initᴛA() { A = f("A", B + 1); }
public static nint B = f("B", 1);
public static nint X;
internal static void initᴛX() { X = f("X", 0); }

internal static nint f(@string name, nint v) {
    fmt.Println("init var", name, v);
    return v;
}

internal static void init() { fmt.Println("init", A, B, X); }

internal static void main() {
    fmt.Println("main", A, B, X);
}

} // end main_package
