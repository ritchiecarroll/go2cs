namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedFloat gPi => 3.141592653589793;

internal partial struct main_meters /*num:float32*/;

internal static void main() {
    complex64 c64 = complex(2.5F, -3.5F);
    complex64 c64b = 2.5F + -3.5F.i();
    float32 a = 2.5F;
    float32 b = -3.5F;
    float32 nested = -(1.5F + 2.0F);
    float32 quo = 7.0F / 2.0F;
    complex128 c128 = 2.5D + -3.5D.i();
    complex128 prec = 0.1D + 0.1D.i();
    float32 minf = min(1.5F, -2.5F);
    float32 maxf = max(1.5F, -2.5F);
    float32 re = real(2.5F + -3.5F.i());
    float32 im = imag(complex(2.5F, -3.5F));
    main_meters dist = -1.5F;

    complex128 cprod = /* 1i * gPi */ 3.141592653589793D.i();
    complex128 cprod2 = /* gPi * 2i */ 6.283185307179586D.i();
    complex128 csum = /* 1i + gPi */ 3.141592653589793D + 1D.i();

    fmt.Println(real(c64), imag(c64));
    fmt.Println(real(c64b), imag(c64b));
    fmt.Println(a, b);
    fmt.Println(nested);
    fmt.Println(quo);
    fmt.Println(real(c128), imag(c128));
    fmt.Println(real(prec), imag(prec));
    fmt.Println(minf, maxf);
    fmt.Println(re, im);
    fmt.Println(dist);
    fmt.Println(real(cprod), imag(cprod));
    fmt.Println(real(cprod2), imag(cprod2));
    fmt.Println(real(csum), imag(csum));
}

} // end main_package
