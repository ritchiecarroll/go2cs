namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct rec {
    internal nint n;
}

internal static void main() {
    var s = new slice<rec>(2, 4);
    var a = new rec[]{}.array(3);
    nint k = 0;
    {
        var sΔ1 = new slice<rec>(3, 4);
        nint kΔ1 = 2;
        sΔ1[..4][3].n = 7;
        sΔ1[1].n = 5;
        sΔ1[1..][0].n++;
        sΔ1.slice(0, 4, 4)[2].n += 40;
        sΔ1.slice(0, kΔ1)[0].n = 1;
        fmt.Println("inner s:", sΔ1[..4][3].n, sΔ1[1].n, sΔ1[2].n, sΔ1[0].n, kΔ1);

        var aΔ1 = new rec[]{}.array(3);
        aΔ1[..][1].n = 9;
        fmt.Println("inner a:", aΔ1[1].n);
    }
    fmt.Println("outer s:", s[..4][3].n, s[1].n, s[..4][2].n, s[0].n, k);
    fmt.Println("outer a:", a[1].n);
}

} // end main_package
