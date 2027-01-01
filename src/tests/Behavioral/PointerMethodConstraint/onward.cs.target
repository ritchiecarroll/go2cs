namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface counter<T> {
    T plus(nint _);
    nint sum();
}
partial interface named {
    @string name();
}
partial interface adder<T> {
    //  Type constraints: *T
    // Derived operators: none
    nint add(nint _);
}

partial struct tally {
    internal nint a, b;
}

internal static tally plus(this tally t, nint n) {
    t.a += n;
    return t;
}

internal static nint sum(this tally t) { return t.a + 10 * t.b; }
internal static @string name(this tally t) { return fmt.Sprint("tally ", t.a); }

internal static nint add(this ref tally t, nint n) {
    t.b += n;
    return t.b;
}

partial struct level /*num:nint*/;

internal static level plus(this level l, nint n) { return l + ((level)n); }
internal static nint sum(this level l) { return (nint)l; }
internal static @string name(this level l) { return fmt.Sprint("level ", (nint)l); }

internal static nint add(this ref level l, nint n) {
    l += ((level)n);
    return (nint)(l);
}

internal static partial nint total<T, TΔcounter>(params variadic<T> vʗp)
    where TΔcounter : struct, counterΔshape<T, T>
{
    var v = vʗp.sslice();

    nint n = 0;
    foreach (var (_, x) in range(v)) {
        n += TΔcounter.sum(x);
    }
    return n;
}

internal static partial T step<T, TΔcounter, PΔadder>(T vʗp, nint n)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    PΔadder.add(Ꮡv, n);
    return TΔcounter.plus(v, 1);
}

internal static partial (nint, nint) both<T, TΔcounter, PΔadder>(T v)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    v = v.ΔCopy();

    nint before = total<T, TΔcounter>(v.ΔCopy(), v.ΔCopy());
    return (before, TΔcounter.sum(step<T, TΔcounter, PΔadder>(v, 2)));
}

internal static partial @string title<T, TΔnamed>(T v)
    where TΔnamed : struct, namedΔshape<T>
{ return "<"u8 + TΔnamed.name(v) + ">"u8; }
internal static partial @string grow<T, TΔnamed, PΔadder>(T vʗp)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔnamed : struct, namedΔshape<T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    PΔadder.add(Ꮡv, 3);
    return title<T, TΔnamed>(v);
}

internal static partial @string titles<T, TΔnamed, PΔadder>(T v)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔnamed : struct, namedΔshape<T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    v = v.ΔCopy();

    return title<T, TΔnamed>(v) + grow<T, TΔnamed, PΔadder>(v) + TΔnamed.name(v);
}

internal static partial (@string, any) fresh<T, TΔnamed, PΔadder>()
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔnamed : struct, namedΔshape<T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    ref var z = ref heap(builtin.GoZero<T>(), out var Ꮡz);
    PΔadder.add(Ꮡz, 1);
    return (TΔnamed.name(z), (z.ΔCopy()).OrTypedNilOf());
}

internal static partial nint /*n*/ every<S, T, TΔcounter, PΔadder>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    foreach (var i in range(len(s))) {
        PΔadder.add(Ꮡ(s, i), i + 1);
    }
    var (first, second) = both<T, TΔcounter, PΔadder>(s[0]);
    return total<T, TΔcounter>(s.ꓸꓸꓸ) + first + second;
}

partial struct store<T, TΔcounter, PΔadder>
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    internal T last;
    internal slice<T> all;
}

internal static nint put<T, TΔcounter, PΔadder>(this ref store<T, TΔcounter, PΔadder> s, T v)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    assign(ref s.last, step<T, TΔcounter, PΔadder>(v, 1));
    s.all = append(s.all, s.last.ΔCopy());
    return total<T, TΔcounter>(s.all.ꓸꓸꓸ);
}

internal partial interface inline_T /*dyn*/ {
    nint sum();
}

internal partial interface inline_P<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    nint add(nint _);
}

internal static partial nint inline<T, TΔinline_T, PΔinline_P>(T vʗp)
    /* where P : inline_P<T> (erased: P renders as ж<T>) */
    where TΔinline_T : struct, inline_TΔshape<T>
    where PΔinline_P : struct, inline_PΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    return PΔinline_P.add(Ꮡv, 4) + only<T, TΔinline_T>(v);
}
internal static partial nint only<T, TΔinline_T>(T v)
    where TΔinline_T : struct, inline_TΔshape<T>
{ return TΔinline_T.sum(v); }

internal static partial nint sumOf<T, TΔinline_T>(T v)
    where TΔinline_T : struct, inline_TΔshape<T>
{ return TΔinline_T.sum(v); }

internal static partial nint alone<T, TΔcounter, TΔinline_T>(T v)
    where TΔcounter : struct, counterΔshape<T, T>
    where TΔinline_T : struct, inline_TΔshape<T>
{
    v = v.ΔCopy();

    return sumOf<T, TΔinline_T>(v) + total<T, TΔcounter>(v.ΔCopy(), TΔcounter.plus(v, 1));
}

internal static partial nint beside<T, TΔcounter, PΔadder, TΔinline_T>(T v)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
    where TΔinline_T : struct, inline_TΔshape<T>
{
    v = v.ΔCopy();

    return sumOf<T, TΔinline_T>(v) + TΔcounter.sum(step<T, TΔcounter, PΔadder>(v, 3));
}

partial struct kept<T, TΔcounter>
    where TΔcounter : struct, counterΔshape<T, T>
{
    internal T v;
}

internal static partial nint twice<T, TΔcounter>(this kept<T, TΔcounter> k)
    where TΔcounter : struct, counterΔshape<T, T>
{ return total<T, TΔcounter>(k.v.ΔCopy(), k.v.ΔCopy()); }
internal static partial nint keep<T, TΔcounter, PΔadder>(T v)
    /* where P : adder[T] (erased: P renders as ж<T>) */
    where TΔcounter : struct, counterΔshape<T, T>
    where PΔadder : struct, adderΔshape<ж<T>, T>
{
    v = v.ΔCopy();

    var k = new kept<T, TΔcounter>(v.ΔCopy());
    return k.twice() + TΔcounter.sum(step<T, TΔcounter, PΔadder>(v, 1));
}

internal static void onward() {
    var (ᴛ1, ᴛ2) = both<tally, counterΔshapeOf<tally, tally>, tallyжadderΔshape>(new tally(1, 2));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = both<level, counterΔshapeOf<level, level>, levelжadderΔshape>((level)5);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(titles<tally, namedΔshapeOf<tally>, tallyжadderΔshape>(new tally(1, 2)), titles<level, namedΔshapeOf<level>, levelжadderΔshape>((level)5));
    var (ᴛ5, ᴛ6) = fresh<tally, namedΔshapeOf<tally>, tallyжadderΔshape>();
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = fresh<level, namedΔshapeOf<level>, levelжadderΔshape>();
    fmt.Println(ᴛ7, ᴛ8);
    var some = slice<tally>([new(1, 1), new(2, 2)]);
    fmt.Println(every<slice<tally>, tally, counterΔshapeOf<tally, tally>, tallyжadderΔshape>(some), some);
    fmt.Println(every<slice<level>, level, counterΔshapeOf<level, level>, levelжadderΔshape>(slice<level>([3, 4])));
    store<tally, counterΔshapeOf<tally, tally>, tallyжadderΔshape> s = default;
    fmt.Println(s.put(new tally(1, 1)), s.put(new tally(2, 2)), s.last, s.all);
    fmt.Println(inline<tally, inline_TΔshapeOf<tally>, tallyжinline_PΔshape>(new tally(1, 1)), inline<level, inline_TΔshapeOf<level>, levelжinline_PΔshape>((level)2));
    fmt.Println(alone<tally, counterΔshapeOf<tally, tally>, inline_TΔshapeOf<tally>>(new tally(1, 1)), alone<level, counterΔshapeOf<level, level>, inline_TΔshapeOf<level>>((level)2), beside<tally, counterΔshapeOf<tally, tally>, tallyжadderΔshape, inline_TΔshapeOf<tally>>(new tally(1, 1)), beside<level, counterΔshapeOf<level, level>, levelжadderΔshape, inline_TΔshapeOf<level>>((level)2));
    fmt.Println(keep<tally, counterΔshapeOf<tally, tally>, tallyжadderΔshape>(new tally(1, 1)), keep<level, counterΔshapeOf<level, level>, levelжadderΔshape>((level)2));
}

} // end main_package
