namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    var q = slice<float64>([0D, /* 1 - .999 */ 0.001D, /* 1 - .99 */ 0.01D, /* 1 - .95 */ 0.05D]);
    var x = /* 0.1 + 0.2 */ 0.3D;
    var y = 1.5D * 2.0D;
    var z = 7 / 2 + .5D;
    float32 f = 0.1F + 0.2F;
    var w = /* (1 - .999) * 1000 */ 1D;
    fmt.Println(q, x, y, z, f, w);
    fmt.Println(q[1] == 0.001D, x == 0.3D, w == 1D, y == 3D, z == 3.5D);

    float32 s1 = /* 0.1 * (1 << 3) * 0.3 */ 0.24F;
    var s2 = (float32)(/* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000001F);
    float32 r = /* 0.1 * (17 % 9) * 0.3 */ 0.24F;
    float32 a = /* 0.1 * (12 &^ 4) * 0.3 */ 0.24F;
    var d = /* 0.1 * (6 >> 1) */ 0.3D;
    var k = 1.5D * (1 << 3);
    float32 c = 1.0F / (1 << 24);
    fmt.Println(s1, s2, r, a, d, k, c);
}

} // end main_package
