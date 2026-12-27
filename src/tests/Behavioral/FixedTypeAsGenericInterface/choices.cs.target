namespace go;

using fmt = fmt_package;
using lib = FixedTypeAsGenericInterface.lib_package;
using FixedTypeAsGenericInterface;

partial class main_package {

partial interface Titled<T> {
    @string Name();
}
partial interface Key<K, E> {
    K Key();
}
partial interface Mid<X, Y> {
    X Mid();
}

partial struct couple<A, B> {
    internal @string s;
}
partial struct swap<K, E> {
    internal K k;
    internal E e;
}
partial struct three<A, B, C> {
    internal A a;
    internal B b;
    internal C c;
}

internal static @string Name<A, B>(this ref couple<A, B> p) { return p.s; }
internal static K Key⁔<K, E>(/*this*/ swap<K, E> s) { return s.k.ΔCopy(); }
internal static B Mid⁔<A, B, C>(/*this*/ three<A, B, C> t) { return t.b.ΔCopy(); }

public static Titled<A> AsA<A, B>(@string s) { return new coupleжTitled<A, B>(Ꮡ(new couple<A, B>(s))); }
public static Titled<B> AsB<A, B>(@string s) { return ((any)((Ꮡ(new couple<A, B>(s))).OrTypedNil()))._<Titled<B>>(); }
public static Key<K, E> KE<K, E>(K k, E e) { return new swap<K, E>(k.ΔCopy(), e.ΔCopy()); }
public static Key<K, K> KK<K, E>(K k, E e) { return ((any)(new swap<K, E>(k.ΔCopy(), e.ΔCopy())))._<Key<K, K>>(); }
public static Mid<B, A> M1<A, B, C>(A a, B b, C c) { return new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy()); }
public static Mid<B, B> M2<A, B, C>(A a, B b, C c) { return ((any)(new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy())))._<Mid<B, B>>(); }
public static Mid<B, C> M3<A, B, C>(A a, B b, C c) { return ((any)(new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy())))._<Mid<B, C>>(); }
public static Titled<A> LA<A, B>(A a, B b) { return new lib_CoupleᴠTitled<A, B>(new lib.Couple<A, B>(a.ΔCopy(), b.ΔCopy())); }
public static Titled<B> LB<A, B>(A a, B b) { return ((any)(new lib.Couple<A, B>(a.ΔCopy(), b.ΔCopy())))._<Titled<B>>(); }
public static Titled<A> PA<A, B>(@string s) { return new lib_PCoupleжTitled<A, B>(Ꮡ(new lib.PCouple<A, B>(s))); }
public static Titled<B> PB<A, B>(@string s) { return ((any)((Ꮡ(new lib.PCouple<A, B>(s))).OrTypedNil()))._<Titled<B>>(); }
internal static (Titled<A>, Key<A, A>) same<A>(A a) { return (((any)((Ꮡ(new couple<A, A>("same"))).OrTypedNil()))._<Titled<A>>(), ((any)(new swap<A, A>(a.ΔCopy(), a.ΔCopy())))._<Key<A, A>>()); }

internal static partial void choices() {
    var (a, b) = (AsA<nint, @string>("a"), AsB<nint, @string>("b"));
    fmt.Println(a.Name(), b.Name(), KE<nint, @string>(1, (@string)"x").Key(), KK<nint, @string>(2, (@string)"y").Key());
    var (p, ok) = b._<ж<couple<nint, @string>>>(ᐧ);
    p.s = "changed";
    fmt.Println(ok, b.Name(), fmt.Sprintf("%T %T"u8, a, b));
    fmt.Println(M1<nint, @string, float64>(1, (@string)"b", 2.5D).Mid(), M2<nint, @string, float64>(1, (@string)"c", 2.5D).Mid(), M3<nint, @string, float64>(1, (@string)"d", 2.5D).Mid());
    fmt.Println(LA<nint, @string>(1, (@string)"x").Name(), LB<nint, @string>(1, (@string)"x").Name(), PA<nint, bool>("pa").Name(), PB<nint, bool>("pb").Name());
    var (n, k) = same<nint>(9);
    fmt.Println(n.Name(), k.Key(), AreEqual(LB<nint, @string>(1, (@string)"x"), ((Titled<@string>)new lib_CoupleᴠTitled(new lib.Couple<nint, @string>(1, "x")))), AreEqual(LA<nint, nint>(1, 2), LA<nint, nint>(1, 2)));
    Titled<nint> x = new coupleжTitled<nint, @string>(Ꮡ(new couple<nint, @string>("closed a")));
    Titled<@string> y = ((any)((Ꮡ(new couple<nint, @string>("closed b"))).OrTypedNil()))._<Titled<@string>>();
    Titled<bool> z = ((any)((Ꮡ(new couple<nint, @string>("closed c"))).OrTypedNil()))._<Titled<bool>>();
    Titled<@string> u = new lib_CoupleᴠTitled(new lib.Couple<nint, @string>());
    fmt.Println(x.Name(), y.Name(), z.Name(), u.Name());
}

} // end main_package
