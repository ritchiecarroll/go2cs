namespace go.ConstraintStructEmbeddedInterface;

using strconv = strconv_package;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial interface Setter :
    Namer
{
    nint Set(@string s);
}

partial struct Item {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Item i) { return "item "u8 + i.N; }

internal static nint Set⁔(/*this*/ ref Item i, @string s) {
    i.N = s;
    return len(s);
}

partial struct Named {
    /*embed*/ public Namer Namer;
    public nint Extra;
}

partial struct Deep {
    /*embed*/ public Named Named;
}

partial struct Ptr {
    /*embed*/ public ж<Named> Named;
}

partial struct Box<T> {
    /*embed*/ public Setter Setter;
    public T V;
}

internal static @string Own⁔<T>(/*this*/ ref Box<T> b) { return "own "u8 + strconv.Itoa(1); }

public static partial @string Show<T>(T x)
    where T : Namer
{ return "<"u8 + x.Name() + ">"u8; }

public static partial @string Put<T>(T x, @string s)
    where T : Setter
{
    x = x.ΔCopy();

    nint n = x.Set(s);
    return x.Name() + strconv.Itoa(n);
}

partial struct Shelf<T, TΔNamer>
    where TΔNamer : struct, NamerΔshape<T>
{
    public slice<T> All;
}

internal static ж<Shelf<T, TΔNamer>> Add⁔<T, TΔNamer>(/*this*/ ж<Shelf<T, TΔNamer>> Ꮡs, T x)
    where TΔNamer : struct, NamerΔshape<T>
{
    ref var s = ref Ꮡs.DerefOrNull();

    s.All = append(s.All, x.ΔCopy());
    return Ꮡs;
}

internal static partial @string /*r*/ Names⁔<T, TΔNamer>(/*this*/ ref Shelf<T, TΔNamer> s)
    where TΔNamer : struct, NamerΔshape<T>
{
    @string r = default;

    foreach (var (_, x) in range(s.All)) {
        r += TΔNamer.Name(x) + ";"u8;
    }
    return r;
}

} // end lib_package
