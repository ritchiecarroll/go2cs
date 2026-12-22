namespace go;

using fmt = fmt_package;
using lib = PointerUnnamedArrayElemMethod.lib_package;
using PointerUnnamedArrayElemMethod;

partial class main_package {

partial struct local {
    internal nint n;
}

internal static ж<local> set(this ж<local> Ꮡv, ж<local> Ꮡx) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();

    v.n = x.n;
    return Ꮡv;
}

internal static void bump(this ref local v, nint k) { v.n += k; }

internal static void sameDirect(/*[3]*/ ж<array<local>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.at<local>(0).set(Ꮡ(new local(n: 10)));
    Ꮡ(e).at<local>(1).set(Ꮡ(new local(n: 11)));
    foreach (var i in range(/* e */ 3)) {
        if (i == 2) {
            Ꮡe.at<local>(i).set(Ꮡ(new local(n: 12)));
        }
    }
    var p = Ꮡe.at<local>(0).set(Ꮡ(new local(n: 20)));
    p.bump(5);
}

internal static void sameRef(/*[3]*/ ж<array<local>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.at<local>(0).bump(1);
    (e)[1].bump(2);
    foreach (var i in range(/* e */ 3)) {
        Ꮡe.at<local>(i).bump(100);
    }
}

internal static void crossDirect(/*[3]*/ ж<array<lib.Elem>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.at<lib.Elem>(0).Set(Ꮡ(new lib.Elem(N: 30)));
    Ꮡ(e).at<lib.Elem>(1).Set(Ꮡ(new lib.Elem(N: 31)));
    foreach (var i in range(/* e */ 3)) {
        if (i == 2) {
            Ꮡe.at<lib.Elem>(i).Set(Ꮡ(new lib.Elem(N: 32)));
        }
    }
    var p = Ꮡe.at<lib.Elem>(1).Set(Ꮡ(new lib.Elem(N: 40)));
    p.Bump(7);
}

internal static void crossRef(/*[3]*/ ж<array<lib.Elem>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.at<lib.Elem>(0).Bump(1);
    (e)[1].Bump(2);
    foreach (var i in range(/* e */ 3)) {
        Ꮡe.at<lib.Elem>(i).Bump(100);
    }
}

internal static void main() {
    ref var a = ref heap(new array<local>(3), out var Ꮡa);
    sameDirect(Ꮡa);
    fmt.Println("same direct:", a[0].n, a[1].n, a[2].n);
    sameRef(Ꮡa);
    fmt.Println("same ref:", a[0].n, a[1].n, a[2].n);

    ref var b = ref heap(new array<lib.Elem>(3), out var Ꮡb);
    crossDirect(Ꮡb);
    fmt.Println("cross direct:", b[0].N, b[1].N, b[2].N);
    crossRef(Ꮡb);
    fmt.Println("cross ref:", b[0].N, b[1].N, b[2].N);

    lib.Fill(Ꮡb, 50);
    fmt.Println("lib fill:", b[0].N, b[1].N, b[2].N);

    var pa = Ꮡa;
    pa.at<local>(2).set(Ꮡ(new local(n: 99)));
    fmt.Println("local pointer:", a[2].n);
}

} // end main_package
