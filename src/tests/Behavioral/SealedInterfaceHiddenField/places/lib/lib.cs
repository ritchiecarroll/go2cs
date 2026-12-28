namespace go.SealedInterfaceHiddenField.places;

using fmt = fmt_package;

partial class lib_package {

partial interface I {
    @string m();
    @string Name();
}

partial struct T {
}

internal static @string m⁔(/*this*/ T _) { return "lib.m"; }
internal static @string Name⁔(/*this*/ T _) { return "T"; }

public static partial @string CallM(I i) { return i.m(); }

partial interface Sentinel {
    void sentinel();
}

partial struct mark {
}

internal static void sentinel⁔(/*this*/ mark _) { }

public static Sentinel Mark = new mark();

public static bool IsMarked(any x) {
    var (_, ok) = x._<Sentinel>(ᐧ);
    return ok;
}

partial interface Sealed {
    @string Hello();
    void mustEmbedSealed();
}

partial struct UnimplementedSealed {
}

internal static @string Hello⁔(/*this*/ UnimplementedSealed _) { return "unimplemented"; }
internal static void mustEmbedSealed⁔(/*this*/ UnimplementedSealed _) { }

public static partial @string Greet(Sealed s) { return s.Hello(); }

partial struct Acting {
}

internal static @string Hello⁔(/*this*/ Acting _) { return "acting"; }
internal static void mustEmbedSealed⁔(/*this*/ Acting _) { fmt.Println("marked"); }

partial interface hidden {
    @string m();
    @string Name();
}

partial struct Wrap {
    /*embed*/ internal hidden hidden;
}

public static Wrap NewWrap() { return new Wrap(new T()); }

partial struct inner {
}

internal static @string m⁔(/*this*/ inner _) { return "inner.m"; }

partial struct Outer {
    /*embed*/ internal inner inner;
}

internal static @string Name⁔(/*this*/ Outer _) { return "Outer"; }

partial struct deep {
    /*embed*/ public I I;
}
partial struct Deep {
    /*embed*/ internal deep deep;
}

partial struct Of<E> {
    public E V;
}

internal static E v⁔<E>(/*this*/ Of<E> o) { return o.V.ΔCopy(); }
internal static nint n⁔<E>(/*this*/ ref Of<E> o) { return 1; }

partial interface Valuer<E> {
    E v();
}
partial interface Counter {
    nint n();
}

public delegate @string Fn();

internal static partial @string m⁔(/*this*/ Fn f) { return f(); }
internal static @string Name⁔(/*this*/ Fn _) { return "Fn"; }

public partial interface anyM {
    @string m();
}

public static partial @string Any(anyM i) { return i.m(); }

public static partial @string F<X>(X x)
    where X : I
{ return x.m(); }

partial interface Putter<E> {
    void put(E _);
}

internal static void put⁔<E>(/*this*/ ref Of<E> o, E e) { assign(ref o.V, e); }

public static partial void Put<E, X>(X x, E e)
    where X : Putter<E>
{ x.put(e); }

public static partial bool PutZero<E, X, XΔPutter>(X x, E e)
    where XΔPutter : struct, PutterΔshape<X, E>
{
    X z = builtin.GoZero<X>();
    XΔPutter.put(x, e);
    return ((any)(z).OrTypedNilOf()) == nil;
}

partial interface Marker {
    void mark();
}

partial struct Marks {
    public nint N;
}

internal static void mark⁔(/*this*/ ref Marks m) { m.N++; }

public static partial X Marked<X>(X x)
    where X : Marker
{
    x = x.ΔCopy();

    x.mark();
    return x;
}

public static partial bool MarkedZero<X, XΔMarker>(X x)
    where XΔMarker : struct, MarkerΔshape<X>
{
    X z = builtin.GoZero<X>();
    XΔMarker.mark(x);
    return ((any)(z).OrTypedNilOf()) == nil;
}

partial struct Kept<X, XΔMarker>
    where XΔMarker : struct, MarkerΔshape<X>
{
    public X V;
}

internal static partial void Do⁔<X, XΔMarker>(/*this*/ Kept<X, XΔMarker> k)
    where XΔMarker : struct, MarkerΔshape<X>
{ XΔMarker.mark(k.V); }

partial struct KeptPut<E, X, XΔPutter>
    where XΔPutter : struct, PutterΔshape<X, E>
{
    public X V;
}

internal static partial void Do⁔<E, X, XΔPutter>(/*this*/ KeptPut<E, X, XΔPutter> k, E e)
    where XΔPutter : struct, PutterΔshape<X, E>
{ XΔPutter.put(k.V, e); }

} // end lib_package
