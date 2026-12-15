namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct v {
    internal nint n;
}

internal static @string String(this v x) { return fmt.Sprint("v", x.n); }
internal static nint Foo(this v x) { return x.n + 1; }

internal partial interface main_type /*dyn*/ {
    @string String();
}

internal partial interface main_d /*dyn*/ {
    nint Foo();
}

internal static void main() {
    fmt.Println(((main_type)(new v(1))).String());

    var (s, ok) = ((main_type)(new v(2)))._<fmt.Stringer>(ᐧ);
    fmt.Println(s, ok);

    var c = (main_d)(new v(3));
    main_d d = new v(3);
    fmt.Println(c.Foo(), d.Foo());
}

} // end main_package
