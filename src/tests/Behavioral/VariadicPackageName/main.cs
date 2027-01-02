namespace go;

using fmt = fmt_package;
using meta = VariadicPackageName.meta_package;
using VariadicPackageName;
using ꓸꓸꓸmetaꓸMeta = variadic<VariadicPackageName.meta_package.Meta>;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct writer {
    internal nint n;
}

internal static error add(this ref writer w, nint @ref, params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp.slice();

    foreach (var (ix, m) in range(metaΔ1)) {
        w.n += ix * m.Ref;
    }
    if (len(metaΔ1) > 0) {
        var m = metaΔ1[0];
        w.n += m.Ref * @ref;
        foreach (var (_, mΔ1) in range(metaΔ1[1..])) {
            w.n += mΔ1.Ref;
        }
    }
    return default;
}

internal static nint plain(meta.Meta metaΔ1) {
    metaΔ1.Ref++;
    return metaΔ1.Ref;
}

internal static error forward(ж<writer> Ꮡw, params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp;
    ref var w = ref Ꮡw.DerefOrNull();

    return w.add(3, metaΔ1.ꓸꓸꓸ);
}

internal static slice<meta.Meta> keep(params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp.slice();

    metaΔ1 = append(metaΔ1, metaΔ1[0]);
    metaΔ1[0].Ref = 50;
    return metaΔ1;
}

internal static ж<meta.Meta> addr(params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp.slice();

    var p = Ꮡ(metaΔ1, 0);
    p.Ref++;
    return p;
}

internal static Func<nint> capture(params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp.slice();

    var metaʗ1 = metaΔ1;
    return [GoFunc("capture.func1")] () => len(metaʗ1);
}

internal static nint generic<T>(params variadic<T> fmtʗp) {
    var fmt = fmtʗp.sslice();

    return len(fmt);
}

internal static partial nint /*sum*/ blocking(channel<nint> ch, params ꓸꓸꓸmetaꓸMeta metaʗp) {
    nint sum = default;
    var metaΔ1 = metaʗp.slice();

    var chʗ1 = ch;
    var metaʗ1 = metaΔ1;
    goǃ([GoFunc("blocking.func1")] () => {
        foreach (var (_, vᴛ1) in range(metaʗ1)) {
            ref var m = ref heap(new meta.Meta(), out var Ꮡm);
            m = vᴛ1;

            chʗ1.ᐸꟷ(m.Ref);
        }
        close(chʗ1);
    });
    foreach (var v in ch) {
        sum += v * len(metaΔ1);
    }
    return sum;
}

partial interface adder {
    error add(nint @ref, params ꓸꓸꓸmetaꓸMeta metaʗp);
}

internal static partial error through(adder a, params ꓸꓸꓸmetaꓸMeta metaʗp) {
    var metaΔ1 = metaʗp;

    return a.add(1, metaΔ1.ꓸꓸꓸ);
}

internal static nint /*sum*/ shadowed(params ꓸꓸꓸnint metaʗp) {
    nint sum = default;
    var meta = metaʗp.sslice();

    foreach (var (_, m) in range(meta)) {
        nint metaΔ1 = m * 2;
        sum += metaΔ1;
    }
    return sum;
}

internal static partial void main() {
    var w = Ꮡ(new writer());
    fmt.Println(w.add(2, new meta.Meta(Ref: 1), new meta.Meta(Ref: 5)), w.n);
    fmt.Println(plain(new meta.Meta(Ref: 4)), forward(w, new meta.Meta(Ref: 1)), w.n);
    var s = slice<meta.Meta>([new(Ref: 7), new(Ref: 8)]);
    var evalᴛ1 = keep(s.ꓸꓸꓸ);
    var evalᴛ2 = addr(s.ꓸꓸꓸ);
    var evalᴛ3 = capture(s.ꓸꓸꓸ);
    var evalᴛ4 = evalᴛ3();
    var evalᴛ5 = generic<nint>(1, 2);
    var evalᴛ6 = shadowed(1, 2, 3);
    fmt.Println(evalᴛ1, s, evalᴛ2.Value, s, evalᴛ4, evalᴛ5, evalᴛ6);
    fmt.Println(blocking(new channel<nint>(0), s.ꓸꓸꓸ), through(new writerжadder(w), s.ꓸꓸꓸ), w.n);
    [GoFunc("main.func1")] nint f(params ꓸꓸꓸmetaꓸMeta metaΔ1ʗp) {
        var metaΔ1 = metaΔ1ʗp.sslice();
        return metaΔ1[len(metaΔ1) - 1].Ref;
    }
    fmt.Println(f(s.ꓸꓸꓸ), meta.Zero());
}

} // end main_package
