namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct addr /*[4]byte*/;

partial struct convPair {
    internal nint x, y;
}

internal static /*[4]*/ array<byte> toArray<T>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    return t.ToSpan().ToArray().array(4).Clone();
}

internal static T fromArray<T>(/*[4]*/ array<byte> a)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    a = a.Clone();

    return builtin.ArrayToType<T, byte>(a.Clone()).ΔCopy();
}

internal static T roundTrip<T>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    var a = t.ToSpan().ToArray().array(4).Clone();
    a[0]++;
    return builtin.ArrayToType<T, byte>(a.Clone()).ΔCopy();
}

internal static addr toNamed<T>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    return ((addr)t.ToSpan().ToArray().array(4)).Clone();
}

internal static T fromNamed<T>(addr a)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    a = a.Clone();

    return builtin.ArrayToType<T, byte>((array<byte>)(a.Clone())).ΔCopy();
}

internal static /*[4]*/ array<byte> assign<T>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    array<byte> a = new(4);
    a.Assign(t.ToSpan().ToArray().array(4));
    a[3] = 9;
    return a.Clone();
}

internal static U between<T, U>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
    where U : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    return builtin.ArrayToType<U, byte>(t.ToSpan().ToArray().array(4)).ΔCopy();
}

internal static /*[2]*/ array<E> convElems<E, T>(T t)
    where T : /* ~[2]E */ IArray<E>, new()
{
    t = t.ΔCopy();

    return t.ToSpan().ToArray().array(2).Clone();
}

internal static T fromSlice<T>(slice<byte> s)
    where T : /* ~[4]byte */ IArray<byte>, new()
{ return builtin.ArrayToType<T, byte>(new array<byte>(s, 4)); }

internal static /*[2]*/ array<convPair> structs<T>(T t)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convPair */ IArray<convPair>, new()
{
    t = t.ΔCopy();

    var a = t.ToSpan().ToArray().array(2).Clone();
    a[0].x = 100;
    return a.Clone();
}

/*[2][2]*/ partial struct convGrid /*[2]array<nint>*/;

partial struct tagged /*[4]byte*/;

internal static @string Tag(this tagged t) {
    t = t.Clone();

    return fmt.Sprint("tag", t[0]);
}

partial struct again /*addr*/;

internal static (/*[2][2]*/ array<array<nint>>, T) nested<T>(T t)
    where T : /* ~[2][2]int */ IArray<array<nint>>, new()
{
    t = t.ΔCopy();

    var a = t.ToSpan().ToArray().array(2, () => new(2)).Clone();
    a[0][0] = 100;
    var b = builtin.ArrayToType<T, array<nint>>(a.Clone()).ΔCopy();
    b[1][1] = 200;
    return (a.Clone(), b);
}

internal partial interface withMethod_T<ΔT> /*dyn*/ {
    //  Type constraints: ~[4]byte
    // Derived operators: none
    @string Tag();
}

internal static partial (@string, /*[4]*/ array<byte>) withMethod<T>(T t)
    where T : withMethod_T<T>, IArray<byte>, new()
{
    t = t.ΔCopy();

    var a = t.ToSpan().ToArray().array(4).Clone();
    a[0] = 9;
    return (builtin.ArrayToType<T, byte>(a.Clone()).Tag() + t.Tag(), a.Clone());
}

internal static /*[4]*/ array<byte> convExact<T>(T t)
    where T : /* [4]byte | go2cs/TypeParamArrayLit.addr */ IArray<byte>, new()
{
    t = t.ΔCopy();

    return t.ToSpan().ToArray().array(4).Clone();
}

internal static /*[4]*/ array<byte> fromSliceParam<S>(S s)
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
{ return new array<byte>(new slice<byte>(s), 4); }

internal static T bothParams<T, S>(S s)
    where T : /* ~[4]byte */ IArray<byte>, new()
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
{ return builtin.ArrayToType<T, byte>(new array<byte>(new slice<byte>(s), 4)); }

internal static addr namedFromSlice<S>(S s)
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
{ return (addr)new array<byte>(new slice<byte>(s), 4); }

internal static nint used<T>(T t)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    t = t.ΔCopy();

    nint sum = 0;
    foreach (var (_, x) in range(t.ToSpan().ToArray().array(4).ΔRangeSnapshot())) {
        sum += (nint)x;
    }
    var m = GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[t.ToSpan().ToArray().array(4).Clone()] = sum}, 4);
    any i = t.ToSpan().ToArray().array(4).Clone();
    var (_, ok) = i._<array<byte>>(ᐧ, 4);
    if (t.ToSpan().ToArray().array(4) == (array<byte>([1, 2, 3, 4])) && ok) {
        return m[t.ToSpan().ToArray().array(4)] + len(t.ToSpan().ToArray().array(4));
    }
    return -1;
}

partial struct buf /*[]byte*/;

partial struct box<T>
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    internal T v = builtin.ArrayZero<T, byte>(4);
}

internal static void set<T>(this ref box<T> b, /*[4]*/ array<byte> a)
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    a = a.Clone();

    global::go.golib.GoValueAssign.CopyInto(ref b.v, builtin.ArrayToType<T, byte>(a.Clone()));
}

internal static /*[4]*/ array<byte> get<T>(this ref box<T> b)
    where T : /* ~[4]byte */ IArray<byte>, new()
{ return b.v.ToSpan().ToArray().array(4).Clone(); }

internal static @string /*r*/ @short<T>(slice<byte> s)
    where T : /* ~[4]byte */ IArray<byte>, new() { @string r = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("short[...].func1")] () => {
        r = fmt.Sprint(recover());
    }, ref ᒐ);
    r = fmt.Sprint(builtin.ArrayToType<T, byte>(new array<byte>(s, 4)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

partial struct vec<E> /*[2]E*/;

partial struct convEmpty /*[0]nint*/;

partial struct convHolder {
    internal @string name;
    internal array<nint> bits = new(2);
}

internal static vec<E> toVec<E, T>(T t)
    where T : /* ~[2]E */ IArray<E>, new()
{
    t = t.ΔCopy();

    return ((vec<E>)t.ToSpan().ToArray().array(2)).Clone();
}

internal static T fromVec<E, T>(vec<E> a)
    where T : /* ~[2]E */ IArray<E>, new()
{
    a = a.Clone();

    return builtin.ArrayToType<T, E>((array<E>)(a.Clone())).ΔCopy();
}

internal static /*[0]*/ array<nint> none<T>(T t)
    where T : /* ~[0]int */ IArray<nint>, new()
{
    t = t.ΔCopy();

    return t.ToSpan().ToArray().array(0).Clone();
}

internal static void store<T>(T t, ref array<convHolder> into)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convHolder */ IArray<convHolder>, new()
{
    t = t.ΔCopy();

    into.Assign(t.ToSpan().ToArray().array(2, () => new()));
    into[0].bits[0] = 50;
}

internal static (/*[2][2]*/ array<array<nint>>, T) assignNested<T, Tᴀ>(T t)
    where T : /* ~[2][2]int */ IArray<array<nint>>, new()
    where Tᴀ : IGoArrayDims
{
    t = t.ΔCopy();

    array<array<nint>> a = new(2, () => new(2));
    a.Assign(t.ToSpan().ToArray().array(2, () => new(2)));
    a[0][0] = 60;
    T u = GoArrayZero.Of<T, Tᴀ>();
    global::go.golib.GoValueAssign.CopyInto(ref u, builtin.ArrayToType<T, array<nint>>(a.Clone()));
    u[1][1] = 70;
    return (a.Clone(), u);
}

private sealed class ᴀ2_2 : IGoArrayDims { public static nint[] Dims { get; } = [2, 2]; }

internal static @string pass<T>(T t)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convHolder */ IArray<convHolder>, new()
{
    t = t.ΔCopy();

    return change(t.ToSpan().ToArray().array(2, () => new()));
}

internal static @string change(/*[2]*/ array<convHolder> a) {
    a = a.Clone();

    a[1].bits[1] = 80;
    return fmt.Sprint(a);
}

internal partial struct field_R0 /*dyn*/ {
    internal array<convHolder> v = new(2, () => new());
}

internal static field_R0 field<T>(T t)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convHolder */ IArray<convHolder>, new()
{
    t = t.ΔCopy();

    var s = new field_R0(t.ToSpan().ToArray().array(2, () => new()).Clone());
    s.v[0].bits[1] = 90;
    return s.ΔClone();
}

internal static slice<array<convHolder>> list<T>(T t)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convHolder */ IArray<convHolder>, new()
{
    t = t.ΔCopy();

    var l = GoReflect.WithElemDims(new array<convHolder>[]{t.ToSpan().ToArray().array(2, () => new()).Clone()}.slice(), 2);
    l = append(l, t.ToSpan().ToArray().array(2, () => new()).Clone());
    (l[0][0].bits[0], l[1][1].bits[0]) = (91, 92);
    return l;
}

internal static /*[2]*/ array<convHolder> send<T>(T t)
    where T : /* ~[2]go2cs/TypeParamArrayLit.convHolder */ IArray<convHolder>, new()
{
    t = t.ΔCopy();

    var c = new channel<array<convHolder>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    c.ᐸꟷ(t.ToSpan().ToArray().array(2, () => new()).Clone());
    var r = ᐸꟷ(c);
    r[0].bits[0] = 93;
    return r.Clone();
}

internal static /*func()([2])*/ Func<array<nint>> capture<T>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    t = t.ΔCopy();

    ref var a = ref heap<array<nint>>(t.ToSpan().ToArray().array(2).Clone(), out var Ꮡa);
    t[0] = 7;
    return [GoFunc("capture[...].func1")] [return: GoSigDims("func()([2])")] () => {
        Ꮡa.Value[1]++;
        return Ꮡa.Value.Clone();
    };
}

internal static nint convIndex<T>(T t, nint i)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    t = t.ΔCopy();

    return (t.ToSpan().ToArray().array(2))[i];
}

internal static slice<array<nint>> /*r*/ many<T>(params variadic<T> tsʗp)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    slice<array<nint>> r = default;
    var ts = tsʗp.sslice();

    foreach (var (_, vᴛ1) in range(ts)) {
        var t = vᴛ1.ΔCopy();

        r = append(r, t.ToSpan().ToArray().array(2).Clone());
    }
    return r;
}

public partial struct cell {
    internal array<nint> a = new(2);
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static /*[4]*/ array<byte> Asserted<T, Tᴀ>(any x)
    where T : /* ~[4]byte */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, _) = x._<T>(ᐧ, Tᴀ.Dims);
    return v.ToSpan().ToArray().array(4).Clone();
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

public static /*[4]*/ array<byte> Declared<T, Tᴀ>()
    where T : /* ~[4]byte */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    return v.ToSpan().ToArray().array(4).Clone();
}

public static /*[4]*/ array<byte> Missed<T, Tᴀ>(map<@string, T> m)
    where T : /* ~[4]byte */ IArray<byte>, new()
    where Tᴀ : IGoArrayDims
{ return m["none", () => GoArrayZero.Of<T, Tᴀ>()].ToSpan().ToArray().array(4).Clone(); }

public static /*[4]*/ array<byte> Received<T>(channel<T> c)
    where T : /* ~[4]byte */ IArray<byte>, new()
{ return ᐸꟷ(c).ToSpan().ToArray().array(4); }

public static /*[3]*/ array<cell> Cells<T, Tᴀ>(any x)
    where T : /* ~[3]go2cs/TypeParamArrayLit.cell */ IArray<cell>, new()
    where Tᴀ : IGoArrayDims
{
    var (v, _) = x._<T>(ᐧ, Tᴀ.Dims);
    return v.ToSpan().ToArray().array(3, () => new()).Clone();
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

public static T Back<T>()
    where T : /* ~[4]byte */ IArray<byte>, new()
{
    array<byte> a = new(4);
    return builtin.ArrayToType<T, byte>(a.Clone()).ΔCopy();
}

internal static void conversions() {
    var (a, b) = (array<byte>([1, 2, 3, 4]), new addr(new byte[]{5, 6, 7, 8}.array()));
    var x = toArray(a);
    x[0] = 77;
    fmt.Println(a.Clone(), x.Clone(), toArray(b));
    var y = fromArray<addr>(a);
    y[1] = 66;
    fmt.Println(a.Clone(), y.Clone(), fromArray<array<byte>>(a));
    fmt.Printf("%T %T\n"u8, fromArray<addr>(a), fromArray<array<byte>>(a));
    fmt.Println(roundTrip(a), roundTrip(b), a.Clone(), b.Clone());
    fmt.Println(toNamed(a), toNamed(b), fromNamed<addr>(b), fromNamed<array<byte>>(b));
    fmt.Println(assign(a), assign(b), a.Clone(), b.Clone());
    var z = between<array<byte>, addr>(a);
    z[2] = 55;
    fmt.Println(z.Clone(), between<addr, array<byte>>(b), a.Clone());
    fmt.Println(convElems<@string, array<@string>>(array<@string>(["p", "q"])), len(convElems<nint, array<nint>>(array<nint>([1, 2]))));
    fmt.Println(fromSlice<addr>(slice<byte>([1, 2, 3, 4, 5])));
    var ps = array<convPair>([new(1, 2), new(3, 4)]);
    fmt.Println(structs(ps), ps.Clone());
    addr zero = default;
    fmt.Println(toArray(zero), len(toArray(zero)));
    var g = new convGrid(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array());
    var (ga, gb) = nested(g);
    fmt.Println(g, ga, gb);
    var (ha, hb) = nested(new array<nint>[]{array<nint>([5, 6]), array<nint>([7, 8])}.array());
    fmt.Println(ha, hb);
    var (ᴛ1, ᴛ2) = withMethod(new tagged(new byte[]{1, 2, 3, 4}.array()));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(convExact(a), convExact(b));
    var bs = new buf(new byte[]{1, 2, 3, 4, 5}.slice());
    var (k, l, m) = (fromSliceParam(bs), bothParams<addr, buf>(bs), namedFromSlice(bs));
    bs[0] = 90;
    fmt.Println(k.Clone(), l.Clone(), m.Clone(), bs, fromSlice<array<byte>>(bs));
    fmt.Println(used(a), used(b), used(new addr(new byte[]{1, 2, 3, 4}.array())));
    fmt.Println(toArray(new again(new byte[]{4, 3, 2, 1}.array())), fromArray<again>(a), toNamed(new again(new byte[]{1}.array(4))));
    var c = new box<addr>();
    c.set(a);
    var d = c.get();
    d[0] = 200;
    var evalᴛ1 = @short<addr>(default);
    var evalᴛ2 = @short<array<byte>>(slice<byte>([1]));
    fmt.Println(a.Clone(), c.ΔClone(), d.Clone(), evalᴛ1, evalᴛ2);
}

internal static partial void conversionCopies() {
    fmt.Println(toVec<@string, array<@string>>(array<@string>(["a", "b"])), fromVec<nint, array<nint>>(new vec<nint>(new nint[]{3, 4}.array())), len(none(new convEmpty(new nint[]{}.array()))), none(new nint[]{}.array()));
    var hs = array<convHolder>([new("p", array<nint>([1, 2])), new("q", array<nint>([3, 4]))]);
    array<convHolder> into = new(2, () => new());
    store(hs, ref into);
    fmt.Println(hs, into);
    var g = new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array();
    var (a, u) = assignNested<array<array<nint>>, ᴀ2_2>(g);
    fmt.Println(g, a, u);
    fmt.Println(pass(hs), hs.Clone());
    fmt.Println(field(hs), hs.Clone());
    fmt.Println((list(hs)).OrTypedNil(2L), hs.Clone());
    fmt.Println(send(hs), hs.Clone());
    var p = array<nint>([5, 6]);
    var f = capture(p);
    f();
    fmt.Println(f(), p.Clone(), convIndex(p, 1), (many(p.Clone(), array<nint>([8, 9]))).OrTypedNil(2L));
}

internal static void conversionZeros() {
    var (c, d) = (new channel<array<byte>>(0, ChanCargo.Of(null, new nint[] { 4 })), new channel<addr>(0, ChanCargo.Of(null, new nint[] { 4 })));
    close(c);
    close(d);
    @try("asserted", [GoFunc("conversionZeros.func1")] () => {
        var r = Asserted<array<byte>, ᴀ4>((nint)1);
        fmt.Println("asserted", len(r), r);
    });
    @try("asserted named", [GoFunc("conversionZeros.func2")] () => {
        var r = Asserted<addr, ᴀnone>((nint)1);
        fmt.Println("asserted named", len(r), r);
    });
    @try("declared", [GoFunc("conversionZeros.func3")] () => {
        var r = Declared<array<byte>, ᴀ4>();
        fmt.Println("declared", len(r), r);
    });
    @try("declared named", [GoFunc("conversionZeros.func4")] () => {
        var r = Declared<addr, ᴀnone>();
        fmt.Println("declared named", len(r), r);
    });
    @try("missed", [GoFunc("conversionZeros.func5")] () => {
        var r = Missed<array<byte>, ᴀ4>(GoReflect.WithMapElemDims(new map<@string, array<byte>>{}, 4));
        fmt.Println("missed", len(r), r);
    });
    @try("missed named", [GoFunc("conversionZeros.func6")] () => {
        var r = Missed<addr, ᴀnone>(GoReflect.WithMapElemDims(new map<@string, addr>{}, 4));
        fmt.Println("missed named", len(r), r);
    });
    var cʗ1 = c;
    @try("received", [GoFunc("conversionZeros.func7")] () => {
        var r = Received(cʗ1);
        fmt.Println("received", len(r), r);
    });
    var dʗ1 = d;
    @try("received named", [GoFunc("conversionZeros.func8")] () => {
        var r = Received(dʗ1);
        fmt.Println("received named", len(r), r);
    });
    @try("cells", [GoFunc("conversionZeros.func9")] () => {
        var r = Cells<array<cell>, ᴀ3>((nint)1);
        fmt.Println("cells", len(r), r);
    });
    @try("back", [GoFunc("conversionZeros.func10")] () => {
        var r = Back<array<byte>>();
        fmt.Println("back", len(r), r.Clone(), Back<addr>());
    });
    @try("box", [GoFunc("conversionZeros.func11")] () => {
        var r = (Ꮡ(new box<array<byte>>())).get();
        fmt.Println("box", len(r), r);
    });
}

internal static void arrayConversions() {
    conversions();
    conversionCopies();
    conversionZeros();
}

} // end main_package
