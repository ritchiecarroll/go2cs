namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct item {
    internal nint n;
}

internal static void f(ref item p) { p.n++; }

internal static void g(ref nint p) { p += 10; }

internal static void h(ref ж<item> p) { (p).n += 100; }

internal static void param(ж<item> pʗp, ж<nint> q) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    f(ref (p.nilcheck()).DerefOrNull());
    g(ref (q.nilcheck()).DerefOrNull());
    h(ref p);
    var x = p.nilcheck();
    x.n++;
    ж<item> y = p.nilcheck();
    f(ref (y).DerefOrNull());
}

internal static ж<item> self(this ж<item> Ꮡp) { return Ꮡp.nilcheck(); }

internal static void plain() {
    ref var v = ref heap<item>(out var Ꮡv);
    v = new item();
    ref var i = ref heap<nint>(out var Ꮡi);
    i = 1;
    var (p, q) = (Ꮡv, Ꮡi);
    f(ref (p.nilcheck()).DerefOrNull());
    g(ref (q.nilcheck()).DerefOrNull());
    param(p, q);
    f(ref (p.self()).DerefOrNull());
    fmt.Println(v.n, i, p.nilcheck() == p);
}

partial struct node {
    internal nint n;
    internal ж<node> next;
}

internal static void inc(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
}

internal static void Inc(this ref node p) { p.n++; }
internal static bool again(this ж<node> Ꮡp) { return Ꮡp.nilcheck() == Ꮡp; }

internal static void pass(this ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    inc(Ꮡp.nilcheck());
    (Ꮡp.nilcheck()).Inc();
    inc(p.next.nilcheck());
}

internal static partial void both(this ж<node> Ꮡp, Action<ж<node>> f) { f(Ꮡp.nilcheck()); }

internal static void link(this ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.next.next = Ꮡp.nilcheck();
}

internal static void forward(ж<node> p) { inc(p.nilcheck()); }
internal static void paren(ж<node> p) { inc((p.nilcheck())); }
internal static void method(ж<node> p) { (p.nilcheck()).Inc(); }
internal static nint field(ж<node> p) { return (p.nilcheck()).n; }
internal static bool compare(ж<node> p, ж<node> q) { return p.nilcheck() == q.nilcheck(); }
internal static slice<ж<node>> store(ж<node> p) { return [p.nilcheck()]; }

internal static Action capture(ж<node> p) {
    return [GoFunc("capture.func1")] () => {
        inc(p.nilcheck());
    };
}

internal static ж<T> gen<T>(ж<T> p, T v) {
    global::go.golib.GoValueAssign.CopyInto(ref (p.nilcheck()).ValueSlot, v);
    return p.nilcheck();
}

internal static void deferred(ж<node> Ꮡp) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer(inc, Ꮡp.nilcheck(), ref ᒐ);
    p.n *= 2;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint arr(/*[3]*/ ж<array<nint>> p) {
    var q = p.nilcheck();
    q.Value[1] = 7;
    return /* len(&*p) */ 3;
}

internal static void @double(ref ж<node> pp) {
    inc((pp).nilcheck());
    inc((pp).nilcheck());
}

internal static ж<node> /*r*/ named(ж<node> p) {
    ж<node> r = default;

    r = p.nilcheck();
    return r;
}

internal static partial void spawn(ж<node> p, channel<nint> c) {
    var cʗ1 = c;
    goǃ([GoFunc("spawn.func1")] (ж<node> q) => {
        inc(q);
        cʗ1.ᐸꟷ(q.n);
    }, p.nilcheck());
    ᐸꟷ(c);
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, recover() != nil);
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    plain();
    ref var a = ref heap<ж<node>>(Ꮡ(new node(n: 1, next: Ꮡ(new node(n: 10)))), out var Ꮡa);
    forward(a);
    paren(a);
    method(a);
    a.pass();
    a.both(inc);
    var evalᴛ1 = field(a);
    var evalᴛ2 = a.again();
    var evalᴛ3 = compare(a, a);
    var evalᴛ4 = compare(a, a.next);
    fmt.Println(a.n, a.next.n, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4);
    store(a)[0].n++;
    capture(a)();
    deferred(a);
    @double(ref a);
    named(a).n++;
    spawn(a, new channel<nint>(1));
    a.link();
    fmt.Println(a.n, a.next.next == a);
    ref var x = ref heap<nint>(1, out var Ꮡx);
    gen(Ꮡx, (nint)5).Value += 2;
    ref var v = ref heap<array<nint>>(new nint[]{}.array(3), out var Ꮡv);
    var evalᴛ5 = arr(Ꮡv);
    fmt.Println(x, evalᴛ5, v.Clone());
    ж<node> z = default;
    var zʗ1 = z;
    @try("local", [GoFunc("main.func1")] () => {
        inc(zʗ1.nilcheck());
    });
    var zʗ2 = z;
    @try("param", [GoFunc("main.func2")] () => {
        forward(zʗ2);
    });
    var zʗ3 = z;
    @try("return", [GoFunc("main.func3")] () => {
        named(zʗ3);
    });
    var zʗ4 = z;
    @try("receiver", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        zʗ4.both([GoFunc("main.func4.1")] (ж<node> _) => {
        });
    });
}

} // end main_package
