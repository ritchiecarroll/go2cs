namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct A<T> {
    public T V;
}
partial struct Over<T> /*A<T>*/;
partial struct Third<T> /*Over<T>*/;
partial struct Num<T> /*A<T>*/
    where T : /* ~int | ~string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new();
partial struct Fixed /*A<array<nint>>*/;
partial struct Other<T> {
    public T V;
}
partial struct Two<K, V> {
    public K ΔK;
    public V ΔV;
}
partial struct Swap<V, K> /*Two<K, V>*/;

public static T Get<T>(this Over<T> o) { return o.V.ΔCopy(); }
public static void Set<T>(this ref Over<T> o, T v) { global::go.golib.GoValueAssign.CopyInto(ref o.V, v); }

internal static Over<T> open<T>(ref A<T> a) { return ((Over<T>)(a)).ΔClone(); }
internal static A<T> back<T>(ref Over<T> a) { return ((A<T>)(a)).ΔClone(); }
internal static Over<T> id<T>(ref Over<T> o) { return o.ΔClone(); }

internal static Over<T> /*o*/ assign<T>(ref A<T> a) {
    Over<T> o = default!;

    o = ((Over<T>)(a)).ΔClone();
    return o;
}

internal static Third<T> third<T>(ref Over<T> o) { return ((Third<T>)(o)).ΔClone(); }
internal static Num<T> num<T>(ref A<T> a)
    where T : /* ~int | ~string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (Num<T>)(a); }
internal static Swap<V, K> swap<V, K>(ref Two<K, V> t) { return ((Swap<V, K>)(t)).ΔClone(); }
internal static Two<K, V> unswap<V, K>(ref Swap<V, K> s) { return ((Two<K, V>)(s)).ΔClone(); }
internal static Other<T> cross<T>(ref A<T> a) { return builtin.structcast<A<T>, Other<T>>(a).ΔClone(); }

internal static A<T> /*a*/ uncross<T>(ref Other<T> o) {
    A<T> a = default!;

    a = builtin.structcast<Other<T>, A<T>>(o).ΔClone();
    return a;
}

internal static (slice<Other<T>>, any) crossList<T>(ref A<T> a) { return (slice<Other<T>>([builtin.structcast<A<T>, Other<T>>(a).ΔClone()]), builtin.structcast<A<T>, Other<T>>(a).ΔClone()); }
internal static (slice<Over<T>>, map<@string, Over<T>>, any) list<T>(ref Over<T> o) {
    return (slice<Over<T>>([o.ΔClone()]), new map<@string, Over<T>>{["k"] = o.ΔClone()}, o.ΔClone());
}

internal static void main() {
    var a = new A<array<nint>>(array<nint>([1, 2]));
    var o = open<array<nint>>(ref a);
    var (b, c, d, e) = (back<array<nint>>(ref o), id<array<nint>>(ref o), assign<array<nint>>(ref a), third<array<nint>>(ref o));
    var (l, m, x) = list(ref o);
    (o.V[0], b.V[0], c.V[0], d.V[0], e.V[0]) = (5, 6, 7, 8, 9);
    l[0].V[1] = 10;
    fmt.Println(a.ΔClone(), o.ΔClone(), b.ΔClone(), c.ΔClone(), d.ΔClone(), e.ΔClone(), l, m, x);
    var g = o.ΔClone();
    g.V[1] = 11;
    g.Set(array<nint>([12, 13]));
    var v = g.Get();
    v[0] = 14;
    fmt.Println(o, g, v);
    var f = (Fixed)a;
    f.V[0] = 15;
    var h = (A<array<nint>>)f;
    h.V[1] = 16;
    var ᴛ1 = new A<nint>(17);
    var evalᴛ1 = num<nint>(ref ᴛ1);

    var ᴛ2 = new A<@string>("s");
    var evalᴛ2 = num<@string>(ref ᴛ2);
    fmt.Println(a.ΔClone(), f.ΔClone(), h.ΔClone(), evalᴛ1, evalᴛ2);
    var t = new Two<@string, array<nint>>("t", array<nint>([1, 2]));
    var s = swap<array<nint>, @string>(ref t);
    var u = unswap<array<nint>, @string>(ref s);
    (s.ΔV[0], u.ΔV[0]) = (18, 19);
    fmt.Println(t, s, u);
    Over<array<nint>> z = new();
    z.AssignFrom(o);
    z.V[0] = 20;
    var evalᴛ3 = o == z;

    var ᴛ3 = new A<nint>(3);
    var evalᴛ4 = open<nint>(ref ᴛ3);

    var ᴛ4 = new Over<slice<nint>>(new A<slice<nint>>([4]));
    var evalᴛ5 = id<slice<nint>>(ref ᴛ4);
    fmt.Println(o.ΔClone(), z.ΔClone(), evalᴛ3, evalᴛ4, evalᴛ5);
    var w = new A<array<nint>>(array<nint>([1, 2]));
    var p = cross<array<nint>>(ref w);
    var q = uncross<array<nint>>(ref p);
    var (ps, pa) = crossList(ref w);
    (w.V[1], p.V[0], q.V[0], ps[0].V[0]) = (21, 22, 23, 24);
    var ᴛ5 = new A<@string>("s");
    var evalᴛ6 = cross<@string>(ref ᴛ5);
    fmt.Println(w.ΔClone(), p.ΔClone(), q.ΔClone(), ps, pa, evalᴛ6);
}

} // end main_package
