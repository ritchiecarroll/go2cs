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

public static Titled<A> AsA<A, B>(@string s) { return new coupleжTitled<A, B, A>(Ꮡ(new couple<A, B>(s))); }
public static Titled<B> AsB<A, B>(@string s) { return new coupleжTitled<A, B, B>(Ꮡ(new couple<A, B>(s))); }
public static Key<K, E> KE<K, E>(K k, E e) { return new swapᴠKey<K, E, E>(new swap<K, E>(k.ΔCopy(), e.ΔCopy())); }
public static Key<K, K> KK<K, E>(K k, E e) { return new swapᴠKey<K, E, K>(new swap<K, E>(k.ΔCopy(), e.ΔCopy())); }
public static Mid<B, A> M1<A, B, C>(A a, B b, C c) { return new threeᴠMid<A, B, C, A>(new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy())); }
public static Mid<B, B> M2<A, B, C>(A a, B b, C c) { return new threeᴠMid<A, B, C, B>(new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy())); }
public static Mid<B, C> M3<A, B, C>(A a, B b, C c) { return new threeᴠMid<A, B, C, C>(new three<A, B, C>(a.ΔCopy(), b.ΔCopy(), c.ΔCopy())); }
public static Titled<A> LA<A, B>(A a, B b) { return new lib_CoupleᴠTitled<A, B, A>(new lib.Couple<A, B>(a.ΔCopy(), b.ΔCopy())); }
public static Titled<B> LB<A, B>(A a, B b) { return new lib_CoupleᴠTitled<A, B, B>(new lib.Couple<A, B>(a.ΔCopy(), b.ΔCopy())); }
public static Titled<A> PA<A, B>(@string s) { return new lib_PCoupleжTitled<A, B, A>(Ꮡ(new lib.PCouple<A, B>(s))); }
public static Titled<B> PB<A, B>(@string s) { return new lib_PCoupleжTitled<A, B, B>(Ꮡ(new lib.PCouple<A, B>(s))); }
internal static (Titled<A>, Key<A, A>) same<A>(A a) { return (new coupleжTitled<A, A, A>(Ꮡ(new couple<A, A>("same"))), new swapᴠKey<A, A, A>(new swap<A, A>(a.ΔCopy(), a.ΔCopy()))); }

internal static partial void choices() {
    var (a, b) = (AsA<nint, @string>("a"), AsB<nint, @string>("b"));
    fmt.Println(a.Name(), b.Name(), KE<nint, @string>(1, (@string)"x").Key(), KK<nint, @string>(2, (@string)"y").Key());
    var (p, ok) = b._<ж<couple<nint, @string>>>(ᐧ);
    p.s = "changed";
    fmt.Println(ok, b.Name(), fmt.Sprintf("%T %T"u8, a, b));
    fmt.Println(M1<nint, @string, float64>(1, (@string)"b", 2.5D).Mid(), M2<nint, @string, float64>(1, (@string)"c", 2.5D).Mid(), M3<nint, @string, float64>(1, (@string)"d", 2.5D).Mid());
    fmt.Println(LA<nint, @string>(1, (@string)"x").Name(), LB<nint, @string>(1, (@string)"x").Name(), PA<nint, bool>("pa").Name(), PB<nint, bool>("pb").Name());
    var (n, k) = same<nint>(9);
    fmt.Println(n.Name(), k.Key(), AreEqual(LB<nint, @string>(1, (@string)"x"), ((Titled<@string>)new lib_CoupleᴠTitled<nint, @string, @string>(new lib.Couple<nint, @string>(1, "x")))), AreEqual(LA<nint, nint>(1, 2), LA<nint, nint>(1, 2)));
    Titled<nint> x = new coupleжTitled<nint, @string, nint>(Ꮡ(new couple<nint, @string>("closed a")));
    Titled<@string> y = new coupleжTitled<nint, @string, @string>(Ꮡ(new couple<nint, @string>("closed b")));
    Titled<bool> z = new coupleжTitled<nint, @string, bool>(Ꮡ(new couple<nint, @string>("closed c")));
    Titled<@string> u = new lib_CoupleᴠTitled<nint, @string, @string>(new lib.Couple<nint, @string>());
    fmt.Println(x.Name(), y.Name(), z.Name(), u.Name());
}

} // end main_package
