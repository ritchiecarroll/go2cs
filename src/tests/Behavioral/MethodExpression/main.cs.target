namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static nint add(this ref counter c, nint d) {
    c.n += d;
    return c.n;
}

internal static nint get(this counter c) { return c.n; }

internal static partial void main() {
    var f = ((Func<ж<counter>, nint, nint>)(main_package.add));
    var c = Ꮡ(new counter(n: 10));
    fmt.Println(f(c, 5));
    fmt.Println(f(c, 2));
    var cv = c.Value;
    fmt.Println(cv.get());

    var g = ((Func<counter, nint>)(main_package.get));
    fmt.Println(g(c.Value));

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] nint apply(Func<ж<counter>, nint, nint> fn, ж<counter> @base, nint dΔ1) => fn(@base, dΔ1);
    fmt.Println(apply(((Func<ж<counter>, nint, nint>)(main_package.add)), c, 3));
    fmt.Println(g(c.Value));

    Func<nint, nint> bump = c.add;
    fmt.Println(bump(4));
    fmt.Println(bump(1));
    fmt.Println(g(c.Value));

    dispatcher d = default;
    var recvʗ1 = new reader(readTen);
    d.compute = [GoWrapper("reader.sum-fm")] (nint p1) => recvʗ1.sum(p1);
    fmt.Println(d.compute(3));

    var sh = new shifter(delta: 2);
    var shʗ1 = sh;
    fmt.Println((@string)mapRunes([GoWrapper("shifter.shift-fm")] (rune p1) => shʗ1.shift(p1), slice<rune>((@string)"AB")));
}

partial struct shifter {
    internal rune delta;
}

internal static rune shift(this shifter s, rune r) { return r + s.delta; }

internal static partial slice<rune> mapRunes(Func<rune, rune> f, slice<rune> rs) {
    var @out = new slice<rune>(len(rs));
    foreach (var (i, r) in range(rs)) {
        @out[i] = f(r);
    }
    return @out;
}

internal delegate nint reader();

internal static partial nint sum(this reader f, nint extra) { return f() + extra; }

partial struct dispatcher {
    internal Func<nint, nint> compute;
}

internal static nint readTen() { return 10; }

} // end main_package
