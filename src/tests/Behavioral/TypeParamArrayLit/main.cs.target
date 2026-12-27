global using Same = go.array<nint>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Pair /*[2]nint*/;
partial struct Hash /*[4]byte*/;
partial struct Names /*[3]@string*/;
/*[2][3]*/ partial struct Grid /*[2]array<nint>*/;
partial struct P {
    public nint X, Y;
}
partial struct Points /*[2]P*/;

public static nint Sum(this Pair p) {
    p = p.Clone();

    return p[0] + p[1];
}

internal static A pair<A, T>(T x, T y)
    where A : /* ~[2]T */ IArray<T>, new()
{ return builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()])); }
internal static A consts<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return builtin.ArrayToType<A, nint>(array<nint>([1, 2])); }
internal static A bytes4<A>()
    where A : /* ~[4]byte */ IArray<byte>, new()
{ return builtin.ArrayToType<A, byte>(new golib.SparseArray<byte>{[0] = (rune)'x', [1] = (rune)'y', [2] = (rune)'z'}.array(4)); }
internal static A empty<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return builtin.ArrayToType<A, nint>(new nint[]{}.array(2)); }
internal static A part<A>(@string s)
    where A : /* ~[3]string */ IArray<@string>, new()
{ return builtin.ArrayToType<A, @string>(array<@string>(3, [s])); }
internal static A keyed<A>()
    where A : /* ~[3]string */ IArray<@string>, new()
{ return builtin.ArrayToType<A, @string>(new golib.SparseArray<@string>{[2] = "c"u8, [0] = "a"u8}.array(3)); }
internal static A grid<A>(nint n)
    where A : /* ~[2][3]int */ IArray<array<nint>>, new()
{ return builtin.ArrayToType<A, array<nint>>(new array<nint>[]{array<nint>(3, [n]), new golib.SparseArray<nint>{[1] = n + 1}.array(3)}.array()); }
internal static A points<A>(nint n)
    where A : /* ~[2]go2cs/TypeParamArrayLit.P */ IArray<P>, new()
{ return builtin.ArrayToType<A, P>(array<P>([new(n, n), new(Y: n)])); }
internal static A elems<A, T>(T v)
    where A : /* ~[2][]T */ IArray<slice<T>>, new()
{ return builtin.ArrayToType<A, slice<T>>(array<slice<T>>([[v.ΔCopy()], [v.ΔCopy(), v.ΔCopy()]])); }
internal static A ptrs<A>()
    where A : /* ~[2]*go2cs/TypeParamArrayLit.P */ IArray<ж<P>>, new()
{ return builtin.ArrayToType<A, ж<P>>(array<ж<P>>([Ꮡ(new P(1, 2)), default])); }
internal static A anys<A>()
    where A : /* ~[3]any */ IArray<any>, new()
{ return builtin.ArrayToType<A, any>(array<any>([(nint)1, (@string)"s"u8, default])); }
internal static A exact<A>()
    where A : /* [2]int */ IArray<nint>, new()
{ return builtin.ArrayToType<A, nint>(array<nint>([7, 8])); }
internal static T index<A, T>(T x, T y, nint i)
    where A : /* ~[2]T */ IArray<T>, new()
{ return builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()]))[i].ΔCopy(); }
internal static (nint, nint) length<A>()
    where A : /* ~[4]byte */ IArray<byte>, new()
{
    nint n = 0;
    foreach (var _ᴛ1 in range(len((builtin.ArrayToType<A, byte>(array<byte>(4, [1])))))) {
        n++;
    }
    return (len(builtin.ArrayToType<A, byte>(new byte[]{}.array(4))), n);
}
internal static bool equal<A, T>(T x, T y)
    where A : /* interface{~[2]T; comparable} */ IArray<T>, new()
{
    return AreEqual(builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()])), builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()]))) && !AreEqual(builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()])), builtin.ArrayToType<A, T>(array<T>([y.ΔCopy(), x.ΔCopy()])));
}
internal static (A, A) local<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{
    var a = builtin.ArrayToType<A, nint>(array<nint>([1, 2]));
    var b = a.ΔCopy();
    b[0] = 9;
    return (a, b);
}
internal static ж<A> pointer<A>(nint n)
    where A : /* ~[2]int */ IArray<nint>, new()
{
    var p = Ꮡ(builtin.ArrayToType<A, nint>(array<nint>([n, n])));
    (p.ValueSlot)[1]++;
    return p;
}
internal static slice<A> inSlice<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return [builtin.ArrayToType<A, nint>(array<nint>([1, 2])), builtin.ArrayToType<A, nint>(array<nint>(2, [3])), builtin.ArrayToType<A, nint>(array<nint>([4, 5]))]; }
internal static map<@string, A> inMap<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return new map<@string, A>{["a"] = builtin.ArrayToType<A, nint>(array<nint>([1, 2])), ["b"] = builtin.ArrayToType<A, nint>(new nint[]{}.array(2))}; }
internal partial struct inStruct_R0<A> /*dyn*/ {
    public A V;
}

internal static inStruct_R0<A> inStruct<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return new inStruct_R0<A>(builtin.ArrayToType<A, nint>(array<nint>([3, 4]))); }

partial struct holder<A, T>
    where A : /* ~[2]T */ IArray<T>, new()
{
    internal A v;
}

internal static void set⁔<A, T>(/*this*/ ref holder<A, T> h, T x, T y)
    where A : /* ~[2]T */ IArray<T>, new()
{ global::go.golib.GoValueAssign.CopyInto(ref h.v, builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()]))); }
internal static A make⁔<A, T>(/*this*/ holder<A, T> h, T x)
    where A : /* ~[2]T */ IArray<T>, new()
{ return builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), x.ΔCopy()])); }

internal static any boxed<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return builtin.ArrayToType<A, nint>(array<nint>([5, 6])); }
internal static any boxedE<A>()
    where A : /* ~[2]int */ IArray<nint>, new()
{ return builtin.ArrayToType<A, nint>(new nint[]{}.array(2)); }

internal static A first<A, T, Tᴀ>(T x)
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{ return builtin.ArrayToType<A, T>(new T[]{x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>())); }

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }
internal static A second<A, T, Tᴀ>(T x)
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{ return builtin.ArrayToType<A, T>(new golib.SparseArray<T>{[1] = x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>())); }
internal static A none<A, T, Tᴀ>()
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{ return builtin.ArrayToType<A, T>(new T[]{}.array(2, () => GoArrayZero.Of<T, Tᴀ>())); }
internal static A forward<A, T, Tᴀ>(T x)
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{ return first<A, T, Tᴀ>(x); }

internal static A inFunc<A, T, Tᴀ>(T x)
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{
    x = x.ΔCopy();

    return func([GoFunc("inFunc[...].func1")] A () => {
        return builtin.ArrayToType<A, T>(new T[]{x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>()));
    })();
}

internal static slice<ж<A>> inPtrs<A, T, Tᴀ>(T x)
    where A : /* ~[2]T */ IArray<T>, new()
    where Tᴀ : IGoArrayDims
{ return [Ꮡ(builtin.ArrayToType<A, T>(new T[]{x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>())))]; }
internal static slice<ж<array<T>>> plainPtrs<T, Tᴀ>(T x)
    where Tᴀ : IGoArrayDims
{ return GoReflect.WithElemDims(slice<ж<array<T>>>([Ꮡ(new T[]{x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>()))]), 2); }
internal static A inner<A, T, Tᴀ>(T x)
    where A : /* ~[2][3]T */ IArray<array<T>>, new()
    where Tᴀ : IGoArrayDims
{ return builtin.ArrayToType<A, array<T>>(new array<T>[]{new T[]{x.ΔCopy()}.array(3, () => GoArrayZero.Of<T, Tᴀ>())}.array(2, () => new(3, () => GoArrayZero.Of<T, Tᴀ>()))); }
internal static A ofArray<A, T, Tᴀ>()
    where A : /* ~[2]T */ IArray<T>, new()
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{ return builtin.ArrayToType<A, T>(new T[]{builtin.ArrayToType<T, nint>(array<nint>(2, [1]))}.array(2, () => GoArrayZero.Of<T, Tᴀ>())); }
internal static S sliceOf<S, T, Tᴀ>(T x)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where Tᴀ : IGoArrayDims
{ return S.Wrap(new golib.SparseArray<T>{[2] = x.ΔCopy()}.slice(() => GoArrayZero.Of<T, Tᴀ>())); }
internal static A first⁔<A, T>(/*this*/ holder<A, T> h, T x)
    where A : /* ~[2]T */ IArray<T>, new()
{ return builtin.ArrayToType<A, T>(array<T>(2, [x.ΔCopy()])); }
internal static A second⁔<A, T>(/*this*/ holder<A, T> h, T x)
    where A : /* ~[2]T */ IArray<T>, new()
{ return builtin.ArrayToType<A, T>(new golib.SparseArray<T>{[1] = x.ΔCopy()}.array(2)); }

internal static A write<A, T, Tᴀ>(T x, nint n)
    where A : /* ~[2]T */ IArray<T>, new()
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    var a = builtin.ArrayToType<A, T>(new T[]{x.ΔCopy()}.array(2, () => GoArrayZero.Of<T, Tᴀ>()));
    a[1][1] = n;
    return a;
}

partial struct nest<A, T>
    where A : /* ~[2][2]T */ IArray<array<T>>, new()
{
}

internal static A lit<A, T>(this nest<A, T> _, T x)
    where A : /* ~[2][2]T */ IArray<array<T>>, new()
{ return builtin.ArrayToType<A, array<T>>(new array<T>[]{array<T>(2, [x.ΔCopy()])}.array(2, () => new(2))); }

internal static void clear⁔<A, T>(/*this*/ ref holder<A, T> h)
    where A : /* ~[2]T */ IArray<T>, new()
{ global::go.golib.GoValueAssign.CopyInto(ref h.v, builtin.ArrayToType<A, T>(new T[]{}.array(2))); }

internal static A reset⁔<A, T>(/*this*/ ref holder<A, T> h, ж<A> Ꮡp, slice<A> s, A a)
    where A : /* ~[2]T */ IArray<T>, new()
{
    a = a.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    ref var pᴛ1 = ref p;
    ref var sᴛ1 = ref s[0];
    (var pᴛ2, var sᴛ2) = (builtin.ArrayToType<A, T>(new T[]{}.array(2)), builtin.ArrayToType<A, T>(new T[]{}.array(2)));
    global::go.golib.GoValueAssign.CopyInto(ref pᴛ1, pᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref sᴛ1, sᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref a, builtin.ArrayToType<A, T>(new T[]{}.array(2)));
    return a;
}

internal static (A, bool) orErr⁔<A, T>(/*this*/ ref holder<A, T> h, T x, bool fail)
    where A : /* ~[2]T */ IArray<T>, new()
{
    if (fail) {
        return (builtin.ArrayToType<A, T>(new T[]{}.array(2)), false);
    }
    return (builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), x.ΔCopy()])), true);
}

/*[2][2]*/ internal partial struct omitted_cells /*[2]array<nint>*/;

internal static void omitted() {
    ref var x = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡx);
    fmt.Println(first<array<array<nint>>, array<nint>, ᴀ2>(x), second<array<array<nint>>, array<nint>, ᴀ2>(x), none<array<array<nint>>, array<nint>, ᴀ2>(), len(none<array<array<nint>>, array<nint>, ᴀ2>()[1]));
    fmt.Println(first<omitted_cells, array<nint>, ᴀ2>(x), second<omitted_cells, array<nint>, ᴀ2>(x), none<omitted_cells, array<nint>, ᴀ2>(), none<omitted_cells, array<nint>, ᴀ2>() == new omitted_cells(new array<array<nint>>(2, () => new(2))));
    fmt.Println(first<array<Pair>, Pair, ᴀnone>(new Pair(new nint[]{3, 4}.array())), none<array<Pair>, Pair, ᴀnone>(), first<array<ж<array<nint>>>, ж<array<nint>>, ᴀnone>(Ꮡx)[1] == nil);
    var evalᴛ1 = forward<array<array<nint>>, array<nint>, ᴀ2>(x);
    var evalᴛ2 = inFunc<array<array<nint>>, array<nint>, ᴀ2>(x);
    var evalᴛ3 = inPtrs<array<array<nint>>, array<nint>, ᴀ2>(x);
    var evalᴛ4 = plainPtrs<array<nint>, ᴀ2>(x);
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3[0].Value.Clone(), evalᴛ4[0].Value.Clone());
    fmt.Println(inner<array<array<array<nint>>>, array<nint>, ᴀ2>(x), ofArray<array<array<nint>>, array<nint>, ᴀ2>(), (sliceOf<slice<array<nint>>, array<nint>, ᴀ2>(x)).OrTypedNil(2L), write<array<array<nint>>, array<nint>, ᴀ2>(x, 5));
    fmt.Println(first<array<array<array<nint>>>, array<array<nint>>, ᴀ2_3>(new array<nint>[]{array<nint>(3, [7])}.array(2, () => new(3))), none<array<array<array<nint>>>, array<array<nint>>, ᴀ2_3>());
    holder<array<array<nint>>, array<nint>> h = new();
    fmt.Println(h.first(x), h.second(x), len(h.first(x)[1]), h.first(x) == new array<nint>[]{x.Clone()}.array(2, () => new(2)));
    h.set(x, x);
    h.clear();
    fmt.Println(h.v, len(h.v[1]), h.v == new array<nint>[]{}.array(2, () => new(2)));
    h.set(x, x);
    ref var at = ref heap<array<array<nint>>>(out var Ꮡat);
    at = h.v.Clone();
    var @in = GoReflect.WithElemDims(new array<array<nint>>[]{h.v.Clone()}.slice(), 2, 2);
    fmt.Println(h.reset(Ꮡat, @in, h.v), at.Clone(), @in.OrTypedNil(2L, 2L), h.v.Clone());
    var (_, ok) = h.orErr(x, true);
    fmt.Println(ok);
    var (ᴛ1, ᴛ2) = h.orErr(x, false);
    fmt.Println(ᴛ1, ᴛ2);
    holder<omitted_cells, array<nint>> c = new();
    fmt.Println(c.first(x), c.second(x));
    fmt.Println(new nest<array<array<array<nint>>>, array<nint>>().lit(x));
}

internal static void main() {
    fmt.Println(pair<array<nint>, nint>(1, 2), pair<Pair, nint>(3, 4).Sum(), pair<array<@string>, @string>((@string)"a", (@string)"b"));
    fmt.Println(consts<Pair>(), consts<array<nint>>(), consts<Same>(), bytes4<Hash>(), bytes4<array<byte>>());
    fmt.Println(empty<Pair>(), empty<array<nint>>(), len(empty<array<nint>>()), len(empty<Pair>()));
    fmt.Printf("%q %q %q %q\n"u8, part<Names>("p"), part<array<@string>>("q"), keyed<Names>(), keyed<array<@string>>());
    fmt.Println(grid<Grid>(4), grid<array<array<nint>>>(5), points<Points>(6), points<array<P>>(7));
    fmt.Println(elems<array<slice<nint>>, nint>(1), elems<array<slice<@string>>, @string>((@string)"e"));
    var x = ptrs<array<ж<P>>>();
    var evalᴛ1 = x[1] == nil;
    var evalᴛ2 = anys<array<any>>();
    var evalᴛ3 = exact<array<nint>>();
    fmt.Println(x[0].Value, evalᴛ1, evalᴛ2, evalᴛ3);
    fmt.Println(index<Pair, nint>(1, 2, 1), index<array<@string>, @string>((@string)"i", (@string)"j", 0));
    var (ᴛ3, ᴛ4) = length<Hash>();
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = length<array<byte>>();
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(equal<Pair, nint>(1, 2), equal<array<@string>, @string>((@string)"a", (@string)"b"));
    var (ᴛ7, ᴛ8) = local<Pair>();
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = local<array<nint>>();
    fmt.Println(ᴛ9, ᴛ10);
    var evalᴛ4 = pointer<Pair>(1);
    var evalᴛ5 = pointer<array<nint>>(2);
    fmt.Println(evalᴛ4.Value.Clone(), evalᴛ5.Value.Clone());
    fmt.Println(inSlice<Pair>(), (inSlice<array<nint>>()).OrTypedNil(2L), inMap<Pair>(), (inMap<array<nint>>()).OrTypedNil(2L), inStruct<Pair>().V.Clone(), inStruct<array<nint>>().V.Clone());
    holder<Pair, nint> h = new();
    h.set(8, 9);
    var evalᴛ6 = h.make(3);
    fmt.Println(h.v.Clone(), evalᴛ6);
    var k = Ꮡ(new holder<array<@string>, @string>());
    k.set((@string)"s", (@string)"t");
    var evalᴛ7 = k.make((@string)"u");
    fmt.Println(k.v.Clone(), evalᴛ7);
    fmt.Printf("%T %T %T %T\n"u8, boxed<Pair>(), boxed<array<nint>>(), boxedE<Pair>(), boxedE<array<nint>>());
    var (_, ok) = boxedE<array<nint>>()._<array<nint>>(ᐧ, 2);
    fmt.Println(ok, AreEqual(boxedE<array<nint>>(), ((any)new nint[]{}.array(2))), AreEqual(boxed<array<nint>>(), ((any)array<nint>([5, 6]))));
    omitted();
}

} // end main_package
