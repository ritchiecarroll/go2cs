namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void scale(complex128 beta, slice<complex128> c) {
    switch (ᐧ) {
    case {} when beta == 0D: {
        foreach (var j in range(len(c))) {
            c[j] = 0D;
        }
        break;
    }
    case {} when beta != 1D: {
        foreach (var j in range(len(c))) {
            c[j] *= beta;
        }
        break;
    }}

}

internal static void scale64(complex64 beta, slice<complex64> c) {
    switch (ᐧ) {
    case {} when beta == 0F: {
        c[0] = 0F;
        break;
    }
    case {} when beta != 1F: {
        c[0] *= beta;
        break;
    }}

}

internal static void main() {
    var c = slice<complex128>([1D, 2D.i(), 3D]);
    scale(2D, c);
    fmt.Println(c);
    scale(1D, c);
    fmt.Println(c);
    scale(0D, c);
    fmt.Println(c);
    var d = slice<complex64>([3F + 1F.i()]);
    scale64(2F.i(), d);
    fmt.Println(d);
    scale64(0F, d);
    fmt.Println(d);
}

internal static @string tagged(complex128 c) {
    switch (c) {
    case var ᴛ when ᴛ == 0D: {
        return "zero";
    }
    case var ᴛ when ᴛ == 1D || ᴛ == 1D.i(): {
        return "unit";
    }
    case var ᴛ when ᴛ == complex(2D, 3D): {
        return "two-three";
    }}

    return "other";
}

internal static @string multi(complex64 c) {
    switch (ᐧ) {
    case {} when c == 0F || c == 1F: {
        return "small";
    }
    case {} when c != 2F.i(): {
        return "not-2i";
    }}

    return "2i";
}

internal static @string iface(any v) {
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, 1D + 2D.i()): {
        return "c128";
    }
    case var ᴛ when AreEqual(ᴛ, (complex64)3F.i()): {
        return "c64";
    }}

    return "other";
}

internal static void init() {
    fmt.Println(tagged(0D), tagged(1D.i()), tagged(2D + 3D.i()), tagged(5D));
    fmt.Println(iface(1D + 2D.i()), iface((complex64)3F.i()), iface((complex64)(1F + 2F.i())), iface((nint)5));
    fmt.Println(multi(1F), multi(3F), multi(2F.i()));
}

} // end main_package
