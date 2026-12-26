namespace go;

using fmt = fmt_package;

partial class main_package {

internal static Action<T, bool> wantValue<T>(T want) {
    want = want.ΔCopy();

    return [GoFunc("wantValue[...].func1")] (T got, bool ok) => {
        got = got.ΔCopy();
        if (ok && AreEqual(got, want)) {
            fmt.Println("match", (got.ΔCopy()).OrTypedNilOf());
        } else {
            fmt.Println("nomatch", (got).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), ok);
        }
    };
}

internal static Action<bool> wantPresent<T>(T want) {
    want = want.ΔCopy();

    return [GoFunc("wantPresent[...].func1")] (bool ok) => {
        fmt.Println("present", (want.ΔCopy()).OrTypedNilOf(), ok);
    };
}

internal static void takeOnly<T>(T want) {
    want = want.ΔCopy();

    fmt.Println("took", (want).OrTypedNilOf());
}

internal static T bareResult<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static slice<T> sliceOf<T>(T v) {
    return [v.ΔCopy()];
}

internal static map<K, V> mapTo<K, V>(K k, V v) {
    k = k.ΔCopy();

    return new map<K, V>{[k.ΔCopy()] = v.ΔCopy()};
}

internal static channel<T> chanOf<T>(T v) {
    v = v.ΔCopy();

    var ch = new channel<T>(1);
    ch.ᐸꟷ(v.ΔCopy());
    return ch;
}

internal static Action<V, bool> pairValue<K, V>(K k, V v) {
    k = k.ΔCopy();

    return [GoFunc("pairValue[...].func1")] (V got, bool ok) => {
        got = got.ΔCopy();
        fmt.Println("pair", (k.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf(), ok);
    };
}

internal static Action<T, bool> wantLike<T>(T proto, T want) {
    want = want.ΔCopy();

    return [GoFunc("wantLike[...].func1")] (T got, bool ok) => {
        got = got.ΔCopy();
        fmt.Println("like", (got).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), ok);
    };
}

internal static Action<T, bool> wantInt64<T>(T want)
    where T : /* int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return [GoFunc("wantInt64[...].func1")] (T got, bool ok) => {
        fmt.Println("i64", (got).OrTypedNilOf(), (want).OrTypedNilOf(), ok);
    };
}

partial struct streamState /*num:uint32*/;

partial struct bitset<T>
    where T : /* ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal uint32 v;
}

internal static T set<T>(this ref bitset<T> b, T v, T mask)
    where T : /* ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    b.v = (b.v & ~(uint32)builtin.ConvertToUInt64<T>(mask)) | (uint32)builtin.ConvertToUInt64<T>(v);
    return builtin.ConvertToType<T>(b.v);
}

partial struct pathName /*@string*/;

partial struct namer<S>
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{
    internal S last;
}

internal static S put<S>(this ref namer<S> n, S s)
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{
    n.last = s;
    return s;
}

partial struct keeper<P> {
    internal P kept;
}

internal static P keep<P>(this ref keeper<P> k, P p) {
    p = p.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref k.kept, p);
    return p;
}

partial interface accum<T> {
    T add(T v);
}

partial struct counter {
    internal streamState n;
}

internal static streamState add(this ref counter c, streamState v) {
    c.n += v;
    return c.n;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string oneˢ = "one"u8;

internal static partial void main() {
    nint i = 7;

    wantValue((nint)0)(i, false);
    wantValue((nint)7)(i, true);

    wantPresent<nint>(15)(true);
    takeOnly<nint>(15);

    wantValue<nint>(0)(i, false);

    wantValue(i)(i, true);

    fmt.Println("bare", bareResult<nint>(42));

    float64 f = 2.5D;
    wantValue(0.0D)(f, false);
    wantValue(2.5D)(f, true);

    rune r = 'q';
    wantValue((rune)'a')(r, false);
    wantValue((rune)'q')(r, true);

    @string s = "hi";
    wantValue((@string)"")(s, false);
    wantValue((@string)"hi")(s, true);

    bool b = true;
    wantValue(true)(b, true);

    pairValue((@string)"k", (nint)0)(i, false);

    wantValue((nint)(3 + 4))(i, true);
    wantValue((nint)(1 << 10))(1 << 10, true);

    fmt.Println("slice", sliceOf((nint)9));
    fmt.Println("map", mapTo(oneˢ, (nint)1)["one"]);
    fmt.Println("chan", ᐸꟷ(chanOf((nint)11)));

    wantLike((byte)0, (byte)3)(3, true);
    wantInt64((int64)1234567890123L)(1234567890123L, true);

    bitset<streamState> st = default;
    fmt.Println("recv-numeric", st.set((streamState)3, (streamState)0), st.set((streamState)0, (streamState)1), st.set((streamState)0, (streamState)3));
    namer<pathName> nm = default;
    fmt.Println("recv-string", nm.put((pathName)((@string)"c")), nm.last == "c"u8);
    keeper<ж<nint>> kp = default;
    fmt.Println("recv-nil", kp.keep((ж<nint>)(nil)) == nil, kp.kept == nil);
    accum<streamState> ac = new counterжaccum(Ꮡ(new counter()));
    fmt.Println("recv-iface", ac.add(2), ac.add(3));

    typedArguments();
    beside();
}

} // end main_package
