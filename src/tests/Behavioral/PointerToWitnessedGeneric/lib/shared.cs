namespace go.PointerToWitnessedGeneric;

partial class lib_package {

public static any Made() { return NewStore<ж<Word>, ж<Equal<ж<Word>, WordжItemΔshape>>, ComparatorΔshapeDyn<ж<Equal<ж<Word>, WordжItemΔshape>>, ж<Word>>>(Ꮡ(new Equal<ж<Word>, WordжItemΔshape>())).OrTypedNil(); }

public static any Generic<T, TΔItem>(params variadic<T> vsʗp)
    where TΔItem : struct, ItemΔshape<T, T>
{
    var vs = vsʗp.sslice();

    var s = NewStore<T, ж<Equal<T, TΔItem>>, ComparatorΔshapeDyn<ж<Equal<T, TΔItem>>, T>>(@new<Equal<T, TΔItem>>());
    foreach (var (_, v) in range(vs)) {
        s.Put(v);
    }
    return s.OrTypedNil();
}

partial struct Outer<T, TΔItem>
    where TΔItem : struct, ItemΔshape<T, T>
{
    public ж<Store<T, ж<Equal<T, TΔItem>>, ComparatorΔshapeDyn<ж<Equal<T, TΔItem>>, T>>> Store;
    public Equal<T, TΔItem> Own;
}

public static ж<Outer<T, TΔItem>> NewOuter<T, TΔItem>()
    where TΔItem : struct, ItemΔshape<T, T>
{
    var o = Ꮡ(new Outer<T, TΔItem>());
    o.Store = NewStore<T, ж<Equal<T, TΔItem>>, ComparatorΔshapeDyn<ж<Equal<T, TΔItem>>, T>>(o.ᏑOwn);
    return o;
}

partial interface Sizer {
    nint Size();
}

partial struct Box<S, SΔSizer>
    where SΔSizer : struct, SizerΔshape<S>
{
    public S In;
}

internal static partial nint Size⁔<S, SΔSizer>(/*this*/ ref Box<S, SΔSizer> b)
    where SΔSizer : struct, SizerΔshape<S>
{ return SΔSizer.Size(b.In) + 1; }

partial struct Nest<S, SΔSizer>
    where SΔSizer : struct, SizerΔshape<S>
{
    public Box<ж<Box<S, SΔSizer>>, SizerΔshapeDyn<ж<Box<S, SΔSizer>>>> H;
}

} // end lib_package
