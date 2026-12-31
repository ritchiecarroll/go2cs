namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedComplex third => /* 1.0/3 + 2i/3 */ 0.3333333333333333D + 0.6666666666666666D.i();
internal static complex64 typed => /* 1.0/3 + 2i/3 */ 0.33333334F + 0.6666667F.i();
internal static UntypedInt whole => 5;

partial struct ratio /*num:float32*/;

internal static void show(any x) { fmt.Printf("%T %v\n"u8, x, x); }

internal static void main() {
    UntypedComplex local = /* 0.1 + 0.2i */ 0.1D + 0.2D.i();
    fmt.Println(real((complex128)third), imag((complex128)third), real((complex128)(/* third + local */ 0.43333333333333335D + 0.8666666666666667D.i())), imag((complex128)(-third)));
    show(real((complex128)third));
    show(imag((complex128)local));
    show(real((complex128)((rune)'a')));
    show(imag(2D.i()));
    show(real((complex128)whole));
    show(real(0.3333333333333333D + 0D.i()));
    show(real(typed));
    show(imag(typed));

    float64 x = /* real(third) */ 0.3333333333333333D;
    float32 f = /* imag(third) */ 0.6666667F;
    ratio r = ((ratio)(/* real(third) */ 0.33333334F));
    show(x);
    show(f);
    show(r);
    show(/* real(third) */ 0.33333334F);
    show((float64)(/* 2 * real(third) */ 0.6666666666666666D));
    show(x * /* real(third) */ 0.3333333333333333D);
    show(f * /* imag(third) */ 0.6666667F);

    var list = slice<any>([real((complex128)third), imag((complex128)third)]);
    var floats = slice<float64>([real((complex128)third), imag((complex128)third)]);
    fmt.Println(list, floats, min(real((complex128)third), x), x == /* real(third) */ 0.3333333333333333D);

    complex128 v = complex((float64)(real((complex128)third)), (float64)2D);
    show(v);
    show(real(v));
    var v64 = (complex64)v;
    show(real(v64));

    writtenParts();
}

} // end main_package
