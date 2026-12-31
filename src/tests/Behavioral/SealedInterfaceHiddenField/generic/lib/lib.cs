namespace go.SealedInterfaceHiddenField.generic;

using fmt = fmt_package;

partial class lib_package {

partial interface J<E> {
    E g();
    (E, error) set(slice<E> p, map<@string, E> m);
    nint all(params variadic<E> xsʗp);
    void mark();
}
partial struct Box<E> {
    public E V;
}

internal static X g⁔<X>(/*this*/ Box<X> b) { return b.V.ΔCopy(); }
internal static (X, error) set⁔<X>(/*this*/ ref Box<X> b, slice<X> p, map<@string, X> m) {
    var old = b.V.ΔCopy();
    assign(ref b.V, p[0]);
    m["k"] = old.ΔCopy();
    return (old, default);
}

internal static nint all⁔<E>(/*this*/ Box<E> b, params variadic<E> xsʗp) {
    var xs = xsʗp.sslice();

    return len(xs);
}

internal static void mark⁔<E>(/*this*/ Box<E> _) { }

public static partial @string Run<E>(J<E> j, E v) {
    v = v.ΔCopy();

    var m = new map<@string, E>{};
    var (old, err) = j.set(slice<E>([v.ΔCopy()]), m);
    j.mark();
    return fmt.Sprint((j.g()).OrTypedNilOf(), (old).OrTypedNilOf(), err, len(m), j.all(v.ΔCopy(), v.ΔCopy(), v));
}

partial interface G<E> {
    E g();
}

public static partial E Get<E>(G<E> j) { return j.g(); }
public static partial E GetX<E, X>(X j)
    where X : G<E>
{ return j.g(); }

partial struct low<T> {
    internal T v;
}

internal static T g⁔<T>(/*this*/ low<T> l) { return l.v.ΔCopy(); }

partial struct Hid<A, B> {
    /*embed*/ internal low<B> low;
    internal A a;
}

public static Hid<A, B> NewHid<A, B>(A a, B b) { return new Hid<A, B>(new low<B>(b.ΔCopy()), a.ΔCopy()); }

partial interface getter<T> {
    T g();
}
partial struct mid<T> {
    /*embed*/ internal getter<T> getter;
}

// Go method set entry for the promoted 'getter.g()' - provided ONLY by the embedded
// interface field in *mid's method set; see the pointer-only satisfaction record.
internal static T g⁔<T>(/*this*/ mid<T> recvᴛ) => recvᴛ.getter.g();
partial struct Deep<T> {
    /*embed*/ internal mid<T> mid;
}

// Go method set entry for the promoted 'getter.g()' - selected through an interface embedded
// below a struct embed of Deep; the struct or a shallower embed supplies its other methods.
internal static T g⁔<T>(/*this*/ Deep<T> recvᴛ) => recvᴛ.getter.g();

public static Deep<T> NewDeep<T>(T v) { return new Deep<T>(new mid<T>(new low<T>(v.ΔCopy()))); }

partial struct Pair<K, V> {
    public K ΔK;
    public V ΔV;
}

internal static Func<A, (B, bool)> g⁔<A, B>(/*this*/ Pair<A, B> p) {
    p = p.ΔClone();

    var pʗ1 = p;
    return [GoFunc("Pair[...].g.func1")] (A a) => (pʗ1.ΔV.ΔCopy(), AreEqual(a, pʗ1.ΔK));
}

partial struct Hol<T> {
    /*embed*/ internal getter<T> getter;
}

// Go method set entry for the promoted 'getter.g()' - provided ONLY by the embedded
// interface field in *Hol's method set; see the pointer-only satisfaction record.
internal static T g⁔<T>(/*this*/ Hol<T> recvᴛ) => recvᴛ.getter.g();

public static Hol<T> NewHol<T>(T v) { return new Hol<T>(new low<T>(v.ΔCopy())); }

} // end lib_package
