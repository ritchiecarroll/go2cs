namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static UntypedFloat tenth => 0.1;
internal static UntypedFloat half => 0.5;
internal static UntypedFloat two53 => 9007199254740992.0;
internal static UntypedComplex i2 => /* 2i */ 2D.i();
internal static UntypedComplex a => /* 1 + 2i */ 1D + 2D.i();
internal static UntypedComplex b => /* 1 - 2i */ 1D + -2D.i();

partial struct temp /*num:float32*/;
partial struct phase /*num:complex64*/;

internal static @string name(float32 f) {
    switch (f) {
    case var ᴛ when ᴛ == (float32)half: {
        return "half";
    }
    case var ᴛ when ᴛ == (float32)tenth: {
        return "tenth";
    }}

    return "none";
}

internal static void main() {
    fmt.Println(name(0.1F), name(0.5F), name(0.2F));

    var f = (float32)0.1F;
    var matchᴛ1 = false;
    if (f == (float32)tenth || f == (float32)half) { matchᴛ1 = true;
        fmt.Println("tenth");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && f == (float32)Δmath.Pi) {
        fmt.Println("and on");
    }
    else if (!matchᴛ1) { /* default: */
        fmt.Println("none");
    }

    var t = (temp)0.1F;
    switch (t) {
    case var ᴛ when ᴛ == (float32)tenth: {
        fmt.Println("temp");
        break;
    }}

    var n = (int64)(9007199254740993L);
    switch (n) {
    case var ᴛ when ᴛ == (int64)two53: {
        fmt.Println("rounded");
        break;
    }
    case var ᴛ when ᴛ == 9007199254740993L: {
        fmt.Println("exact");
        break;
    }}

    var m = new map<float32, nint>{[tenth] = 1};
    var c = new channel<float32>(1);
    c.ᐸꟷ(tenth);
    var evalᴛ1 = ᐸꟷ(c);
    fmt.Println(m[f], m[tenth], evalᴛ1 == f, f == (float32)tenth, min(f, (float32)(tenth)) == f, max((float32)(tenth), f) == f);

    if ((complex128)i2 != 2D.i() || (complex128)(/* i2 * i2 */ -4D + 0D.i()) != -4) {
        fmt.Println("no");
    }
    fmt.Println(a == b, a != b, (complex128)(/* a + b */ 2D + 0D.i()) == 2, 2D.i() == (complex128)i2, (complex128)i2 == 2, (complex128)a == 1D + 2D.i());

    var x = complex(1D, 2D);
    fmt.Println(x == (complex128)a, x != (complex128)b, (complex128)a == x, (complex128)a != x, x == (complex128)(/* a + b */ 2D + 0D.i()), x * (complex128)a, (complex128)i2 - x);
    var y = (complex64)x;
    fmt.Println(y == (complex64)a, (complex64)a != y, y == (complex64)i2);
    var z = (phase)y;
    fmt.Println(z == (phase)a, (phase)a != z, z * (phase)i2);
    switch (x) {
    case var ᴛ when ᴛ == (complex128)i2 || ᴛ == (complex128)a: {
        fmt.Println("a");
        break;
    }}

}

} // end main_package
