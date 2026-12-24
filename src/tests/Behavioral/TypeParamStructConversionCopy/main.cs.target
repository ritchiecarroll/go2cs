namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    public array<nint> A = new(2);
}

partial interface arr<ΔT> {
    //  Type constraints: ~struct{ A [2]int }
    // Derived operators: none
}

partial struct R {
    public array<nint> A = new(2);
}

internal static T conv<T>(S x)
    where T : /* arr */ new()
{
    x = x.ΔClone();

    var t = builtin.structcast<S, T>(x).ΔCopy();
    x.A[0] = 100;
    return t;
}

internal static T ret<T>(ref S p)
    where T : /* arr */ new()
{ return builtin.structcast<S, T>(p).ΔCopy(); }

internal static T /*t*/ named<T>(ref S p)
    where T : /* arr */ new()
{
    T t = builtin.GoZero<T>();

    t = builtin.structcast<S, T>(p).ΔCopy();
    return t;
}

internal static S store<T>(ref T p, S w)
    where T : /* arr */ new()
{
    w = w.ΔClone();

    p = builtin.structcast<S, T>(w).ΔCopy();
    w.A[0] = 100;
    return w.ΔClone();
}

internal static S elem<T>(slice<T> xs, S w)
    where T : /* arr */ new()
{
    w = w.ΔClone();

    xs[0] = builtin.structcast<S, T>(w).ΔCopy();
    w.A[0] = 100;
    return w.ΔClone();
}
internal static (slice<T>, map<@string, T>, /*[1]*/ array<T>) lits<T>(ref S p)
    where T : /* arr */ new()
{
    return (slice<T>([builtin.structcast<S, T>(p).ΔCopy()]), new map<@string, T>{["k"] = builtin.structcast<S, T>(p).ΔCopy()}, array<T>([builtin.structcast<S, T>(p).ΔCopy()]));
}
internal static void mapStore<T>(map<@string, T> m, ref S p)
    where T : /* arr */ new()
{ m["k"] = builtin.structcast<S, T>(p).ΔCopy(); }

partial struct box<T> {
    public T F;
}

internal static box<T> field<T>(ref S p)
    where T : /* arr */ new()
{
    var b = new box<T>();
    b.F = builtin.structcast<S, T>(p).ΔCopy();
    return b;
}

internal static box<T> fieldLit<T>(ref S p)
    where T : /* arr */ new()
{ return new box<T>(F: builtin.structcast<S, T>(p).ΔCopy()); }
internal static void send<T>(channel<T> ch, ref S p)
    where T : /* arr */ new()
{ ch.ᐸꟷ(builtin.structcast<S, T>(p).ΔCopy()); }
internal static any boxed<T>(ref S p)
    where T : /* arr */ new()
{ return ((any)builtin.structcast<S, T>(p).ΔCopy()); }
internal static C two<C, A>(ref A p)
    where C : /* arr */ new()
    where A : /* arr */ new()
{ return builtin.structcast<A, C>(p).ΔCopy(); }
internal static (C, A) twoVal<C, A>(A a)
    where C : /* arr */ new()
    where A : /* arr */ new()
{
    a = a.ΔCopy();

    var c = builtin.structcast<A, C>(a).ΔCopy();
    var b = c.ΔCopy();
    var d = builtin.structcast<C, A>(b).ΔCopy();
    return (c, d);
}
internal static S back<T>(ref T p)
    where T : /* arr */ new()
{ return builtin.structcast<T, S>(p).ΔClone(); }
internal partial struct backLit_R0 /*dyn*/ {
    public array<nint> A = new(2);
}

internal static backLit_R0 backLit<T>(ref T p)
    where T : /* arr */ new()
{ return builtin.structcast<T, backLit_R0>(p).ΔClone(); }
internal static slice<T> app<T>(slice<T> xs, ref S p)
    where T : /* arr */ new()
{ return append(xs, builtin.structcast<S, T>(p).ΔCopy()); }

internal static S use(S s) {
    s = s.ΔClone();

    s.A[0]++;
    return s.ΔClone();
}

internal static S arg<T>(ref T p)
    where T : /* arr */ new()
{ return use(builtin.structcast<T, S>(p)); }

internal static T set<T>(T t)
    where T : /* arr */ new()
{
    t = t.ΔCopy();

    return t;
}

internal static T argT<T>(ref S p)
    where T : /* arr */ new()
{ return set(builtin.structcast<S, T>(p)); }
internal static void defr<T>(ref S p, ж<T> @out)
    where T : /* arr */ new() { GoFrame ᒐ = default; try
{
    defer([GoFunc("defr[...].func1")] (T t) => {
        @out.ValueSlot = t.ΔCopy();
    }, builtin.structcast<S, T>(p).ΔCopy(), ref ᒐ);
    p.A[0] = 100;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static Func<T> clo<T>(ref S p)
    where T : /* arr */ new()
{
    var t = builtin.structcast<S, T>(p).ΔCopy();
    var tʗ1 = t;
    return [GoFunc("clo[...].func1")] () => tʗ1.ΔCopy();
}

partial struct gen<E> {
    public E V;
}
partial struct oth<E> {
    public E V;
}

internal partial struct lit_type<E> /*dyn*/ {
    public E V;
}

internal static H lit<E, H>(ref E p)
    where H : /* ~struct{V E} */ new()
{ return builtin.structcast<lit_type<E>, H>(new lit_type<E>(p.ΔCopy())); }
internal static H litVar<E, H>(ref gen<E> p)
    where H : /* ~struct{V E} */ new()
{ return builtin.structcast<gen<E>, H>(p).ΔCopy(); }

internal static S fresh() { return new S(array<nint>([3, 4])); }
internal static T call<T>()
    where T : /* arr */ new()
{ return builtin.structcast<S, T>(fresh()); }

internal partial struct inLit_x<E> /*dyn*/ {
    public E V;
}

internal static partial H inLit<E, H>(ref H p, Action<ж<E>, nint> set)
    where H : /* ~struct{V E} */ new()
{
    ref var x = ref heap<inLit_x<E>>(builtin.structcast<H, inLit_x<E>>(p).ΔClone(), out var Ꮡx);
    set(Ꮡx.of(inLit_x<E>.ᏑV), 10);
    return p.ΔCopy();
}
internal static gen<E> toGen<E, H>(ref H p)
    where H : /* ~struct{V E} */ new()
{ return builtin.structcast<H, gen<E>>(p).ΔClone(); }
internal static H toH<E, H>(ref gen<E> p)
    where H : /* ~struct{V E} */ new()
{ return builtin.structcast<gen<E>, H>(p).ΔCopy(); }
internal static oth<E> toOth<E>(ref gen<E> p) { return builtin.structcast<gen<E>, oth<E>>(p).ΔClone(); }

internal static gen<E> /*g*/ fromOth<E>(ref oth<E> p) {
    gen<E> g = default!;

    g.AssignFrom(builtin.structcast<oth<E>, gen<E>>(p));
    return g;
}

internal static partial void generics<E>(Action<ж<E>, nint> set, gen<E> g) {
    g = g.ΔClone();

    var a = inLit<E, gen<E>>(ref g, set);
    ref var b = ref heap<gen<E>>(out var Ꮡb);
    b = toGen<E, gen<E>>(ref g);
    ref var c = ref heap<oth<E>>(out var Ꮡc);
    c = toH<E, oth<E>>(ref g);
    ref var d = ref heap<oth<E>>(out var Ꮡd);
    d = toOth<E>(ref g);
    ref var e = ref heap<gen<E>>(fromOth<E>(ref d), out var Ꮡe);
    set(Ꮡb.ᏑV, 11);
    set(Ꮡc.ᏑV, 12);
    set(Ꮡd.ᏑV, 13);
    set(Ꮡe.ᏑV, 14);
    fmt.Println(a, b.ΔClone(), c.ΔClone(), d.ΔClone(), e.ΔClone(), g.ΔClone());
}

internal static void main() {
    var x = new S(array<nint>([1, 2]));
    fmt.Println(conv<S>(x), conv<R>(x), x.ΔClone());

    var r = ret<R>(ref x);
    r.A[1] = 7;
    var n = named<R>(ref x);
    n.A[1] = 8;
    fmt.Println(r, n, x);

    R t = new();
    var w = store(ref t, x);
    var xs = slice<R>([new()]);
    var w2 = elem(xs, x);
    fmt.Println(t, w, xs, w2, x);

    var (a, b, c) = lits<R>(ref x);
    (a[0].A[0], c[0].A[0]) = (50, 51);
    var bk = b["k"].ΔClone();
    bk.A[0] = 52;
    var m = new map<@string, R>{};
    mapStore(m, ref x);
    var (f, g) = (field<R>(ref x), fieldLit<R>(ref x));
    (f.F.A[0], g.F.A[0]) = (53, 54);
    var ch = new channel<R>(1);
    send(ch, ref x);
    var bx = boxed<R>(ref x);
    x.A[0] = 9;
    fmt.Println(a, b, c.Clone(), m, f.ΔClone(), g.ΔClone(), ᐸꟷ(ch), bx, x.ΔClone());

    var y = new R(array<nint>([5, 6]));
    var cc = two<S, R>(ref y);
    cc.A[0] = 55;
    var (v1, v2) = twoVal<S, R>(y);
    v1.A[0] = 56;
    v2.A[1] = 57;
    var (s, l) = (back(ref y), backLit(ref y));
    (s.A[0], l.A[0]) = (58, 59);
    var evalᴛ1 = arg(ref y);
    fmt.Println(cc.ΔClone(), v1.ΔClone(), v2.ΔClone(), s.ΔClone(), l.ΔClone(), y.ΔClone(), evalᴛ1, y.ΔClone());

    var ap = app(slice<R>([]), ref x);
    ap[0].A[0] = 60;
    var at = argT<R>(ref x);
    at.A[0] = 61;
    ref var @out = ref heap(new R(), out var Ꮡout);
    var x2 = x.ΔClone();
    defr(ref x2, Ꮡout);
    var fn = clo<R>(ref x);
    x.A[0] = 62;
    var evalᴛ2 = fn();
    fmt.Println(ap, at.ΔClone(), @out.ΔClone(), x2.ΔClone(), evalᴛ2, x.ΔClone());

    var e = new S(array<nint>([1, 2]));
    var h = lit<S, gen<S>>(ref e);
    h.V.A[0] = 63;
    var lv = new gen<S>(e.ΔClone());
    var hv = litVar<S, gen<S>>(ref lv);
    hv.V.A[0] = 64;
    var evalᴛ3 = call<R>();
    fmt.Println(h.ΔClone(), hv.ΔClone(), lv.ΔClone(), e.ΔClone(), evalᴛ3);

    generics([GoFunc("main.func1")] (ж<S> sΔ1, nint nΔ1) => {
        sΔ1.A[1] = nΔ1;
    }, new gen<S>(new S(array<nint>([1, 2]))));
    generics([GoFunc("main.func2")] (ж<nint> p, nint nΔ2) => {
        p.Value = nΔ2;
    }, new gen<nint>(1));
    generics([GoFunc("main.func3")] (ж<slice<nint>> p, nint nΔ3) => {
        (p.ValueSlot)[0] = nΔ3;
    }, new gen<slice<nint>>([1, 2]));
}

} // end main_package
