namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface digits<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct sum<N>
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    internal N n;
}

internal static N Total<N>(this sum<N> s)
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return s.n; }

partial struct list<N> /*[]N*/
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new();

partial struct holder<N>
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    internal list<N> l;
}

internal static list<N> List<N>(this holder<N> h)
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return h.l; }

internal static void Add<N>(this ref holder<N> h, N n)
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ h.l = append(h.l, n); }

partial interface lister<K, L> {
    L List();
}

partial interface adder<K, N> {
    void Add(N _);
    list<nint> List();
}

partial interface totaler<K, N> {
    N Total();
}

internal static lister<K, list<N>> holderOf<K, N>(N n)
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return new holderᴠlister<N, K>(new holder<N>(new list<N>(new N[]{n}.slice()))); }
internal static lister<K, list<nint>> holderInt<K>() { return new holderᴠlister<nint, K>(new holder<nint>(new list<nint>(new nint[]{4}.slice()))); }
internal static adder<K, nint> adderInt<K>() { return new holderжadder<K>(Ꮡ(new holder<nint>())); }
internal static totaler<K, N> sumOf<K, N>(N n)
    where N : /* digits */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{ return new sumᴠtotaler<N, K>(new sum<N>(n)); }

public partial interface sizer {
    nint Size();
}

partial struct byPointer {
    internal nint n;
}

internal static nint Size(this ref byPointer b) { return b.n; }

partial struct byValue /*num:nint*/;

internal static nint Size(this byValue b) { return (nint)b; }

partial struct sized<T, TΔsizer>
    where TΔsizer : struct, sizerΔshape<T>
{
    internal T v;
}

internal static partial @string Name<T, TΔsizer>(this sized<T, TΔsizer> s)
    where TΔsizer : struct, sizerΔshape<T>
{ return fmt.Sprint("sized ", TΔsizer.Size(s.v)); }

partial struct sizedPtr<T, TΔsizer>
    where TΔsizer : struct, sizerΔshape<T>
{
    internal T v;
}

internal static partial @string Name<T, TΔsizer>(this ref sizedPtr<T, TΔsizer> s)
    where TΔsizer : struct, sizerΔshape<T>
{ return fmt.Sprint("sized pointer ", TΔsizer.Size(s.v)); }

internal static Option<T> sizedPointer<T>() { return new sizedᴠOption<ж<byPointer>, byPointerжsizerΔshape, T>(new sized<ж<byPointer>, byPointerжsizerΔshape>(Ꮡ(new byPointer(1)))); }
internal static Option<T> sizedValue<T>() { return new sizedPtrжOption<byValue, sizerΔshapeOf<byValue>, T>(Ꮡ(new sizedPtr<byValue, sizerΔshapeOf<byValue>>(2))); }
internal static Option<T> sizedOf<T, S, SΔsizer>(S s)
    where SΔsizer : struct, sizerΔshape<S>
{ return new sizedᴠOption<S, SΔsizer, T>(new sized<S, SΔsizer>(s.ΔCopy())); }
internal static Option<T> sizedPtrOf<T, S, SΔsizer>(S s)
    where SΔsizer : struct, sizerΔshape<S>
{ return new sizedPtrжOption<S, SΔsizer, T>(Ꮡ(new sizedPtr<S, SΔsizer>(s.ΔCopy()))); }

partial interface Sized<T> 
    /* where T : sizer (not a C# clause: a pointer does not implement sizer) */{
    @string Name();
}

partial interface SizedGet<T, V> 
    where T : sizer{
    V Get();
}

partial struct none {
}

internal static @string Name(this none _) { return "none"; }
internal static nint Get(this none _) { return 5; }

internal static Sized<T> ofSized<T, TΔsizer>()
    where TΔsizer : struct, sizerΔshape<T>
{ return new noneᴠSized<T>(new none()); }
internal static SizedGet<T, nint> ofSizedGet<T>()
    where T : sizer
{ return new noneᴠSizedGet<T>(new none()); }

internal partial interface withSizer_getter<T, E> /*dyn*/ {
    E Get();
}

internal partial struct withSizer_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
}

internal static partial any withSizer<T>(T v)
    where T : sizer
{
    v = v.ΔCopy();

    withSizer_getter<T, nint> g = new unitᴠwithSizer_getter<T>(new unit(7));
    keyed<@string> k = new withSizer_wrap<T, @string>(new @base<@string>("k"));
    fmt.Println(g.Get(), k.Key(), v.Size());

    return slice<withSizer_getter<T, nint>>([g]);
}

partial interface nine<A, B, C, D, E, F, G, H, I> {
    @string Name();
}

partial interface nineGet<A, B, C, D, E, F, G, H, V> {
    V Get();
}

internal static nine<A, B, C, D, E, F, G, H, I> ofNine<A, B, C, D, E, F, G, H, I>() { return new noneᴠnine<A, B, C, D, E, F, G, H, I>(new none()); }

internal static nineGet<A, B, C, D, E, F, G, H, nint> ofNineGet<A, B, C, D, E, F, G, H>() { return new noneᴠnineGet<A, B, C, D, E, F, G, H>(new none()); }

internal static partial void constrained() {
    fmt.Println(holderOf<@string, float64>(1.5D).List(), holderInt<@string>().List(), sumOf<bool, nint>(2).Total());
    fmt.Printf("%T %T\n"u8, holderOf<@string, float64>(1.5D), holderOf<@string, float64>(1.5D).List());
    var a = adderInt<bool>();
    a.Add(3);
    a.Add(4);
    fmt.Println(a.List(), a._<adder<bool, nint>, lister<@string, list<nint>>>().List());

    fmt.Println(sizedPointer<nint>().Name(), sizedValue<@string>().Name(), sizedOf<nint, byValue, sizerΔshapeOf<byValue>>((byValue)3).Name(), sizedPtrOf<nint, ж<byPointer>, byPointerжsizerΔshape>(Ꮡ(new byPointer(4))).Name());
    fmt.Printf("%T %T\n"u8, sizedPointer<nint>(), sizedPtrOf<nint, byValue, sizerΔshapeOf<byValue>>((byValue)5));
    fmt.Println(ofSized<ж<byPointer>, byPointerжsizerΔshape>().Name(), ofSized<byValue, sizerΔshapeOf<byValue>>().Name(), ofSizedGet<byValue>().Get());
    var (x, y) = (withSizer<byPointerжsizerᴾ>(Ꮡ(new byPointer(1))), withSizer((byValue)2));
    fmt.Printf("%T %T\n"u8, x, y);

    fmt.Println(ofNine<nint, nint, nint, nint, nint, nint, nint, nint, nint>().Name(), ofNineGet<nint, nint, nint, nint, nint, nint, nint, nint>().Get());
}

} // end main_package
