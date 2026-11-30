namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string first = note("first");
internal static slice<nint> table = build();

internal static @string note(@string s) {
    fmt.Println("init var", s);
    return s;
}

internal static slice<nint> build() {
    fmt.Println("building table");
    throw panic("table cannot be built");
}

[GoInit] internal static void init() { fmt.Println("init must not run"); }

internal static void main() { fmt.Println("main must not run", first, len(table)); }

} // end main_package
