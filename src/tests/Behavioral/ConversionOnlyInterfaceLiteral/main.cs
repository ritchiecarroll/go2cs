namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct v {
    internal nint n;
}

internal static @string String(this v x) { return fmt.Sprint("v", x.n); }
internal static nint Foo(this v x) { return x.n + 1; }

partial struct p {
    internal nint n;
}

internal static @string String(this ref p x) { return fmt.Sprint("p", x.n); }

internal partial interface main_type /*dyn*/ {
    @string String();
}

internal partial interface main_d /*dyn*/ {
    nint Foo();
}

internal static partial void main() {
    fmt.Println(((main_type)(new v(1))).String());

    var (s, ok) = ((main_type)(new v(2)))._<fmt.Stringer>(ᐧ);
    fmt.Println(s, ok);

    var c = (main_d)(new v(3));
    main_d d = new v(3);
    fmt.Println(c.Foo(), d.Foo());

    switch (((main_type)(new pжmain_type(Ꮡ(new p(5))))).type()) {
    case v t: {
        fmt.Println("v", t.n);
        break;
    }
    case ж<p> t: {
        fmt.Println("*p", t.n);
        break;
    }}

    besideDefined(new total(4, 5));
}

partial interface adder {
    nint Sum();
}

partial struct total {
    internal nint a, b;
}

internal static nint Sum(this total t) { return t.a + t.b; }

internal partial interface besideDefined_type /*dyn*/ {
    nint Sum();
}

internal static partial void besideDefined(total t) {
    adder a = t;
    fmt.Println(a.Sum(), ((besideDefined_type)(t)).Sum());

    switch (((besideDefined_type)(adderᴠbesideDefined_type.ᐧFrom(a))).type()) {
    case total y: {
        fmt.Println("total", y.b);
        break;
    }}
}

} // end main_package
