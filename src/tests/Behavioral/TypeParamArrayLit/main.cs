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
    internal A v = builtin.ArrayZero<A, T>(2);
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
    var (ᴛ1, ᴛ2) = length<Hash>();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = length<array<byte>>();
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(equal<Pair, nint>(1, 2), equal<array<@string>, @string>((@string)"a", (@string)"b"));
    var (ᴛ5, ᴛ6) = local<Pair>();
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = local<array<nint>>();
    fmt.Println(ᴛ7, ᴛ8);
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

    arrayConversions();
}

} // end main_package
