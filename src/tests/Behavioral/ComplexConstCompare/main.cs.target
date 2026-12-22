namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedFloat x => 0.01;
internal static UntypedFloat tenth => 0.1;
internal static UntypedInt n => 2;
internal static UntypedComplex two => /* 2 + 0i */ 2D + 0D.i();
internal static UntypedComplex xi => /* 0.01i */ 0.01D.i();
internal static UntypedComplex xc => /* complex(0, x) */ 0.01D.i();
internal static UntypedComplex small => /* 5e-324i */ 5e-324D.i();
internal static UntypedComplex smaller => /* 4.9e-324i */ 5e-324D.i();

internal static complex128 typed => /* 0.3i */ 0.3D.i();

partial struct C /*num:complex128*/;

internal static C cc => /* 1 + 2i */ 1D + 2D.i();

internal static void main() {
    fmt.Println(xi == xc, /* xi != complex(0, x) */ false, /* xi == 0.01i */ true, /* complex(1, x) == 1+xi */ true, /* xi*3 == 0.03i */ true, /* xi*xi == -0.0001 */ true);
    fmt.Println(/* 4.9e-324i == 5e-324i */ false, /* small == smaller */ false, /* complex(tenth*3, 0) == 0.3 */ true, /* tenth*3 == 0.3+0i */ true, /* imag(xi) == x */ true);

    fmt.Println(/* n == xi */ false, /* xi == n */ false, /* n == two */ true, /* two != n */ false, /* 2+0i == n */ true, /* tenth == 0.1+0i */ true, /* xi == tenth */ false);

    fmt.Println(/* typed == complex(0, tenth*3) */ true, /* typed != complex(0, 0.1+0.2) */ false, /* complex64(0.1i) == complex(0, tenth) */ true);
    fmt.Println((complex128)xi == typed, typed != (complex128)xc, (complex128)two == typed, cc == (C)(1D + 2D.i()), cc != (C)xi, /* cc == C(complex(1, n)) */ true, (complex128)(/* tenth * 3 */ 0.3D + 0D.i()) == typed);

    fmt.Println(/* C(complex(1, tenth*3)) == 1+0.3i */ true, /* complex128(tenth*3) == 0.3+0i */ true, /* C(tenth*3) == 0.3 */ true, /* complex128((complex(tenth*3, 0))) != 0.3 */ false);

    const bool same = /* xi == complex(0, x) */ true;
    bool differ = xi != xc;

    if (same && !differ && !(/* xi == 1 */ false)) {
        fmt.Println("same");
    }

    switch (ᐧ) {
    case {} when /* xi == complex(0, x) */ true: {
        fmt.Println("case");
        break;
    }}

    var v = typed;
    fmt.Println(v == 0.3D.i(), v == typed, v == (complex128)xi);
}

} // end main_package
