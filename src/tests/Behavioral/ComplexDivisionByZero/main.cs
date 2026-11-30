namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial struct C /*num:complex128*/;

partial struct C64 /*num:complex64*/;

internal static void main() {
    var (inf, nan) = (Δmath.Inf(1), Δmath.NaN());
    complex128 z = default;
    fmt.Println("complex128 / 0:", complex(1D, 0D) / z, complex(0D, 1D) / z, complex(1D, 1D) / z, complex(-1D, 2D) / z, z / z);

    complex64 z64 = default;
    fmt.Println("complex64 / 0:", (complex64)complex(1F, 0F) / z64, (complex64)complex(0F, 1F) / z64, (complex64)complex(1F, 1F) / z64, z64 / z64);

    fmt.Println("inf / finite:", complex(inf, 0D) / complex(1D, 1D), complex(0D, -inf) / complex(2D, 0D), complex(inf, inf) / complex(1D, 1D));
    fmt.Println("finite / inf:", complex(1D, 1D) / complex(inf, inf), complex(3D, 4D) / complex(inf, 0D), complex(1D, 1D) / complex(0D, -inf));
    fmt.Println("nan parts:", complex(nan, 1D) / z, complex(nan, nan) / z, complex(1D, 1D) / complex(nan, 0D));

    var q = complex(1D, 0D);
    q /= z;
    var q64 = (complex64)complex(0F, -1F);
    q64 /= z64;
    fmt.Println("assign:", q, q64);

    fmt.Println("named:", ((C)complex(1D, 0D)) / ((C)z), ((C64)complex(0F, 1F)) / ((C64)z64), ((C)complex(inf, 0D)) / ((C)complex(1D, 1D)));

    fmt.Println("near:", 0.44D + 0.08D.i(), 0.44F + 0.08F.i(), -3.176470588235294D + 2.7058823529411766D.i(),
        1D + 0D.i(), -1D.i());
}

} // end main_package
