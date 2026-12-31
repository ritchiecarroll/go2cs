namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Same<T> {
    @string Name();
}
partial struct Self1<E> {
    internal E e;
}

public static @string Name<E>(this Self1<E> f) {
    f = f.ΔClone();

    return fmt.Sprintf("self %T"u8, (f.e.ΔCopy()).OrTypedNilOf());
}

partial struct own {
    internal @string s;
}

internal static @string Name(this ref own i) { return "own "u8 + i.s; }

public static partial @string AsSelf<T, TΔSame>(T t)
    where TΔSame : struct, SameΔshape<T, T>
{ return TΔSame.Name(t); }
public static partial @string Slice<T, TΔSame>(T t)
    where TΔSame : struct, SameΔshape<T, slice<T>>
{ return TΔSame.Name(t); }

public static partial @string Both<T, S, TΔSame, SΔSame>(T t, S s)
    where TΔSame : struct, SameΔshape<T, T>
    where SΔSame : struct, SameΔshape<S, T>
{
    s = s.ΔCopy();

    return TΔSame.Name(t) + SΔSame.Name(s);
}

partial interface Mixed<U> {
    @string Name();
}

public static partial @string Cmp<T, U, TΔMixed>(T a, T b, U u)
    where TΔMixed : struct, MixedΔshape<T, U>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    return TΔMixed.Name(a) + fmt.Sprint(AreEqual(a, b));
}

internal static void selfNamed() {
    var (f, i) = (new Self1<nint>(1), Ꮡ(new own("a")));
    fmt.Println(AsSelf<Self1<nint>, SameΔshapeDyn<Self1<nint>, Self1<nint>>>(f), AsSelf<ж<own>, ownжSameΔshape>(i), Slice<Self1<nint>, SameΔshapeDyn<Self1<nint>, slice<Self1<nint>>>>(f), Slice<ж<own>, SameΔshapeDyn<ж<own>, slice<ж<own>>>>(i), Both<Self1<nint>, ж<own>, SameΔshapeDyn<Self1<nint>, Self1<nint>>, SameΔshapeDyn<ж<own>, Self1<nint>>>(f, i), Both<ж<own>, Self1<nint>, ownжSameΔshape, SameΔshapeDyn<Self1<nint>, ж<own>>>(i, f));
    fmt.Println(Cmp<Self1<nint>, nint, MixedΔshapeOf<Self1<nint>, nint>>(f, f, 1), Cmp<Self1<nint>, @string, MixedΔshapeDyn<Self1<nint>, @string>>(f, f, (@string)"s"));
}

} // end main_package
