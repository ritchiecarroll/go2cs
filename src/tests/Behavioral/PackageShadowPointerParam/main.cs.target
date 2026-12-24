namespace go;

using fmt = fmt_package;
using Δio = io_package;
using ꓸꓸꓸжbox = variadic<ж<main_package.box>>;

partial class main_package {

partial struct box {
    internal nint n;
}

internal static nint helper(ref box b) { return b.n; }

internal static nint consume(ref box ioΔ1, Δio.Writer w) {
    _ = w;
    var evalᴛ1 = helper(ref ioΔ1);
    return ioΔ1.n + evalᴛ1;
}

internal static nint combine(Δio.Writer ioΔ1, ref box p) {
    _ = ioΔ1;
    return p.n * 2;
}

internal static (nint, ж<box>) repoint(Δio.Writer w, ж<box> Ꮡio, slice<ж<box>> all) {
    ref var ioΔ1 = ref Ꮡio.DerefOrNull();

    foreach (var (_, b) in range(all)) {
        if (b.n > ioΔ1.n) {
            Ꮡio = b; ioΔ1 = ref Ꮡio.DerefOrNull();
        }
    }

    _ = w;
    Ꮡio = Ꮡ(new box(n: ioΔ1.n + 1)); ioΔ1 = ref Ꮡio.DerefOrNull();
    nint extra = 10;
    return (ioΔ1.n + extra, Ꮡio);
}

internal static Func<nint> spread(Δio.Writer w, params ꓸꓸꓸжbox ioʗp) {
    var ioΔ1 = ioʗp.slice();

    _ = w;
    var ioʗ1 = ioΔ1;
    return [GoFunc("spread.func1")] () => {
        if (len(ioʗ1) == 0) {
            return -1;
        }
        return ioʗ1[len(ioʗ1) - 1].n;
    };
}

internal static partial void main() {
    var (n, last) = repoint(default, Ꮡ(new box(n: 1)), [Ꮡ(new box(n: 3)), Ꮡ(new box(n: 2))]);
    var evalᴛ1 = spread(default);
    var evalᴛ2 = evalᴛ1();
    var evalᴛ3 = spread(default, Ꮡ(new box(n: 5)), last);
    var evalᴛ4 = evalᴛ3();
    fmt.Println(n, last.n, evalᴛ2, evalᴛ4);
    var b = new box(n: 7);
    fmt.Println(consume(ref b, default));
    fmt.Println(combine(default, ref b));
}

} // end main_package
