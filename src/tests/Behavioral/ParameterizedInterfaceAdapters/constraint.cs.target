namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct quad<A, B> {
    internal A a;
    internal B b;
}

internal static @string Name<A, B>(this quad<A, B> q) {
    q = q.ΔClone();

    return fmt.Sprintf("%T %T"u8, (q.a.ΔCopy()).OrTypedNilOf(), (q.b.ΔCopy()).OrTypedNilOf());
}

internal static B Get<A, B>(this quad<A, B> q) { return q.b.ΔCopy(); }

partial struct counted<A, B> {
    internal nint n;
}

internal static @string Name<A, B>(this ref counted<A, B> c) {
    c.n++;
    return fmt.Sprint("counted ", c.n);
}

partial struct single<E> {
    internal E e;
}

internal static @string Name<E>(this single<E> s) {
    s = s.ΔClone();

    return fmt.Sprintf("single %T"u8, (s.e.ΔCopy()).OrTypedNilOf());
}

partial struct bare {
    internal @string s;
}

internal static @string Name(this bare b) { return b.s; }

internal static partial @string nameOf<T, N, NΔOption>(T t, N n)
    where NΔOption : struct, OptionΔshape<N, T>
{
    t = t.ΔCopy();

    return fmt.Sprintf("%T:%s"u8, (t).OrTypedNilOf(), NΔOption.Name(n));
}

internal static partial V getOf<K, V, G>(K k, G g)
    where G : Getter<K, V>
{ return g.Get(); }
internal static (Option<T>, bool) heldAs<T, N>(N n) {
    n = n.ΔCopy();

    var (o, ok) = ((any)(n).OrTypedNilOf())._<Option<T>>(ᐧ);
    return (o, ok);
}

internal static partial (@string, Getter<A, B>, Getter<@string, B>, B) quads<A, B>(A a, B b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    var q = new quad<A, B>(a.ΔCopy(), b.ΔCopy());
    Option<A> x = new quadᴠOption<A, B, A>(q.ΔClone());
    Option<B> y = new quadᴠOption<A, B, B>(q.ΔClone());
    Option<@string> z = new quadᴠOption<A, B, @string>(q.ΔClone());
    return (nameOf<A, quad<A, B>, OptionΔshapeOf<quad<A, B>, A>>(a, q) + ", " + nameOf<B, quad<A, B>, OptionΔshapeDyn<quad<A, B>, B>>(b, q) + ", " + x.Name() + ", " + y.Name() + ", " + z.Name(), new quadᴠGetter<A, B, A>(q.ΔClone()), new quadᴠGetter<A, B, @string>(q.ΔClone()), getOf<A, B, quad<A, B>>(a, q));
}

internal static partial (@string, nint) countedBoth<A, B>(A a) {
    var c = Ꮡ(new counted<A, B>());
    Option<A> x = new countedжOption<A, B, A>(c);
    Option<B> y = new countedжOption<A, B, B>(c);
    @string s = nameOf<A, ж<counted<A, B>>, OptionΔshapeDyn<ж<counted<A, B>>, A>>(a, c) + x.Name() + y.Name();
    return (s, c.n);
}

internal static @string onlyConstraint<E>(E e) {
    e = e.ΔCopy();

    return nameOf<E, single<E>, OptionΔshapeOf<single<E>, E>>(e, new single<E>(e.ΔCopy())) + " "u8 + nameOf<@string, single<E>, OptionΔshapeDyn<single<E>, @string>>((@string)"s", new single<E>(e.ΔCopy()));
}

internal static partial @string bareBoth<T>(T t) {
    Option<T> x = new bareᴠOption<T>(new bare("x"));
    return nameOf<T, bare, OptionΔshapeDyn<bare, T>>(t, new bare("y")) + x.Name();
}

internal static partial void asConstraints() {
    var (s, g, h, v) = quads<nint, @string>(1, (@string)"s");
    fmt.Println(s, g.Get(), h.Get(), v);
    (s, _, _, _) = quads(2.5D, (@string)"t");
    fmt.Println(s);
    var (ᴛ1, ᴛ2) = countedBoth<nint, @string>(4);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(onlyConstraint<nint>(3), onlyConstraint((@string)"q"));
    fmt.Println(bareBoth((uint8)1), nameOf<@string, bare, OptionΔshapeOf<bare, @string>>((@string)"s", new bare("p")), nameOf<float64, ж<counted<nint, bool>>, OptionΔshapeDyn<ж<counted<nint, bool>>, float64>>(1.5D, Ꮡ(new counted<nint, bool>())));

    var b = new single<nint>(5);
    Option<nint> c = new singleᴠOption<nint, nint>(b);
    Option<@string> d = new singleᴠOption<nint, @string>(b);
    fmt.Println(nameOf<nint, single<nint>, OptionΔshapeOf<single<nint>, nint>>(1, b), nameOf<@string, single<nint>, OptionΔshapeDyn<single<nint>, @string>>((@string)"s", b), c.Name(), d.Name(), AreEqual(c, ((Option<nint>)new singleᴠOption<nint, nint>(b))), AreEqual(((any)c), ((any)d)));
    var (o, ok) = heldAs<nint, single<nint>>(b);
    fmt.Println(o.Name(), ok);
    var (_, isSingle) = ((any)d)._<single<nint>>(ᐧ);
    fmt.Printf("%T %T %v\n"u8, c, d, isSingle);
}

} // end main_package
