namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct node {
    internal nint n;
}
partial struct ptr /*ж<node>*/;
partial struct ints /*[]nint*/;
partial struct table /*map[@string, nint]*/;
partial struct pipe /*chan nint*/;
partial struct four /*[4]nint*/;

internal static void takePtr(ref node p, channel<bool> done) {
    p.n++;
    done.ᐸꟷ(true);
}

internal static void takeInts(slice<nint> s, map<@string, nint> m) {
    s[0]++;
    m["a"]++;
}

internal static void takeNamed(ints s, table m, ptr p, four a) {
    a = a.Clone();

    s[0]++;
    m["a"]++;
    p.n++;
    a[0] = 9;
}

internal static void takeChan(channel<nint> c, /*[4]*/ array<nint> a, channel<bool> w) {
    a = a.Clone();

    c.ᐸꟷ(a[1]);
    a[1] = 7;
    w.ᐸꟷ(true);
}

internal static void rest(ref node p, params ꓸꓸꓸnint vsʗp) {
    var vs = vsʗp.sslice();

    p.n += len(vs);
}

partial struct holder {
}

internal static void take(this holder _, ж<node> Ꮡp, slice<nint> s) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n += s[0];
}

internal static partial void run(ptr p, ints s, table m, pipe c, four a) { GoFrame ᒐ = default; try {
    a = a.Clone();

    var done = new channel<bool>(0);
    goǃ((ᴛ1, ᴛ2) => takePtr(ref ᴛ1.DerefOrNull(), ᴛ2), p, done);
    ᐸꟷ(done);
    goǃ(takeChan, (channel<nint>)(c), ((array<nint>)(a)).Clone(), done);
    fmt.Println(ᐸꟷ<nint>(c));
    ᐸꟷ(done);
    defer(takeInts, (slice<nint>)(s), (map<@string, nint>)(m), ref ᒐ);
    defer(takeNamed, (ints)((slice<nint>)s), (table)((map<@string, nint>)m), (ptr)((ж<node>)(p)), a.Clone(), ref ᒐ);
    defer(ᴛ1 => rest(ref ᴛ1.DerefOrNull(), 1, 2), p, ref ᒐ);
    defer((ᴛ1, ᴛ2) => rest(ref ᴛ1.DerefOrNull(), ᴛ2.ꓸꓸꓸ), p, s, ref ᒐ);
    ref var h = ref heap(new holder(), out var Ꮡh);
    var hʗ1 = h;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.take(ᴛ1, ᴛ2), hʗ1, p, s, ref ᒐ);
    defer([GoFunc("run.func1")] (ж<node> q) => {
        q.n++;
    }, (ж<node>)(p), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void calls() {
    var (p, s, m, c, a) = (new ptr(Ꮡ(new node())), new ints(new nint[]{1, 2}.slice()), new table(new map<@string, nint>{}), new pipe(0), new four(new nint[]{1, 2, 3, 4}.array()));
    run(p, s, m, c, a);
    fmt.Println(p.n, s, m, a);
}

} // end main_package
