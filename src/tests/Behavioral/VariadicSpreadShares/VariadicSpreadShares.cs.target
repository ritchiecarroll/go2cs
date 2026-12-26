namespace go;

using fmt = fmt_package;
using ꓸꓸꓸH = variadic<main_package.H>;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static slice<nint> kept;

internal static void keep(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    kept = xs;
}

internal static slice<nint> ret(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    return xs;
}

internal static Action capture(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    var xsʗ1 = xs;
    return [GoFunc("capture.func1")] () => {
        xsʗ1[0] = 100;
    };
}

internal static void appendIn(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    xs = append(xs[..1], (nint)200);
}

internal static void copyIn(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    copy(xs, slice<nint>([300, 301]));
}

internal static void write(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    xs[1] = 400;
}

internal static void addr(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    var p = Ꮡ(xs, 0);
    p.Value = 500;
}

internal static void forward(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp;

    write(xs.ꓸꓸꓸ);
}

partial struct T {
}

internal static void mwrite(this T _, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    kept = xs;
    xs[0] = 600;
}

internal static void gwrite<E>(E v, params variadic<E> xsʗp) {
    var xs = xsʗp.slice();

    global::go.golib.GoValueAssign.CopyInto(ref xs[0], v);
}

partial interface W {
    void iwrite(params ꓸꓸꓸnint xsʗp);
}

partial struct P {
}

internal static void iwrite(this ref P _, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    kept = xs;
    xs[2] = 800;
}

internal static nint writeThenLen(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    xs[0] = 900;
    return len(xs);
}

internal static nint capOf(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    return cap(xs);
}

internal static nint room(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    return cap(xs) - len(xs);
}

internal static nint copyOut(slice<nint> dst, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    return copy(dst, xs);
}

partial struct H {
    internal slice<nint> xs;
}

internal static void structWrite(params ꓸꓸꓸH xsʗp) {
    var xs = xsʗp.sslice();

    xs[0].xs = [5];
}

internal static nint readThenKeep(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    nint n = xs[0] + len(xs);
    keep(xs.ꓸꓸꓸ);
    return n;
}

internal static nint rangeThenKeep(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    keep(xs.ꓸꓸꓸ);
    return t;
}

internal static nint sum(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    nint t = 0;
    foreach (var (_, x) in range(xs)) {
        t += x;
    }
    return t;
}

internal static nint sumThenWrite(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    nint t = sum(xs.ꓸꓸꓸ);
    xs[0] = 50;
    return t;
}

partial struct S {
    internal array<nint> a = new(3);
}

internal static partial void main() {
    var s = slice<nint>([1, 2, 3]);
    keep(s.ꓸꓸꓸ);
    kept[0] = 10;
    fmt.Println("keep:", s);

    s = [1, 2, 3];
    var r = ret(s.ꓸꓸꓸ);
    r[0] = 20;
    fmt.Println("return:", s, Ꮡelem(r, 0) == Ꮡelem(s, 0));

    s = [1, 2, 3];
    capture(s.ꓸꓸꓸ)();
    fmt.Println("capture:", s);

    s = new slice<nint>(3, 5);
    appendIn(s.ꓸꓸꓸ);
    fmt.Println("append within cap:", s, s.slice(0, 3, 3)[..2], len(s[..4]), s[..4][3]);

    s = [1, 2, 3];
    copyIn(s.ꓸꓸꓸ);
    fmt.Println("copy:", s);

    s = [1, 2, 3];
    write(s.ꓸꓸꓸ);
    fmt.Println("write:", s);

    s = [1, 2, 3];
    addr(s.ꓸꓸꓸ);
    fmt.Println("addr:", s);

    s = [1, 2, 3];
    forward(s.ꓸꓸꓸ);
    fmt.Println("forward:", s);

    s = [1, 2, 3];
    new T().mwrite(s.ꓸꓸꓸ);
    fmt.Println("method:", s, kept[0]);

    s = [1, 2, 3];
    gwrite(700, s.ꓸꓸꓸ);
    fmt.Println("generic:", s);

    Actionꓸꓸꓸ<nint> f = write;
    s = [1, 2, 3];
    f(s.ꓸꓸꓸ);
    fmt.Println("func value:", s);

    W w = new PжW(Ꮡ(new P()));
    s = [1, 2, 3];
    w.iwrite(s.ꓸꓸꓸ);
    fmt.Println("interface:", s, kept[2]);

    Actionꓸꓸꓸ<nint> mv = (params ꓸꓸꓸnint p1) => new T().mwrite(p1);
    s = [1, 2, 3];
    mv(s.ꓸꓸꓸ);
    fmt.Println("method value:", s);

    s = [1, 2, 3];
    nint n = writeThenLen(s.ꓸꓸꓸ);
    fmt.Println("write then len:", s, n);

    s = [1, 2, 3];
    readThenKeep(s.ꓸꓸꓸ);
    kept[0] = 10;
    fmt.Println("read then keep:", s);

    s = [1, 2, 3];
    rangeThenKeep(s.ꓸꓸꓸ);
    kept[1] = 20;
    fmt.Println("range then keep:", s);

    array<nint> arr = new(3);
    keep(arr[..].ꓸꓸꓸ);
    kept[2] = 30;
    fmt.Println("array slice spread:", arr);

    S st = new();
    keep(st.a[..].ꓸꓸꓸ);
    kept[0] = 40;
    fmt.Println("field array spread:", st.a);

    s = [1, 2, 3];
    sumThenWrite(s.ꓸꓸꓸ);
    fmt.Println("sum then write:", s);

    s = [1, 2, 3, 4];
    keep(s[1..3].ꓸꓸꓸ);
    kept[0] = 60;
    fmt.Println("subslice spread:", s);

    s = new slice<nint>(2, 7);
    fmt.Println("cap:", capOf(s.ꓸꓸꓸ), capOf(s.slice(0, 1, 4).ꓸꓸꓸ), room(s.ꓸꓸꓸ));

    s = [1, 2, 3];
    var dst = new slice<nint>(2);
    fmt.Println("copy source:", copyOut(dst, s.ꓸꓸꓸ), dst);

    var hs = slice<H>([new(), new()]);
    structWrite(hs.ꓸꓸꓸ);
    fmt.Println("struct element field write:", hs);

    var lit = slice<nint>([1, 2, 3]);
    keep(lit[0], lit[1]);
    kept[0] = 9;
    fmt.Println("loose arguments stay private:", lit, kept);
}

} // end main_package
