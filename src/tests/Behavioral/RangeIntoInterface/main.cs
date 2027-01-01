namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface measured {
    nint M();
}

partial struct number /*num:nint*/;
partial struct pair {
    internal nint a, b;
}
partial struct cell {
    internal nint n;
}

internal static nint M(this number n) { return (nint)n; }
internal static nint M(this pair p) { return p.a * 10 + p.b; }
internal static nint M(this ж<cell> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (Ꮡc == nil) {
        return -1;
    }
    return c.n;
}

internal static (nint k, measured v) ofSlice<T, TΔmeasured>(slice<T> s)
    where TΔmeasured : struct, measuredΔshape<T>
{
    nint kΔ1 = default;
    measured vΔ1 = default;

    foreach (var (iᴛ1, vᴛ1) in range(s)) {
        kΔ1 = iᴛ1;
        vΔ1 = ((any)(vᴛ1.ΔCopy()).OrTypedNilOf())?._<measured>();

    }
    return (kΔ1, vΔ1);
}
internal static measured /*v*/ ofArray<T>(/*[3]*/ array<T> s)
    where T : measured
{
    measured vΔ1 = default;
    s = s.Clone();

    foreach (var (_, vᴛ1) in range(s.ΔRangeSnapshot())) {
        vΔ1 = vᴛ1.ΔCopy();

    }
    return vΔ1;
}
internal static measured /*v*/ ofArrayPointer<T>(ref array<T> s)
    where T : measured
{
    measured vΔ1 = default;

    foreach (var (_, vᴛ1) in range(s)) {
        vΔ1 = vᴛ1.ΔCopy();

    }
    return vΔ1;
}
internal static measured /*v*/ ofCore<S, T, TΔmeasured>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where TΔmeasured : struct, measuredΔshape<T>
{
    measured vΔ1 = default;

    foreach (var (_, vᴛ1) in range(s)) {
        vΔ1 = ((any)(vᴛ1.ΔCopy()).OrTypedNilOf())?._<measured>();

    }
    return vΔ1;
}
internal static measured /*v*/ ofChannel<T>(channel<T> c)
    where T : measured
{
    measured vΔ1 = default;

    foreach (var iᴛ1 in c) {
        vΔ1 = iᴛ1;
    }
    return vΔ1;
}
internal partial interface ofKeys_T /*dyn*/ :
    measured
{
}

internal static measured /*k*/ ofKeys<T>(map<T, bool> m)
    where T : ofKeys_T
{
    measured kΔ1 = default;

    foreach (var (kᴛ1, _) in m) {
        kΔ1 = kᴛ1.ΔCopy();

    }
    return kΔ1;
}
internal static partial measured /*v*/ ofPairs<T>(iter.Seq2<nint, T> s)
    where T : measured
{
    measured v = default;

    // for _, v = range s
    var rangeᴛ1 = new golib.RangeFuncState();
    s([GoFunc("ofPairs[...]-range1")] (nint _, T pᴛ1) => {
        pᴛ1 = pᴛ1.ΔCopy();
        v = pᴛ1.ΔCopy();
        rangeᴛ1.Enter();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return v;
}
internal partial struct ofField_held /*dyn*/ {
    internal measured last;
}

internal static measured ofField<T>(slice<T> s)
    where T : measured
{
    ofField_held held = default;
    foreach (var (_, vᴛ1) in range(s)) {
        held.last = vᴛ1.ΔCopy();

    }
    return held.last;
}
internal static slice<measured> ofElement<T>(slice<T> s)
    where T : measured
{
    var @out = new slice<measured>(len(s));
    nint i = 0;
    foreach (var (iᴛ1, vᴛ1) in range(s)) {
        @out[len(s) - 1 - i] = vᴛ1.ΔCopy();
        i = iᴛ1;

    }
    return @out;
}
internal static partial measured /*v*/ inClosure<T>(slice<T> s)
    where T : measured
{
    measured v = default;

    var sʗ1 = s;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("inClosure[...].func1")] () => {
        foreach (var (_, vᴛ1) in range(sʗ1)) {
            v = vᴛ1.ΔCopy();

            if (v.M() > 3) {
                break;
            }
        }
    })();
    return v;
}

internal static any /*v*/ ofAny<T>(slice<T> s) {
    any vΔ1 = default;

    foreach (var (_, vᴛ1) in range(s)) {
        vΔ1 = (vᴛ1.ΔCopy()).OrTypedNilOf();

    }
    return vΔ1;
}
internal static any /*v*/ ofCoreAny<S, T>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    any vΔ1 = default;

    foreach (var (_, vᴛ1) in range(s)) {
        vΔ1 = (vᴛ1.ΔCopy()).OrTypedNilOf();

    }
    return vΔ1;
}

internal static channel<T> Δchannel<T>(params variadic<T> sʗp) {
    var s = sʗp.sslice();

    var c = new channel<T>(len(s));
    foreach (var (_, vᴛ1) in range(s)) {
        var v = vᴛ1.ΔCopy();

        c.ᐸꟷ(v.ΔCopy());
    }
    close(c);
    return c;
}

partial struct numbers /*[]number*/;

internal static partial void main() {
    var (k, v) = ofSlice<number, measuredΔshapeOf<number>>(slice<number>([3, 4]));
    fmt.Println("slice", k, v.M());
    var ᴛ1 = array<number>([7, 8, 9]);
    fmt.Println("array", ofArray(array<pair>([new(1, 2), new(3, 4), new(5, 6)])).M(), ofArrayPointer(ref ᴛ1).M());
    fmt.Println("core", ofCore<numbers, number, measuredΔshapeOf<number>>(new numbers(new number[]{1, 5}.slice())).M(), ofCore<slice<pair>, pair, measuredΔshapeOf<pair>>(slice<pair>([new(6, 7)])).M());
    fmt.Println("channel", ofChannel(Δchannel<number>(1, 2)).M());
    fmt.Println("keys", ofKeys(new map<pair, bool>{[new(1, 1)] = true}).M());
    fmt.Println("pairs", ofPairs(maps.All<map<nint, number>, nint, number>(new map<nint, number>{[1] = 6})).M());
    fmt.Println("field", ofField(slice<number>([2, 3])).M(), ofElement(slice<number>([5, 6]))[1].M());
    fmt.Println("closure", inClosure(slice<number>([2, 4, 6])).M());

    var (_, p) = ofSlice<ж<cell>, cellжmeasuredΔshape>(slice<ж<cell>>([Ꮡ(new cell(1)), Ꮡ(new cell(2))]));
    var (_, q) = ofSlice<ж<cell>, cellжmeasuredΔshape>(slice<ж<cell>>([default]));
    fmt.Println("pointer", p.M(), q.M(), q == nil);
    fmt.Println("nil", ofAny(slice<ж<cell>>([default])) == nil, ofCoreAny<slice<ж<cell>>, ж<cell>>(slice<ж<cell>>([default])) == nil, ofCore<slice<ж<cell>>, ж<cell>, cellжmeasuredΔshape>(slice<ж<cell>>([default])) == nil);
    var (_, i) = ofSlice<measured, measuredΔshapeOf<measured>>(slice<measured>([((number)1), default]));
    fmt.Println("interface", i == nil);

    copies();
}

} // end main_package
