namespace go;

using errors = errors_package;
using fmt = fmt_package;
using slices = slices_package;

partial class main_package {

partial struct Name /*@string*/;
partial struct Num /*num:nint*/;
partial struct Mark /*bool*/;
partial struct Pair {
    public nint A, B;
}
partial struct Row /*[]nint*/;
partial struct Named /*[]any*/;
partial struct Texts /*[]@string*/;
partial interface Strs<ΔT> {
    //  Type constraints: ~[]any
    // Derived operators: none
}
public delegate nint Op(nint _);
partial interface Shower {
    @string Show();
}
partial struct Val {
    internal nint n;
}

public static @string Show(this Val v) { return fmt.Sprint("val ", v.n); }

partial struct Ptr {
    internal nint n;
}

public static @string Show(this ж<Ptr> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "ptr nil";
    }
    return fmt.Sprint("ptr ", p.n);
}

internal static readonly @string named = "named"u8;
internal static UntypedInt big => /* 1 << 40 */ 1099511627776;

internal static S constants<S>(S s)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{
    s = append(s, (any)((@string)"x"u8));
    s = append(s, (any)((nint)1), (any)2.5D, (any)((rune)'r'), (any)(true), (any)(1D.i()), (any)(named), (any)((nint)(big)), (any)((@string)("a" + "b")), (any)((@string)""u8));
    return append(s, (any)(default));
}

internal partial struct variables_type /*dyn*/ {
    public nint X;
}

internal static S variables<S>(S s, byte b, @string str, Name n, Num m, float32 f, Pair p, Row r, error e, Shower sh)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{
    s = append(s, (any)(b), (any)(str));
    s = append(s, (any)(n), (any)(m), (any)(f), (any)(p));
    s = append(s, (any)(r));
    s = append(s, (any)(e), (any)(sh));
    s = append(s, (any)(array<nint>([1, 2])), (any)(slice<@string>(["q"])), (any)(new map<@string, nint>{["k"] = 1}), (any)(new variables_type(3)));
    return append(s, (any)(@string)("already"u8));
}

internal static S pointers<S>(S s, ж<Pair> p, ж<Ptr> q, slice<nint> sl, map<nint, nint> m, channel<nint> c, Func<nint> f)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{
    s = append(s, (any)(p.OrTypedNil()));
    s = append(s, (any)(q.OrTypedNil()), (any)(sl));
    return append(s, (any)(m), (any)(c), (any)((f).OrTypedNilFunc()));
}

internal static S ofT<S, T>(S s, T v, ж<T> p)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{ return append(s, (any)((v.ΔCopy()).OrTypedNilOf()), (any)(p.OrTypedNil()), (any)(slice<T>([v.ΔCopy()]))); }

internal static S viaNamed<S>(S s)
    where S : /* Strs */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{ return append(s, (any)((@string)"strs"u8), (any)((nint)7)); }

internal static S shows<S>(S s, Val v, ж<Ptr> p)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Shower */ ISlice<Shower>, ISupportMake<S>, ISliceWrap<S, Shower>, new()
{
    s = append(s, (Shower)(v));
    s = append(s, (Shower)(new PtrжShower(p)), (Shower)(v));
    s = append(s, (Shower)(new PtrжShower(Ꮡ(new Ptr(9)))), (Shower)(new Val(8)));
    return append(s, (Shower)(default));
}

internal static S errs<S>(S s, error e)
    where S : /* ~[]error */ ISlice<error>, ISupportMake<S>, ISliceWrap<S, error>, new()
{ return append(s, e, errors.New("new"), (error)(default)); }

internal static S nilPtr<S>(S s)
    where S : /* ~[]*go2cs/TypeParamSliceAppend.Pair */ ISlice<ж<Pair>>, ISupportMake<S>, ISliceWrap<S, ж<Pair>>, new()
{ return append(append(s, (ж<Pair>)(nil)), (ж<Pair>)(nil), Ꮡ(new Pair(1, 2))); }
internal static S nilSlice<S>(S s)
    where S : /* ~[][]int */ ISlice<slice<nint>>, ISupportMake<S>, ISliceWrap<S, slice<nint>>, new()
{ return append(append(s, (slice<nint>)(default)), slice<nint>([1]), (slice<nint>)(default)); }
internal static S nilMap<S>(S s)
    where S : /* ~[]map[string]int */ ISlice<map<@string, nint>>, ISupportMake<S>, ISliceWrap<S, map<@string, nint>>, new()
{ return append(s, (map<@string, nint>)(default)); }
internal static S nilFunc<S>(S s)
    where S : /* ~[]func() int */ ISlice<Func<nint>>, ISupportMake<S>, ISliceWrap<S, Func<nint>>, new()
{ return append(s, (Func<nint>)(default), (Func<nint>)([GoFunc("nilFunc[...].func1")] () => 4)); }
internal static S nilE<S, E>(S s, ж<E> e)
    where S : /* ~[]*E */ ISlice<ж<E>>, ISupportMake<S>, ISliceWrap<S, ж<E>>, new()
{ return append(append(s, (ж<E>)(nil)), e); }
internal static S rows<S>(S s, slice<nint> plain)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Row */ ISlice<Row>, ISupportMake<S>, ISliceWrap<S, Row>, new()
{ return append(s, (Row)(plain), (Row)(slice<nint>([5])), (Row)(default)); }
internal static S ops<S>(S s, Func<nint, nint> f)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Op */ ISlice<Op>, ISupportMake<S>, ISliceWrap<S, Op>, new()
{ return append(s, (f is {} fnᴛ1 ? new Op(fnᴛ1) : null), (Op)([GoFunc("ops[...].func1")] (nint x) => x * 3)); }
internal static S nums<S>(S s, Num n)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Num */ ISlice<Num>, ISupportMake<S>, ISliceWrap<S, Num>, new()
{ return append(s, (Num)1, n, (Num)((Num)(nint)(1 << 3))); }
internal static S f32s<S>(S s)
    where S : /* ~[]float32 */ ISlice<float32>, ISupportMake<S>, ISliceWrap<S, float32>, new()
{ return append(s, (float32)1F, (float32)2.5F); }
internal static S names<S>(S s)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Name */ ISlice<Name>, ISupportMake<S>, ISliceWrap<S, Name>, new()
{ return append(s, (Name)("a"u8), (Name)((@string)""), (Name)(named), (Name)((@string)("b" + "c"))); }
internal static S strs<S>(S s, @string t)
    where S : /* ~[]string */ ISlice<@string>, ISupportMake<S>, ISliceWrap<S, @string>, new()
{
    return append(append(append(s, (@string)("p"u8), (@string)("q")), t, (@string)("r"), (@string)("")), (@string)("a"u8 + "b"u8), (@string)(named));
}
internal static S flags<S>(S s, nint n)
    where S : /* ~[]bool */ ISlice<bool>, ISupportMake<S>, ISliceWrap<S, bool>, new()
{ return append(s, true, n > 2, !(n > 2)); }
internal static S marks<S>(S s, nint n)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Mark */ ISlice<Mark>, ISupportMake<S>, ISliceWrap<S, Mark>, new()
{ return append(s, (Mark)(true), (Mark)(n > 2)); }
internal static S arrays<S>(S s)
    where S : /* ~[][2]int */ ISlice<array<nint>>, ISupportMake<S>, ISliceWrap<S, array<nint>>, new()
{
    var a = array<nint>([1, 2]);
    s = append(s, a.Clone(), a.Clone());
    a[0] = 9;
    return s;
}
internal static S elems<S, E>(S s, E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return append(s, e.ΔCopy(), e.ΔCopy()); }
internal static S constE<S, E>(S s, E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where E : /* ~int | ~float64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{ return append(s, builtin.ConvertToType<E>(3), e); }
internal static nint inExpr<S>(S s)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{ return len(append(s, (any)((@string)"x"u8), (any)((nint)1))); }

internal static void types(slice<any> xs) {
    foreach (var (i, x) in range(xs)) {
        var (_, isFunc) = x._ᶠ<Func<nint>>(ᐧ); if (isFunc) {
            fmt.Printf("  %d %T\n"u8, i, x);
            continue;
        }
        var (_, isChan) = x._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both); if (isChan) {
            fmt.Printf("  %d %T nil=%v\n"u8, i, x, x == nil);
            continue;
        }
        fmt.Printf("  %d %T %v nil=%v\n"u8, i, x, x, x == nil);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string fiveˢ = "five"u8;

internal static partial void main() {
    types(constants(slice<any>([])));
    types(constants(new Named(new any[]{}.slice())));
    types(variables(slice<any>([]), 1, "s", (@string)"n", 4, 1.5F, new Pair(1, 2), new Row(new nint[]{3}.slice()), errors.New("e"), new Val(1)));
    types(variables(new Named(new any[]{}.slice()), 1, "s", (@string)"n", 4, 1.5F, new Pair(1, 2), new Row(new nint[]{3}.slice()), default, default));
    fmt.Printf("%T\n"u8, variables(new Named(new any[]{}.slice()), 1, "s", (@string)"n", 4, 1.5F, new Pair(1, 2), new Row(new nint[]{3}.slice()), default, default));
    var pp = pointers(slice<any>([]), nil, nil, default, default, default, default);
    foreach (var (i, xΔ1) in range(pp)) {
        fmt.Printf("  %d %T nil=%v\n"u8, i, xΔ1, xΔ1 == nil);
    }
    types(pointers(new Named(new any[]{}.slice()), Ꮡ(new Pair(1, 2)), nil, slice<nint>([1]), new map<nint, nint>{[1] = 2}, new channel<nint>(0), [GoFunc("main.func1")] () => 1)[2..4]);
    var o = ofT(new Named(new any[]{}.slice()), fiveˢ, nil);
    fmt.Printf("%T %T %T %v\n"u8, o[0], o[1], o[2], o[1] == nil);
    var x = @new<@string>();
    x.Value = "deep";
    o = ofT(o, (@string)"z", x);
    x.Value = "changed";
    fmt.Println(o[3], o[4]._<ж<@string>>().Value, o[5]);
    types(viaNamed(new Named(new any[]{}.slice())));
    foreach (var (_, s) in range(shows(slice<Shower>([]), new Val(1), nil))) {
        if (s == nil) {
            fmt.Println("nil shower");
            continue;
        }
        fmt.Printf("%T %s\n"u8, s, s.Show());
    }
    fmt.Println(errs(slice<error>([]), errors.New("a")));
    fmt.Println(len(nilPtr(slice<ж<Pair>>([]))), len(nilSlice(slice<slice<nint>>([]))), len(nilMap(slice<map<@string, nint>>([]))), len(nilFunc(slice<Func<nint>>([]))), len(nilE(slice<ж<nint>>([]), @new<nint>())));
    var rs = rows(slice<Row>([]), slice<nint>([1, 2]));
    fmt.Println(rs, rs[2] == nil);
    fmt.Println(ops(slice<Op>([]), [GoFunc("main.func2")] (nint xΔ2) => xΔ2 + 1)[0](4), ops(slice<Op>([]), default)[1](4));
    fmt.Println(nums(slice<Num>([]), 5), f32s(slice<float32>([])), names(slice<Name>([])), (arrays(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 2))).OrTypedNil(2L));
    fmt.Println(strs(slice<@string>([]), "t"), strs(new Texts(new @string[]{}.slice()), "t"), flags(slice<bool>([]), 3), marks(slice<Mark>([]), 1));
    fmt.Println(elems(slice<any>([]), (any)(@string)("e"u8)), elems(slice<@string>([]), (@string)"f"), constE(slice<float64>([]), 1.5D), constE(slice<Num>([]), (Num)2));
    fmt.Println(inExpr(slice<any>([(nint)1])));
    fmt.Println(slices.Contains(slice<any>([(@string)"z", (nint)1]), (any)((@string)"z")), slices.Index(slice<any>([(@string)"z", (nint)1, true]), (any)(true)), slices.Index(slice<any>([(@string)"z", (nint)1]), (any)((nint)1)), slices.Contains(slice<any>([(@string)"z"]), (any)((@string)"q")));
    fmt.Println(slices.Insert(slice<any>([(@string)"z"]), 0, (any)((@string)"a"), (any)((nint)1)), slices.Insert(slice<Shower>([]), 0, (Shower)new Val(2)));
}

} // end main_package
